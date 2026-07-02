// Package e2e contains full-platform acceptance scenarios (E08-F03,
// TRS §14). All services run in-process against real Kafka and PostgreSQL
// testcontainers, exchanging events exactly as deployed services do.
package e2e

import (
	"context"
	"database/sql"
	"strings"
	"testing"
	"time"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	"github.com/golang-migrate/migrate/v4/source/iofs"
	_ "github.com/lib/pq"
	"google.golang.org/protobuf/types/known/structpb"
	"google.golang.org/protobuf/types/known/timestamppb"

	eventsv1 "github.com/aes-platform/aes/gen/events/v1"
	"github.com/aes-platform/aes/internal/gateway"
	"github.com/aes-platform/aes/internal/interceptor"
	"github.com/aes-platform/aes/internal/projection"
	"github.com/aes-platform/aes/internal/repository"
	"github.com/aes-platform/aes/internal/validation"
	"github.com/aes-platform/aes/migrations"
	"github.com/aes-platform/aes/pkg/kafka"
	"github.com/aes-platform/aes/pkg/testutil"
)

// platform wires all in-process services over real Kafka/PG.
type platform struct {
	store    *repository.Store
	producer *kafka.Producer
	brokers  []string
}

type noUsageMetrics struct{}

func (noUsageMetrics) ArtifactMetrics(context.Context, string) (validation.ArtifactUsage, error) {
	return validation.ArtifactUsage{}, nil
}

func startPlatform(t *testing.T, ctx context.Context) *platform {
	t.Helper()
	brokers := testutil.StartKafka(t)
	dsn := testutil.StartPostgres(t)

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
	store := repository.NewStore(db)

	if err := kafka.EnsureTopics(ctx, brokers,
		kafka.TopicAgentTraceCompleted, kafka.TopicArtifactCandidateCreated,
		kafka.TopicArtifactValidated, kafka.TopicArtifactPublished,
		kafka.TopicArtifactDeprecated); err != nil {
		t.Fatal(err)
	}
	producer, err := kafka.NewProducer(brokers)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(producer.Close)

	// Repository writer: candidate/validated/published -> PG.
	repoHandler := repository.NewEventHandler(store, nil)
	runConsumer(t, ctx, brokers, "e2e-repository",
		[]string{kafka.TopicArtifactCandidateCreated, kafka.TopicArtifactValidated, kafka.TopicArtifactPublished},
		func(cctx context.Context, topic string, _, value []byte) error {
			switch topic {
			case kafka.TopicArtifactCandidateCreated:
				return repoHandler.HandleCandidateCreated(cctx, value)
			case kafka.TopicArtifactValidated:
				return repoHandler.HandleValidated(cctx, value)
			case kafka.TopicArtifactPublished:
				return repoHandler.HandlePublished(cctx, value)
			}
			return nil
		})

	// Validation: candidate -> canary/sandbox/review.
	canary := validation.NewCanary(producer, noUsageMetrics{}, validation.CanaryConfig{}, nil)
	mocks := validation.NewMockTools()
	sandbox := validation.NewSandbox(validation.NewLocalRunner(mocks, nil), nil)
	orch := validation.NewOrchestrator(canary, sandbox, validation.NewReviewQueue(db), producer, nil)
	runConsumer(t, ctx, brokers, "e2e-validation",
		[]string{kafka.TopicArtifactCandidateCreated},
		func(cctx context.Context, _ string, _, value []byte) error {
			return orch.HandleCandidate(cctx, value)
		})

	// Interceptor: traces -> candidates.
	engine := interceptor.NewEngine(interceptor.EngineConfig{
		Publisher:      producer,
		Dedup:          interceptor.NewRepoDedup(store, projection.StaticEmbedder{}),
		NgramSize:      3,
		Threshold:      2,
		SessionTimeout: 200 * time.Millisecond,
	}, nil)
	runConsumer(t, ctx, brokers, "e2e-interceptor",
		[]string{kafka.TopicAgentTraceCompleted},
		func(cctx context.Context, _ string, _, value []byte) error {
			return engine.HandleTraceEvent(cctx, value)
		})
	go engine.RunMiner(ctx, 100*time.Millisecond)

	return &platform{store: store, producer: producer, brokers: brokers}
}

