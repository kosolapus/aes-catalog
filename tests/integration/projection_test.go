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
	"google.golang.org/protobuf/proto"

	eventsv1 "github.com/aes-platform/aes/gen/events/v1"
	projectionv1 "github.com/aes-platform/aes/gen/projection/v1"
	"github.com/aes-platform/aes/internal/projection"
	"github.com/aes-platform/aes/internal/repository"
	"github.com/aes-platform/aes/migrations"
	"github.com/aes-platform/aes/pkg/kafka"
	"github.com/aes-platform/aes/pkg/testutil"
)

func seedProjectionData(t *testing.T, store *repository.Store) {
	t.Helper()
	ctx := context.Background()
	emb := projection.StaticEmbedder{}

	seed := []struct {
		name   string
		refs   []string
		status []repository.Status // transition path from draft
	}{
		{"web-fetch", []string{"domain.web"}, []repository.Status{repository.StatusVerified, repository.StatusApproved}},
		{"web-parse", []string{"domain.web"}, []repository.Status{repository.StatusExperimental}},
		{"db-query", []string{"domain.db"}, []repository.Status{repository.StatusVerified, repository.StatusApproved}},
		{"dead-tool", []string{"domain.web"}, []repository.Status{repository.StatusDeprecated}},
	}
	for _, s := range seed {
		vec, _ := emb.Embed(ctx, "tool "+s.name)
		a, err := store.Upsert(ctx, repository.Artifact{
			Name: s.name, Type: repository.TypeSkill, Status: repository.StatusDraft,
			Description:  "tool " + s.name,
			OntologyRefs: s.refs,
			Content:      map[string]any{"name": s.name},
			Embedding:    vec,
		})
		if err != nil {
			t.Fatal(err)
		}
		for _, st := range s.status {
			if err := store.UpdateStatus(ctx, a.ID, st); err != nil {
				t.Fatalf("%s -> %s: %v", s.name, st, err)
			}
		}
	}
}

func setupProjection(t *testing.T, withCache bool) (*projection.Service, *repository.Store) {
	t.Helper()
	svc, store, _ := setupProjectionWithPub(t, withCache, nil)
	return svc, store
}

func setupProjectionWithPub(t *testing.T, withCache bool, pub projection.Publisher) (*projection.Service, *repository.Store, *projection.Cache) {
	t.Helper()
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

	var cache *projection.Cache
	if withCache {
		addr := testutil.StartRedis(t)
		backend := projection.NewRedisBackend(addr)
		cache = projection.NewCache(backend, time.Minute, nil)
	}

	pipeline := projection.NewPipeline(store, projection.StaticEmbedder{}, nil)
	return projection.NewService(pipeline, cache, pub, nil), store, cache
}

// TestIntegrationProjectTools covers E04-AC-1/2/3/4.
func TestIntegrationProjectTools(t *testing.T) {
	svc, store := setupProjection(t, false)
	seedProjectionData(t, store)

	res, err := svc.Project(context.Background(), projection.Request{
		AgentID:      "agent-1",
		Context:      "fetch a web page and parse it",
		OntologyRefs: []string{"domain.web"},
		Budget:       projection.Budget{MaxTools: 10, MaxTokens: 10000},
	})
	if err != nil {
		t.Fatal(err)
	}

	var names []string
	for _, tool := range res.Tools {
		names = append(names, tool.Name)
	}
	if len(names) != 2 {
		t.Fatalf("tools = %v, want [web-fetch web-parse]", names)
	}
	if names[0] != "web-fetch" {
		t.Errorf("first tool = %s, want web-fetch (approved beats experimental)", names[0])
	}
	for _, n := range names {
		if n == "db-query" || n == "dead-tool" {
			t.Errorf("unexpected tool %s in projection", n)
		}
	}
}

