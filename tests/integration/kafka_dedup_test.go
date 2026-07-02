package integration

import (
	"context"
	"database/sql"
	"sync/atomic"
	"testing"
	"time"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	"github.com/golang-migrate/migrate/v4/source/iofs"
	_ "github.com/lib/pq"

	eventsv1 "github.com/aes-platform/aes/gen/events/v1"
	"github.com/aes-platform/aes/migrations"
	"github.com/aes-platform/aes/pkg/kafka"
	"github.com/aes-platform/aes/pkg/testutil"
)

// TestIntegrationConsumeDuplicateEventId covers TRS §11: re-published
// events with the same event_id are processed exactly once, with dedup
// state persisted in PostgreSQL (survives consumer restarts).
func TestIntegrationConsumeDuplicateEventId(t *testing.T) {
	brokers := testutil.StartKafka(t)
	dsn := testutil.StartPostgres(t)
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()

	src, _ := iofs.New(migrations.FS, ".")
	m, err := migrate.NewWithSourceInstance("iofs", src, dsn)
	if err != nil {
		t.Fatal(err)
	}
	if err := m.Up(); err != nil {
		t.Fatal(err)
	}
	m.Close()
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })

	const topic = "dedup.test"
	if err := kafka.EnsureTopics(ctx, brokers, topic); err != nil {
		t.Fatal(err)
	}
	producer, err := kafka.NewProducer(brokers)
	if err != nil {
		t.Fatal(err)
	}
	defer producer.Close()

	// The same logical event re-published three times (three offsets).
	ev := &eventsv1.TraceEvent{EventId: "dup-ev-1", SessionId: "s", ToolName: "fetch"}
	for i := 0; i < 3; i++ {
		if err := producer.Publish(ctx, topic, "s", ev); err != nil {
			t.Fatal(err)
		}
	}
	// A distinct event must still pass.
	other := &eventsv1.TraceEvent{EventId: "dup-ev-2", SessionId: "s", ToolName: "parse"}
	if err := producer.Publish(ctx, topic, "s", other); err != nil {
		t.Fatal(err)
	}

	consumer, err := kafka.NewConsumer(kafka.ConsumerConfig{
		Brokers: brokers,
		GroupID: "dedup-verify",
		Topics:  []string{topic},
		Deduper: kafka.NewPGDeduper(db, time.Hour),
	})
	if err != nil {
		t.Fatal(err)
	}
	defer consumer.Close()

	var handled atomic.Int64
	runCtx, stop := context.WithCancel(ctx)
	defer stop()
	go func() {
		_ = consumer.Run(runCtx, func(context.Context, string, []byte, []byte) error {
			handled.Add(1)
			return nil
		})
	}()

	deadline := time.After(30 * time.Second)
	for handled.Load() < 2 {
		select {
		case <-deadline:
			t.Fatalf("handled %d events, want 2", handled.Load())
		case <-time.After(100 * time.Millisecond):
		}
	}
	// Grace period: duplicates must not arrive late.
	time.Sleep(2 * time.Second)
	if n := handled.Load(); n != 2 {
		t.Errorf("handled %d events, want exactly 2 (dedup failed)", n)
	}

	// Dedup state is in PG, not memory.
	var count int
	if err := db.QueryRowContext(ctx, `SELECT count(*) FROM event_dedup`).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 2 {
		t.Errorf("event_dedup rows = %d, want 2", count)
	}

	// A restarted consumer (fresh group, same PG) sees everything as dup.
	stop()
	consumer2, err := kafka.NewConsumer(kafka.ConsumerConfig{
		Brokers: brokers,
		GroupID: "dedup-verify-restarted",
		Topics:  []string{topic},
		Deduper: kafka.NewPGDeduper(db, time.Hour),
	})
	if err != nil {
		t.Fatal(err)
	}
	defer consumer2.Close()

	var handled2 atomic.Int64
	run2, stop2 := context.WithCancel(ctx)
	defer stop2()
	go func() {
		_ = consumer2.Run(run2, func(context.Context, string, []byte, []byte) error {
			handled2.Add(1)
			return nil
		})
	}()
	time.Sleep(5 * time.Second)
	if n := handled2.Load(); n != 0 {
		t.Errorf("restarted consumer handled %d events, want 0 (PG dedup ignored)", n)
	}
}

// TestIntegrationDLQRouting covers §11: a poison message lands in the
// topic DLQ and does not block the partition.
func TestIntegrationDLQRouting(t *testing.T) {
	brokers := testutil.StartKafka(t)
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()

	const topic = "dlq.test"
	if err := kafka.EnsureTopics(ctx, brokers, topic); err != nil {
		t.Fatal(err)
	}
	producer, err := kafka.NewProducer(brokers)
	if err != nil {
		t.Fatal(err)
	}
	defer producer.Close()

	poison := &eventsv1.TraceEvent{EventId: "poison-1", SessionId: "s", ToolName: "boom"}
	good := &eventsv1.TraceEvent{EventId: "good-1", SessionId: "s", ToolName: "fetch"}
	if err := producer.Publish(ctx, topic, "s", poison); err != nil {
		t.Fatal(err)
	}
	if err := producer.Publish(ctx, topic, "s", good); err != nil {
		t.Fatal(err)
	}

	consumer, err := kafka.NewConsumer(kafka.ConsumerConfig{
		Brokers: brokers,
		GroupID: "dlq-verify",
		Topics:  []string{topic},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer consumer.Close()

	processed := make(chan string, 4)
	runCtx, stop := context.WithCancel(ctx)
	defer stop()
	go func() {
		_ = consumer.Run(runCtx, func(_ context.Context, _ string, _, value []byte) error {
			var ev eventsv1.TraceEvent
			if err := kafka.Decode(value, &ev); err != nil {
				return err
			}
			if ev.GetToolName() == "boom" {
				return context.DeadlineExceeded // any handler error
			}
			processed <- ev.GetEventId()
			return nil
		})
	}()

	// The good message behind the poison one is still processed.
	select {
	case id := <-processed:
		if id != "good-1" {
			t.Errorf("processed %s, want good-1", id)
		}
	case <-time.After(30 * time.Second):
		t.Fatal("good message never processed — partition blocked")
	}

	// The poison message is in the DLQ.
	dlqConsumer, err := kafka.NewConsumer(kafka.ConsumerConfig{
		Brokers: brokers,
		GroupID: "dlq-reader",
		Topics:  []string{topic + kafka.DLQSuffix},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer dlqConsumer.Close()

	dlqGot := make(chan string, 1)
	dlqCtx, dlqStop := context.WithCancel(ctx)
	defer dlqStop()
	go func() {
		_ = dlqConsumer.Run(dlqCtx, func(_ context.Context, _ string, _, value []byte) error {
			var ev eventsv1.TraceEvent
			_ = kafka.Decode(value, &ev)
			select {
			case dlqGot <- ev.GetEventId():
			default:
			}
			return nil
		})
	}()

	select {
	case id := <-dlqGot:
		if id != "poison-1" {
			t.Errorf("DLQ contains %s, want poison-1", id)
		}
	case <-time.After(30 * time.Second):
		t.Fatal("poison message never reached the DLQ")
	}
}
