package integration

import (
	"context"
	"testing"
	"time"

	eventsv1 "github.com/aes-platform/aes/gen/events/v1"
	"github.com/aes-platform/aes/internal/projection"
	"github.com/aes-platform/aes/pkg/kafka"
	"github.com/aes-platform/aes/pkg/testutil"
)

// TestIntegrationKafkaProduceConsume verifies the pkg/kafka wrapper against
// a real broker: produce a TraceEvent, consume it in a group, decode it.
func TestIntegrationKafkaProduceConsume(t *testing.T) {
	brokers := testutil.StartKafka(t)

	setupCtx, setupCancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer setupCancel()
	if err := kafka.EnsureTopics(setupCtx, brokers, kafka.TopicAgentTraceCompleted); err != nil {
		t.Fatalf("ensure topics: %v", err)
	}

	producer, err := kafka.NewProducer(brokers)
	if err != nil {
		t.Fatalf("producer: %v", err)
	}
	defer producer.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	want := &eventsv1.TraceEvent{
		EventId:   "ev-int-1",
		SessionId: "sess-int-1",
		ToolName:  "http_get",
		LatencyMs: 7,
	}
	if err := producer.Publish(ctx, kafka.TopicAgentTraceCompleted, want.SessionId, want); err != nil {
		t.Fatalf("publish: %v", err)
	}

	consumer, err := kafka.NewConsumer(kafka.ConsumerConfig{
		Brokers: brokers,
		GroupID: "test-group",
		Topics:  []string{kafka.TopicAgentTraceCompleted},
		Deduper: kafka.NewMemoryDeduper(time.Minute),
	})
	if err != nil {
		t.Fatalf("consumer: %v", err)
	}
	defer consumer.Close()

	received := make(chan *eventsv1.TraceEvent, 1)
	runCtx, stop := context.WithCancel(ctx)
	defer stop()

	go func() {
		_ = consumer.Run(runCtx, func(ctx context.Context, topic string, key, value []byte) error {
			var ev eventsv1.TraceEvent
			if err := kafka.Decode(value, &ev); err != nil {
				return err
			}
			select {
			case received <- &ev:
			default:
			}
			return nil
		})
	}()

	select {
	case got := <-received:
		if got.EventId != want.EventId || got.ToolName != want.ToolName {
			t.Errorf("got %+v, want %+v", got, want)
		}
	case <-ctx.Done():
		t.Fatal("timed out waiting for consumed event")
	}
}

// TestIntegrationProjectionCacheInvalidationConsumer covers E04-F04-T02:
// artifact.published on the bus flushes the projection cache.
func TestIntegrationProjectionCacheInvalidationConsumer(t *testing.T) {
	brokers := testutil.StartKafka(t)
	redisAddr := testutil.StartRedis(t)
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()

	if err := kafka.EnsureTopics(ctx, brokers, kafka.TopicArtifactPublished, kafka.TopicArtifactDeprecated); err != nil {
		t.Fatalf("ensure topics: %v", err)
	}

	backend := projection.NewRedisBackend(redisAddr)
	cache := projection.NewCache(backend, time.Minute, nil)
	svc := projection.NewService(nil, cache, nil, nil)

	if err := backend.Set(ctx, "proj:test-key", []byte(`[]`), time.Minute); err != nil {
		t.Fatal(err)
	}

	runCtx, stop := context.WithCancel(ctx)
	defer stop()
	go func() { _ = svc.RunInvalidationConsumer(runCtx, brokers) }()

	producer, err := kafka.NewProducer(brokers)
	if err != nil {
		t.Fatal(err)
	}
	defer producer.Close()
	if err := producer.Publish(ctx, kafka.TopicArtifactPublished, "a1", &eventsv1.ArtifactPublished{
		EventId:    "inv-ev-1",
		ArtifactId: "a1",
	}); err != nil {
		t.Fatal(err)
	}

	deadline := time.After(60 * time.Second)
	for {
		if _, err := backend.Get(ctx, "proj:test-key"); err != nil {
			return // key flushed — invalidation worked
		}
		select {
		case <-deadline:
			t.Fatal("cache never invalidated after artifact.published")
		case <-time.After(200 * time.Millisecond):
		}
	}
}
