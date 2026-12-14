package ontology

import (
	"context"
	"database/sql"
	"testing"

	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/source/iofs"
	_ "github.com/lib/pq"

	"github.com/aes-platform/aes/migrations"
	"github.com/aes-platform/aes/pkg/testutil"
)

func TestTaxonomyDomainCRUD(t *testing.T) {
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

	store := NewStore(db)
	ctx := context.Background()

	root, err := store.CreateTaxonomyDomain(ctx, TaxonomyDomain{
		Name:        "domain.data",
		Description: "Data domain",
	})
	if err != nil {
		t.Fatal(err)
	}
	child, err := store.CreateTaxonomyDomain(ctx, TaxonomyDomain{
		Name:        "domain.data.fetch",
		Parent:      root.Name,
		Description: "Fetch",
	})
	if err != nil {
		t.Fatal(err)
	}
	list, err := store.ListTaxonomyDomains(ctx)
	if err != nil || len(list) < 2 {
		t.Fatalf("list domains: %v err=%v", list, err)
	}
	updated, err := store.UpdateTaxonomyDomain(ctx, child.Name, "Fetch ops", root.Name)
	if err != nil {
		t.Fatal(err)
	}
	if updated.Description != "Fetch ops" {
		t.Fatalf("update label = %q", updated.Description)
	}
	if err := store.DeleteTaxonomyDomain(ctx, child.Name); err != nil {
		t.Fatal(err)
	}
}
