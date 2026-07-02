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

	"github.com/aes-platform/aes/internal/interceptor"
	"github.com/aes-platform/aes/internal/ontology"
	"github.com/aes-platform/aes/migrations"
	"github.com/aes-platform/aes/pkg/testutil"
)

func setupOntologyStore(t *testing.T) *ontology.Store {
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
		t.Fatalf("migrate up: %v", err)
	}
	m.Close()

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	return ontology.NewStore(db)
}

// TestIntegrationEntityTypeCRUD covers E01-AC-1.
func TestIntegrationEntityTypeCRUD(t *testing.T) {
	store := setupOntologyStore(t)
	ctx := context.Background()

	created, err := store.CreateEntityType(ctx, ontology.EntityType{
		Name:   "http-skill",
		Kind:   ontology.KindSkill,
		Schema: map[string]any{"type": "object"},
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if created.ID == "" || created.Version != "0.1.0" {
		t.Errorf("created = %+v, want generated id and version 0.1.0", created)
	}

	got, err := store.GetEntityType(ctx, created.ID)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if got.Name != "http-skill" || got.Kind != ontology.KindSkill {
		t.Errorf("get = %+v", got)
	}

	// List with kind filter
	list, err := store.ListEntityTypes(ctx, ontology.KindSkill)
	if err != nil || len(list) != 1 {
		t.Fatalf("list = %v items, err %v; want 1", len(list), err)
	}
	empty, err := store.ListEntityTypes(ctx, ontology.KindReflex)
	if err != nil || len(empty) != 0 {
		t.Errorf("list(reflex) = %v items, want 0", len(empty))
	}

	// Update schema
	updated, err := store.UpdateEntityTypeSchema(ctx, created.ID, map[string]any{"type": "object", "required": []any{"x"}})
	if err != nil {
		t.Fatalf("update: %v", err)
	}
	if _, ok := updated.Schema["required"]; !ok {
		t.Error("schema not updated")
	}

	// Delete
	if err := store.DeleteEntityType(ctx, created.ID); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if _, err := store.GetEntityType(ctx, created.ID); !errors.Is(err, ontology.ErrNotFound) {
		t.Errorf("get after delete = %v, want ErrNotFound", err)
	}
}

// TestIntegrationRelations covers E01-AC-2.
func TestIntegrationRelations(t *testing.T) {
	store := setupOntologyStore(t)
	ctx := context.Background()

	a, _ := store.CreateEntityType(ctx, ontology.EntityType{Name: "a", Kind: ontology.KindSkill})
	b, _ := store.CreateEntityType(ctx, ontology.EntityType{Name: "b", Kind: ontology.KindDSLTool})

	rel, err := store.CreateRelation(ctx, ontology.Relation{
		FromEntityID: a.ID, ToEntityID: b.ID, Type: ontology.RelationRequires,
	})
	if err != nil {
		t.Fatalf("create relation: %v", err)
	}
	if rel.ID == "" {
		t.Error("relation id not generated")
	}

	// Duplicate rejected by unique constraint
	if _, err := store.CreateRelation(ctx, ontology.Relation{
		FromEntityID: a.ID, ToEntityID: b.ID, Type: ontology.RelationRequires,
	}); err == nil {
		t.Error("duplicate relation accepted")
	}

	// Query by either endpoint
	fromA, _ := store.ListRelationsByEntity(ctx, a.ID)
	fromB, _ := store.ListRelationsByEntity(ctx, b.ID)
	if len(fromA) != 1 || len(fromB) != 1 {
		t.Errorf("relations by entity: a=%d b=%d, want 1/1", len(fromA), len(fromB))
	}

	// Cascade on entity delete
	if err := store.DeleteEntityType(ctx, a.ID); err != nil {
		t.Fatal(err)
	}
	left, _ := store.ListRelationsByEntity(ctx, b.ID)
	if len(left) != 0 {
		t.Errorf("relations after cascade delete = %d, want 0", len(left))
	}
}

// TestIntegrationSchemaVersion covers E01-AC-4.
func TestIntegrationSchemaVersion(t *testing.T) {
	store := setupOntologyStore(t)

	v, err := store.SchemaVersion(context.Background())
	if err != nil {
		t.Fatalf("schema version: %v", err)
	}
	if v != "1.0.0" {
		t.Errorf("version = %q, want 1.0.0", v)
	}
}

// TestIntegrationSchemaVersionAutoBump covers P14: every schema mutation
// increments the global semver — additive changes bump minor, breaking
// ones bump major.
func TestIntegrationSchemaVersionAutoBump(t *testing.T) {
	store := setupOntologyStore(t)
	ctx := context.Background()

	version := func() string {
		t.Helper()
		v, err := store.SchemaVersion(ctx)
		if err != nil {
			t.Fatal(err)
		}
		return v
	}

	et, err := store.CreateEntityType(ctx, ontology.EntityType{Name: "t", Kind: ontology.KindSkill})
	if err != nil {
		t.Fatal(err)
	}
	if v := version(); v != "1.1.0" {
		t.Errorf("after create = %s, want 1.1.0 (minor bump)", v)
	}

	if _, err := store.UpdateEntityTypeSchema(ctx, et.ID, map[string]any{"type": "object"}); err != nil {
		t.Fatal(err)
	}
	if v := version(); v != "2.0.0" {
		t.Errorf("after schema update = %s, want 2.0.0 (major bump)", v)
	}

	if err := store.DeleteEntityType(ctx, et.ID); err != nil {
		t.Fatal(err)
	}
	if v := version(); v != "3.0.0" {
		t.Errorf("after delete = %s, want 3.0.0 (major bump)", v)
	}
}

// TestIntegrationOntologyValidatorForCandidates covers P13: a registered
// skill schema gates interceptor candidates.
func TestIntegrationOntologyValidatorForCandidates(t *testing.T) {
	store := setupOntologyStore(t)
	ctx := context.Background()

	if _, err := store.CreateEntityType(ctx, ontology.EntityType{
		Name: "skill-meta",
		Kind: ontology.KindSkill,
		Schema: map[string]any{
			"required":   []any{"name", "steps"},
			"properties": map[string]any{"name": map[string]any{"type": "string"}},
		},
	}); err != nil {
		t.Fatal(err)
	}

	validator := interceptor.NewOntologyValidator(store)

	ok := interceptor.BuildCandidate(interceptor.ReadyPattern{
		Tools: []string{"fetch", "parse"}, Occurrences: 5, Sessions: []string{"s"},
	})
	if errs, err := validator.ValidateCandidate(ctx, ok); err != nil || len(errs) != 0 {
		t.Errorf("valid candidate rejected: errs=%v err=%v", errs, err)
	}
	if len(ok.GetOntologyRefs()) == 0 {
		t.Error("candidate has no ontology_refs")
	}

	bad := interceptor.BuildCandidate(interceptor.ReadyPattern{
		Tools: []string{"fetch"}, Occurrences: 5, Sessions: []string{"s"},
	})
	bad.Content = nil // drop steps → violates required
	if errs, err := validator.ValidateCandidate(ctx, bad); err != nil || len(errs) == 0 {
		t.Errorf("invalid candidate accepted: errs=%v err=%v", errs, err)
	}
}
