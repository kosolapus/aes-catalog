package seed_test

import (
	"context"
	"database/sql"
	"testing"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	"github.com/golang-migrate/migrate/v4/source/iofs"
	_ "github.com/lib/pq"

	"github.com/aes-platform/aes/internal/ontology"
	"github.com/aes-platform/aes/internal/repository"
	"github.com/aes-platform/aes/internal/seed"
	"github.com/aes-platform/aes/migrations"
	"github.com/aes-platform/aes/pkg/testutil"
)

func setupSeedTest(t *testing.T) (context.Context, *repository.Store, *ontology.Store) {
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
		t.Fatal(err)
	}
	m.Close()

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	return context.Background(), repository.NewStore(db), ontology.NewStore(db)
}

func TestSeedCreatesApprovedArtifacts(t *testing.T) {
	ctx, repo, ont := setupSeedTest(t)

	report, err := seed.StaticTools(ctx, repo, ont)
	if err != nil {
		t.Fatal(err)
	}
	if report.Created != len(seed.BaselineStaticTools) {
		t.Fatalf("created = %d, want %d", report.Created, len(seed.BaselineStaticTools))
	}

	for _, tool := range seed.BaselineStaticTools {
		art, err := repo.GetByName(ctx, tool.Name)
		if err != nil {
			t.Fatalf("get %s: %v", tool.Name, err)
		}
		if art.Type != repository.TypeTool {
			t.Errorf("%s type = %s, want tool", tool.Name, art.Type)
		}
		if art.Status != repository.StatusPublished {
			t.Errorf("%s status = %s, want approved", tool.Name, art.Status)
		}
		if art.Provenance.CreatedBy != "static_seed_v2" {
			t.Errorf("%s provenance = %q, want static_seed_v2", tool.Name, art.Provenance.CreatedBy)
		}
	}
}

func TestSeedIdempotentRefresh(t *testing.T) {
	ctx, repo, ont := setupSeedTest(t)

	first, err := seed.StaticTools(ctx, repo, ont)
	if err != nil {
		t.Fatal(err)
	}
	if first.Created != len(seed.BaselineStaticTools) {
		t.Fatalf("first created = %d, want %d", first.Created, len(seed.BaselineStaticTools))
	}

	second, err := seed.StaticTools(ctx, repo, ont)
	if err != nil {
		t.Fatal(err)
	}
	if second.Created != 0 || second.Updated != 0 {
		t.Fatalf("second run = %+v, want all unchanged", second)
	}
	if second.Unchanged != len(seed.BaselineStaticTools) {
		t.Fatalf("unchanged = %d, want %d", second.Unchanged, len(seed.BaselineStaticTools))
	}
}

func TestSeedStaticTools(t *testing.T) {
	ctx, repo, ont := setupSeedTest(t)

	if _, err := seed.StaticTools(ctx, repo, ont); err != nil {
		t.Fatal(err)
	}
	if _, err := seed.StaticTools(ctx, repo, ont); err != nil {
		t.Fatal(err)
	}

	types, err := ont.ListEntityTypes(ctx, ontology.KindDSLTool)
	if err != nil {
		t.Fatal(err)
	}
	if len(types) < len(seed.BaselineStaticTools)+1 {
		t.Fatalf("dsl_tool entity types = %d, want >= %d", len(types), len(seed.BaselineStaticTools)+1)
	}
}
