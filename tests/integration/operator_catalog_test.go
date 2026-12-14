package integration

import (
	"context"
	"database/sql"
	"testing"

	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/source/iofs"
	_ "github.com/lib/pq"

	"github.com/aes-platform/aes/internal/repository"
	"github.com/aes-platform/aes/migrations"
	"github.com/aes-platform/aes/pkg/testutil"
)

func TestIntegrationCatalogKindFilter(t *testing.T) {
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
	t.Cleanup(func() { _ = db.Close() })

	store := repository.NewStore(db)
	ctx := context.Background()

	_, err = store.Upsert(ctx, repository.Artifact{
		Name:        "fed-tool",
		Type:        repository.TypeTool,
		Status:      repository.StatusPublished,
		Version:     "1.0.0",
		Description: "federated",
		Content:     map[string]any{"catalog_kind": "federated_tool", "kind": "federated_tool"},
	})
	if err != nil {
		t.Fatal(err)
	}
	_, err = store.Upsert(ctx, repository.Artifact{
		Name:        "evolved-skill",
		Type:        repository.TypeSkill,
		Status:      repository.StatusPublished,
		Version:     "1.0.0",
		Description: "evolved",
		Content:     map[string]any{"catalog_kind": "evolved_skill", "steps": []any{}},
	})
	if err != nil {
		t.Fatal(err)
	}

	fed, err := store.List(ctx, repository.ListFilter{CatalogKind: "federated_tool"})
	if err != nil || len(fed) != 1 || fed[0].Name != "fed-tool" {
		t.Fatalf("federated filter: %+v err=%v", fed, err)
	}
	skills, err := store.List(ctx, repository.ListFilter{CatalogKind: "evolved_skill", Type: repository.TypeSkill})
	if err != nil || len(skills) != 1 || skills[0].Name != "evolved-skill" {
		t.Fatalf("evolved_skill filter: %+v err=%v", skills, err)
	}
}