func runConsumer(t *testing.T, ctx context.Context, brokers []string, group string, topics []string, h kafka.Handler) {
	t.Helper()
	consumer, err := kafka.NewConsumer(kafka.ConsumerConfig{
		Brokers: brokers,
		GroupID: group,
		Topics:  topics,
		Deduper: kafka.NewMemoryDeduper(time.Hour),
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(consumer.Close)
	go func() { _ = consumer.Run(ctx, h) }()
}

func waitFor(t *testing.T, ctx context.Context, what string, cond func() bool) {
	t.Helper()
	deadline := time.After(60 * time.Second)
	for {
		if cond() {
			return
		}
		select {
		case <-deadline:
			t.Fatalf("timeout waiting for %s", what)
		case <-ctx.Done():
			t.Fatalf("context cancelled waiting for %s", what)
		case <-time.After(200 * time.Millisecond):
		}
	}
}

// TestFullEvolutionCycle covers E08-AC-5 / TRS §14 AC-2/AC-3: repeated
// low-risk tool sequences become a Skill candidate, pass canary validation
// automatically and end up projectable — no manual intervention.
func TestFullEvolutionCycle(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	p := startPlatform(t, ctx)

	// Agent repeats the same read-only workflow in two sessions.
	for _, sess := range []string{"sess-a", "sess-b"} {
		for _, tool := range []string{"fetch_orders", "parse_orders", "report_orders"} {
			args, _ := structpb.NewStruct(map[string]any{"region": "eu"})
			err := p.producer.Publish(ctx, kafka.TopicAgentTraceCompleted, sess, &eventsv1.TraceEvent{
				EventId:     sess + "-" + tool,
				SessionId:   sess,
				AgentId:     "agent-1",
				ToolName:    tool,
				InputParams: args,
				Timestamp:   timestamppb.Now(),
			})
			if err != nil {
				t.Fatal(err)
			}
		}
	}

	// The mined Skill must reach EXPERIMENTAL via canary without help.
	const skillName = "fetch_orders-then-parse_orders-then-report_orders"
	var artifactID string
	waitFor(t, ctx, "artifact to become experimental", func() bool {
		a, err := p.store.GetByName(ctx, skillName)
		if err != nil {
			return false
		}
		artifactID = a.ID
		return a.Status == repository.StatusExperimental
	})

	a, err := p.store.Get(ctx, artifactID)
	if err != nil {
		t.Fatal(err)
	}
	if a.Type != repository.TypeSkill {
		t.Errorf("type = %s, want skill", a.Type)
	}
	if a.Provenance.CreatedBy != "interceptor_v1" {
		t.Errorf("provenance.created_by = %s", a.Provenance.CreatedBy)
	}

	// The experimental artifact is projectable (available to agents).
	pipeline := projection.NewPipeline(p.store, projection.StaticEmbedder{}, nil)
	tools, err := pipeline.Project(ctx, projection.Request{
		AgentID: "agent-1",
		Context: "orders workflow",
	})
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, tool := range tools {
		if tool.Name == skillName {
			found = true
		}
	}
	if !found {
		t.Errorf("skill %s not projected; got %d tools", skillName, len(tools))
	}
}

// TestPIIScrubbingE2E covers E08-AC-4: a trace with PII published through
// the gateway trace publisher arrives in Kafka fully scrubbed.
func TestPIIScrubbingE2E(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	brokers := testutil.StartKafka(t)

	if err := kafka.EnsureTopics(ctx, brokers, kafka.TopicAgentTraceCompleted); err != nil {
		t.Fatal(err)
	}
	producer, err := kafka.NewProducer(brokers)
	if err != nil {
		t.Fatal(err)
	}
	defer producer.Close()

	pub := gateway.NewTracePublisher(producer, nil)
	pub.Record(ctx, gateway.TraceInput{
		Session:  gateway.Session{ID: "sess-pii", AgentID: "agent-pii"},
		ToolName: "create_ticket",
		Args: map[string]any{
			"email":   "john.doe@example.com",
			"phone":   "+1 (555) 123-4567",
			"ssn":     "123-45-6789",
			"comment": "ship to john.doe@example.com asap",
		},
	})
	pub.Flush()

	consumer, err := kafka.NewConsumer(kafka.ConsumerConfig{
		Brokers: brokers,
		GroupID: "e2e-pii-verify",
		Topics:  []string{kafka.TopicAgentTraceCompleted},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer consumer.Close()

	raw := make(chan []byte, 1)
	runCtx, stop := context.WithCancel(ctx)
	defer stop()
	go func() {
		_ = consumer.Run(runCtx, func(_ context.Context, _ string, _, value []byte) error {
			select {
			case raw <- value:
			default:
			}
			return nil
		})
	}()

	var payload []byte
	select {
	case payload = <-raw:
	case <-ctx.Done():
		t.Fatal("trace event never arrived in Kafka")
	}

	text := string(payload)
	for _, pii := range []string{"john.doe@example.com", "555) 123-4567", "123-45-6789"} {
		if strings.Contains(text, pii) {
			t.Errorf("raw Kafka message contains PII %q", pii)
		}
	}
	var ev eventsv1.TraceEvent
	if err := kafka.Decode(payload, &ev); err != nil {
		t.Fatal(err)
	}
	if ev.GetToolName() != "create_ticket" {
		t.Errorf("tool name mangled: %s", ev.GetToolName())
	}
}
