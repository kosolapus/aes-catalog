package integration

import (
	"context"
	"database/sql"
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

func setupProvenanceStore(t *testing.T) (*repository.Store, *sql.DB) {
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
	return repository.NewStore(db), db
}

// TestProvenancePanelData verifies GetArtifactProvenance returns structured
// parents, sessions and promotion chain for the admin ProvenancePanel (ADR-013 §15).
func TestProvenancePanelData(t *testing.T) {
	store, _ := setupProvenanceStore(t)
	ctx := context.Background()

	parent, err := store.Upsert(ctx, draftArtifact("parent-tool"))
	if err != nil {
		t.Fatal(err)
	}

	child := draftArtifact("child-tool")
	child.Provenance = repository.Provenance{
		SourceSessions:  []string{"sess-provenance-1"},
		ParentArtifacts: []string{parent.ID},
		CreatedBy:       "interceptor_v1",
	}
	created, err := store.Upsert(ctx, child)
	if err != nil {
		t.Fatal(err)
	}

	if err := store.UpdateStatus(ctx, created.ID, repository.StatusExperimental,
		repository.TransitionMeta{Actor: "test", Reason: "smoke", Trigger: "test"}); err != nil {
		t.Fatal(err)
	}

	srv := repository.NewGRPCServer(store)
	resp, err := srv.GetArtifactProvenance(ctx, &repositoryv1.GetArtifactProvenanceRequest{Id: created.ID})
	if err != nil {
		t.Fatalf("GetArtifactProvenance: %v", err)
	}

	if resp.GetCreatedBy() != "interceptor_v1" {
		t.Errorf("created_by = %q", resp.GetCreatedBy())
	}
	if len(resp.GetParents()) != 1 || resp.GetParents()[0].GetName() != "parent-tool" {
		t.Errorf("parents = %+v", resp.GetParents())
	}
	if len(resp.GetSourceSessions()) != 1 || resp.GetSourceSessions()[0].GetSessionId() != "sess-provenance-1" {
		t.Errorf("source_sessions = %+v", resp.GetSourceSessions())
	}
	if len(resp.GetPromotionChain()) != 1 || resp.GetPromotionChain()[0].GetToStatus() != "experimental" {
		t.Errorf("promotion_chain = %+v", resp.GetPromotionChain())
	}
}
