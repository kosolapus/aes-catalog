package integration

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	"github.com/golang-migrate/migrate/v4/source/iofs"
	_ "github.com/lib/pq"
	"google.golang.org/protobuf/types/known/structpb"

	eventsv1 "github.com/aes-platform/aes/gen/events/v1"
	"github.com/aes-platform/aes/internal/interceptor"
	"github.com/aes-platform/aes/internal/projection"
	"github.com/aes-platform/aes/internal/repository"
	"github.com/aes-platform/aes/migrations"
	"github.com/aes-platform/aes/pkg/kafka"
	"github.com/aes-platform/aes/pkg/testutil"
)

// TestIntegrationCandidatePublish covers E05-AC-1/6/7: traces flow through
// the engine, a candidate lands in Kafka, and the repository ingests it as
// a DRAFT artifact; repeated publication dedups against the repository.
func TestIntegrationCandidatePublish(t *testing.T) {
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
	store := repository.NewStore(db)

	if err := kafka.EnsureTopics(ctx, brokers, kafka.TopicArtifactCandidateCreated); err != nil {
		t.Fatal(err)
	}
	producer, err := kafka.NewProducer(brokers)
	if err != nil {
		t.Fatal(err)
	}
	defer producer.Close()

	engine := interceptor.NewEngine(interceptor.EngineConfig{
		Publisher:      producer,
		Dedup:          interceptor.NewRepoDedup(store, projection.StaticEmbedder{}),
		NgramSize:      3,
		Threshold:      2,
		SessionTimeout: 10 * time.Millisecond,
	}, nil)

	// Feed two sessions with the same pattern.
	for _, sess := range []string{"s1", "s2"} {
		for _, tool := range []string{"fetch", "parse", "store"} {
			args, _ := structpb.NewStruct(map[string]any{"q": sess})
			data, _ := kafka.Encode(&eventsv1.TraceEvent{
				EventId:     sess + tool,
				SessionId:   sess,
				ToolName:    tool,
				InputParams: args,
			})
			if err := engine.HandleTraceEvent(ctx, data); err != nil {
				t.Fatal(err)
			}
		}
	}
	time.Sleep(20 * time.Millisecond)
	engine.MineCompleted(ctx, time.Now())

	// Consume the candidate and apply it to the repository (E02 write path).
	handler := repository.NewEventHandler(store, nil)
	consumer, err := kafka.NewConsumer(kafka.ConsumerConfig{
		Brokers: brokers,
		GroupID: "candidate-verify",
		Topics:  []string{kafka.TopicArtifactCandidateCreated},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer consumer.Close()

	ingested := make(chan struct{}, 1)
	runCtx, stop := context.WithCancel(ctx)
	defer stop()
	go func() {
		_ = consumer.Run(runCtx, func(ctx context.Context, topic string, _, value []byte) error {
			if err := handler.HandleCandidateCreated(ctx, value); err != nil {
				return err
			}
			select {
			case ingested <- struct{}{}:
			default:
			}
			return nil
		})
	}()

	select {
	case <-ingested:
	case <-ctx.Done():
		t.Fatal("candidate never ingested")
	}

	art, err := store.GetByName(ctx, "fetch-then-parse-then-store")
	if err != nil {
		t.Fatalf("artifact not in repository: %v", err)
	}
	if art.Status != repository.StatusDraft {
		t.Errorf("status = %s, want draft", art.Status)
	}
	if art.Provenance.CreatedBy != "interceptor_v1" {
		t.Errorf("provenance = %+v", art.Provenance)
	}

	// Re-mining the same pattern must dedup against the repository:
	// same name + same content hash -> no new publish.
	checker := interceptor.NewRepoDedup(store, projection.StaticEmbedder{})
	decision, err := checker.Check(ctx, &eventsv1.ArtifactCandidate{
		Name:        "fetch-then-parse-then-store",
		ContentHash: art.ContentHash,
	})
	if err != nil {
		t.Fatal(err)
	}
	if !decision.Duplicate {
		t.Error("identical candidate not detected as duplicate")
	}

	// A similar candidate under a different name with new content must be
	// merged into the existing artifact, not skipped (E05-F05). The
	// StaticEmbedder is hash-based (no real semantics), so we store an
	// embedding identical to the candidate's to model similarity ≈ 1.
	emb, err := (projection.StaticEmbedder{}).Embed(ctx, "fetch-then-parse-then-store-alias "+art.Description)
	if err != nil {
		t.Fatal(err)
	}
	if err := store.StoreEmbedding(ctx, art.ID, emb); err != nil {
		t.Fatal(err)
	}
	decision, err = checker.Check(ctx, &eventsv1.ArtifactCandidate{
		Name:        "fetch-then-parse-then-store-alias",
		Description: art.Description,
		ContentHash: "different-hash",
	})
	if err != nil {
		t.Fatal(err)
	}
	if decision.Duplicate {
		t.Error("similar-but-different candidate wrongly marked as pure duplicate")
	}
	if decision.MergeIntoID != art.ID {
		t.Errorf("merge target = %q, want %q", decision.MergeIntoID, art.ID)
	}
}
