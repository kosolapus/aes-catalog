package integration

import (
	"context"
	"database/sql"
	"errors"
	"testing"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	"github.com/golang-migrate/migrate/v4/source/iofs"
	_ "github.com/lib/pq"

	repositoryv1 "github.com/aes-platform/aes/gen/repository/v1"
	"github.com/aes-platform/aes/internal/repository"
	"github.com/aes-platform/aes/migrations"
	"github.com/aes-platform/aes/pkg/testutil"
)

func setupRepoStore(t *testing.T) *repository.Store {
	t.Helper()
	dsn := testutil.StartPostgres(t)

	src, err := iofs.New(migrations.FS, ".")
	if err != nil {
		t.Fatal(err)
	}
	m, err := migrate.NewWithSourceInstance("iofs", src, dsn)
	if err != nil {
		t.Fatal(err)
	}
	if err := m.Up(); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	m.Close()

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	return repository.NewStore(db)
}

func draftArtifact(name string) repository.Artifact {
	return repository.Artifact{
		Name:      name,
		Type:      repository.TypeSkill,
		Status:    repository.StatusDraft,
		RiskLevel: repository.RiskLow,
		Content:   map[string]any{"steps": []any{"call http_get", "parse json"}},
		Provenance: repository.Provenance{
			SourceSessions: []string{"sess-1"},
			CreatedBy:      "interceptor_v1",
		},
		OntologyRefs: []string{"domain.web", "action.read"},
	}
}

// TestIntegrationArtifactCRUDAndFilters covers E02-AC-1, E02-AC-2.
func TestIntegrationArtifactCRUDAndFilters(t *testing.T) {
	store := setupRepoStore(t)
	ctx := context.Background()

	created, err := store.Upsert(ctx, draftArtifact("fetch-json"))
	if err != nil {
		t.Fatalf("upsert: %v", err)
	}
	if created.ID == "" || created.Version != "0.1.0" || created.ContentHash == "" {
		t.Errorf("created = %+v, want id, version 0.1.0, hash", created)
	}

	got, err := store.Get(ctx, created.ID)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if got.Name != "fetch-json" || got.Provenance.CreatedBy != "interceptor_v1" {
		t.Errorf("get = %+v", got)
	}

	// Filters
	byStatus, _ := store.List(ctx, repository.ListFilter{Status: repository.StatusDraft})
	if len(byStatus) != 1 {
		t.Errorf("list by status = %d, want 1", len(byStatus))
	}
	byRef, _ := store.List(ctx, repository.ListFilter{OntologyRef: "domain.web"})
	if len(byRef) != 1 {
		t.Errorf("list by ontology_ref = %d, want 1", len(byRef))
	}
	none, _ := store.List(ctx, repository.ListFilter{Status: repository.StatusApproved})
	if len(none) != 0 {
		t.Errorf("list approved = %d, want 0", len(none))
	}

	if _, err := store.Get(ctx, "00000000-0000-0000-0000-000000000000"); !errors.Is(err, repository.ErrNotFound) {
		t.Errorf("get missing = %v, want ErrNotFound", err)
	}
}

