package ontology

import (
	"context"
	"database/sql"
	"testing"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	"github.com/golang-migrate/migrate/v4/source/iofs"
	_ "github.com/lib/pq"

	ontologyv1 "github.com/aes-platform/aes/gen/ontology/v1"
	"github.com/aes-platform/aes/migrations"
	"github.com/aes-platform/aes/pkg/testutil"
)

func setupOntologyDB(t *testing.T) (*Store, *sql.DB) {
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
	t.Cleanup(func() { _ = db.Close() })
	return NewStore(db), db
}

func TestValidateOntologyRefs(t *testing.T) {
	store, _ := setupOntologyDB(t)
	ctx := context.Background()

	_, err := store.CreateEntityType(ctx, EntityType{
		Name: "Skill", Kind: KindSkill, Schema: map[string]any{"type": "object"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := store.UpsertTaxonomyDomain(ctx, TaxonomyDomain{Name: "domain.web"}); err != nil {
		t.Fatal(err)
	}
	if err := store.UpsertTaxonomyDomain(ctx, TaxonomyDomain{Name: "package.demo", Parent: "", Description: "demo package"}); err != nil {
		t.Fatal(err)
	}

	errs, err := store.ValidateOntologyRefs(ctx, []string{"Skill", "domain.web", "package.demo", "action.read"})
	if err != nil || len(errs) != 0 {
		t.Fatalf("valid refs rejected: errs=%v err=%v", errs, err)
	}

	errs, err = store.ValidateOntologyRefs(ctx, []string{"Skill", "domain.missing", "Ghost"})
	if err != nil {
		t.Fatal(err)
	}
	if len(errs) != 2 {
		t.Fatalf("errs = %v, want 2 violations", errs)
	}
}

func TestOntologyListPagination(t *testing.T) {
	store, _ := setupOntologyDB(t)
	ctx := context.Background()
	srv := NewGRPCServer(store)

	for i := 0; i < 5; i++ {
		name := string(rune('a'+i)) + "-type"
		if _, err := store.CreateEntityType(ctx, EntityType{
			Name: name, Kind: KindSkill, Schema: map[string]any{"type": "object"},
		}); err != nil {
			t.Fatal(err)
		}
	}

	page1, err := srv.ListEntityTypes(ctx, &ontologyv1.ListEntityTypesRequest{PageSize: 2})
	if err != nil {
		t.Fatal(err)
	}
	if len(page1.EntityTypes) != 2 || page1.NextPageToken == "" {
		t.Fatalf("page1 = %d items, token %q", len(page1.EntityTypes), page1.NextPageToken)
	}

	page2, err := srv.ListEntityTypes(ctx, &ontologyv1.ListEntityTypesRequest{
		PageSize:  2,
		PageToken: page1.NextPageToken,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(page2.EntityTypes) != 2 {
		t.Fatalf("page2 len = %d, want 2", len(page2.EntityTypes))
	}
	if page1.EntityTypes[0].Name == page2.EntityTypes[0].Name {
		t.Error("pages overlap")
	}
}

func TestIsDomainRef(t *testing.T) {
	if !IsDomainRef("domain.web") {
		t.Error("domain.web not recognized")
	}
	if IsDomainRef("Skill") {
		t.Error("entity name mistaken for domain")
	}
}