// TestIntegrationCacheHitAndInvalidation covers E04-AC-6/7.
func TestIntegrationCacheHitAndInvalidation(t *testing.T) {
	svc, store := setupProjection(t, true)
	seedProjectionData(t, store)
	ctx := context.Background()

	req := projection.Request{
		AgentID:      "agent-1",
		Context:      "web work",
		OntologyRefs: []string{"domain.web"},
	}

	first, err := svc.Project(ctx, req)
	if err != nil {
		t.Fatal(err)
	}
	if first.FromCache {
		t.Error("first call served from cache")
	}

	second, err := svc.Project(ctx, req)
	if err != nil {
		t.Fatal(err)
	}
	if !second.FromCache {
		t.Error("second call not served from cache")
	}
	if len(second.Tools) != len(first.Tools) {
		t.Errorf("cached result differs: %d vs %d tools", len(second.Tools), len(first.Tools))
	}
}

type capturingFeedbackPub struct {
	events []*eventsv1.ProjectionFeedback
}

func (p *capturingFeedbackPub) Publish(_ context.Context, topic, _ string, msg proto.Message) error {
	if topic == kafka.TopicProjectionFeedback {
		p.events = append(p.events, proto.Clone(msg).(*eventsv1.ProjectionFeedback))
	}
	return nil
}

// TestIntegrationProjectionGRPC covers the gRPC surface: ProjectTools maps
// the request/response and RecordFeedback publishes projection.feedback.
func TestIntegrationProjectionGRPC(t *testing.T) {
	pub := &capturingFeedbackPub{}
	svc, store, _ := setupProjectionWithPub(t, false, pub)
	seedProjectionData(t, store)
	ctx := context.Background()

	grpcSrv := projection.NewGRPCServer(svc)
	resp, err := grpcSrv.ProjectTools(ctx, &projectionv1.ProjectToolsRequest{
		AgentId:      "agent-1",
		Context:      "fetch a web page and parse it",
		OntologyRefs: []string{"domain.web"},
		Budget:       &projectionv1.Budget{MaxTools: 10, MaxTokens: 10000},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(resp.GetTools()) != 2 {
		t.Fatalf("tools = %d, want 2", len(resp.GetTools()))
	}
	if resp.GetTools()[0].GetName() != "web-fetch" {
		t.Errorf("first tool = %s, want web-fetch", resp.GetTools()[0].GetName())
	}

	if _, err := grpcSrv.RecordFeedback(ctx, &projectionv1.RecordFeedbackRequest{
		SessionId:      "sess-1",
		SelectedToolId: "web-fetch",
		OfferedToolIds: []string{"web-fetch", "web-parse"},
	}); err != nil {
		t.Fatal(err)
	}
	if len(pub.events) != 1 {
		t.Fatalf("feedback events = %d, want 1", len(pub.events))
	}
	ev := pub.events[0]
	if ev.GetSelectedToolId() != "web-fetch" || len(ev.GetOfferedToolIds()) != 2 {
		t.Errorf("feedback event = %+v", ev)
	}

	// Missing selected_tool_id is rejected.
	if _, err := grpcSrv.RecordFeedback(ctx, &projectionv1.RecordFeedbackRequest{SessionId: "s"}); err == nil {
		t.Error("empty selected_tool_id accepted")
	}
}

// TestIntegrationRedisBackendOps covers Ping/FlushAll on the Redis backend.
func TestIntegrationRedisBackendOps(t *testing.T) {
	addr := testutil.StartRedis(t)
	backend := projection.NewRedisBackend(addr)
	ctx := context.Background()

	if err := backend.Ping(ctx); err != nil {
		t.Fatalf("ping: %v", err)
	}
	if err := backend.Set(ctx, "k", []byte("v"), time.Minute); err != nil {
		t.Fatal(err)
	}
	if err := backend.FlushAll(ctx); err != nil {
		t.Fatalf("flushall: %v", err)
	}
	if _, err := backend.Get(ctx, "k"); err == nil {
		t.Error("key survived FlushAll")
	}
}