// TestIntegrationVersioningAndDedup covers E02-AC-5 (E02-F04).
func TestIntegrationVersioningAndDedup(t *testing.T) {
	store := setupRepoStore(t)
	ctx := context.Background()

	v1, err := store.Upsert(ctx, draftArtifact("versioned"))
	if err != nil {
		t.Fatal(err)
	}

	// Same content: no new version.
	same, err := store.Upsert(ctx, draftArtifact("versioned"))
	if err != nil {
		t.Fatal(err)
	}
	if same.Version != v1.Version {
		t.Errorf("same content bumped version %s -> %s", v1.Version, same.Version)
	}

	// Changed content: minor bump + version history entry.
	changed := draftArtifact("versioned")
	changed.Content = map[string]any{"steps": []any{"different"}}
	v2, err := store.Upsert(ctx, changed)
	if err != nil {
		t.Fatal(err)
	}
	if v2.Version != "0.2.0" {
		t.Errorf("version after change = %s, want 0.2.0", v2.Version)
	}

	history, err := store.VersionHistory(ctx, v1.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(history) != 2 {
		t.Errorf("version history = %d entries, want 2", len(history))
	}
}

// TestIntegrationStatusTransitions covers ADR-008 enforcement in store.
func TestIntegrationStatusTransitions(t *testing.T) {
	store := setupRepoStore(t)
	ctx := context.Background()

	a, err := store.Upsert(ctx, draftArtifact("transitions"))
	if err != nil {
		t.Fatal(err)
	}

	// draft -> experimental: allowed
	if err := store.UpdateStatus(ctx, a.ID, repository.StatusExperimental); err != nil {
		t.Errorf("draft->experimental: %v", err)
	}
	// experimental -> approved: forbidden
	if err := store.UpdateStatus(ctx, a.ID, repository.StatusApproved); err == nil {
		t.Error("experimental->approved accepted, want error")
	}
	// experimental -> verified -> approved: allowed
	if err := store.UpdateStatus(ctx, a.ID, repository.StatusVerified); err != nil {
		t.Errorf("experimental->verified: %v", err)
	}
	if err := store.UpdateStatus(ctx, a.ID, repository.StatusApproved); err != nil {
		t.Errorf("verified->approved: %v", err)
	}

	// P5: every transition is appended to provenance.promotion_history.
	got, err := store.Get(ctx, a.ID)
	if err != nil {
		t.Fatal(err)
	}
	hist := got.Provenance.PromotionHistory
	want := [][2]string{
		{"draft", "experimental"},
		{"experimental", "verified"},
		{"verified", "approved"},
	}
	if len(hist) != len(want) {
		t.Fatalf("promotion_history len = %d, want %d: %+v", len(hist), len(want), hist)
	}
	for i, w := range want {
		if hist[i].From != w[0] || hist[i].To != w[1] {
			t.Errorf("promotion_history[%d] = %s->%s, want %s->%s", i, hist[i].From, hist[i].To, w[0], w[1])
		}
		if hist[i].At.IsZero() {
			t.Errorf("promotion_history[%d] has zero timestamp", i)
		}
	}
}

// TestIntegrationVectorSearch covers E02-AC-3 (E02-F03).
func TestIntegrationVectorSearch(t *testing.T) {
	store := setupRepoStore(t)
	ctx := context.Background()

	mkEmbedding := func(seed float32) []float32 {
		v := make([]float32, 384)
		for i := range v {
			v[i] = seed
		}
		v[0] = 1 // keep vectors non-degenerate
		return v
	}

	a := draftArtifact("near")
	a.Embedding = mkEmbedding(0.9)
	if _, err := store.Upsert(ctx, a); err != nil {
		t.Fatal(err)
	}

	b := draftArtifact("far")
	b.Content = map[string]any{"steps": []any{"x"}}
	b.Embedding = mkEmbedding(-0.9)
	if _, err := store.Upsert(ctx, b); err != nil {
		t.Fatal(err)
	}

	results, err := store.SearchByEmbedding(ctx, mkEmbedding(0.89), 10, 0.5)
	if err != nil {
		t.Fatalf("search: %v", err)
	}
	if len(results) == 0 {
		t.Fatal("no results above threshold")
	}
	if results[0].Artifact.Name != "near" {
		t.Errorf("top result = %s, want near", results[0].Artifact.Name)
	}
	for _, r := range results {
		if r.Artifact.Name == "far" {
			t.Error("dissimilar artifact above 0.5 threshold")
		}
	}

	// Same search through the gRPC surface.
	srv := repository.NewGRPCServer(store)
	resp, err := srv.SearchByEmbedding(ctx, &repositoryv1.SearchByEmbeddingRequest{
		Embedding:     mkEmbedding(0.89),
		TopK:          10,
		MinSimilarity: 0.5,
	})
	if err != nil {
		t.Fatalf("grpc search: %v", err)
	}
	if len(resp.GetResults()) == 0 || resp.GetResults()[0].GetArtifact().GetName() != "near" {
		t.Errorf("grpc top result = %+v", resp.GetResults())
	}
	if resp.GetResults()[0].GetSimilarity() <= 0.5 {
		t.Errorf("similarity = %f, want > 0.5", resp.GetResults()[0].GetSimilarity())
	}
}
