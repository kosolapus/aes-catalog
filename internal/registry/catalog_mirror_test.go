package registry_test

import (
	"context"
	"database/sql"
	"testing"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	"github.com/golang-migrate/migrate/v4/source/iofs"
	_ "github.com/lib/pq"

	"github.com/aes-platform/aes/internal/registry"
	"github.com/aes-platform/aes/internal/repository"
	"github.com/aes-platform/aes/migrations"
	"github.com/aes-platform/aes/pkg/testutil"
)

func TestCatalogMirrorResyncPreservesOperatorEdits(t *testing.T) {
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

	ctx := context.Background()
	repo := repository.NewStore(db)
	mirror := registry.NewCatalogMirror(db, repo, nil, nil)

	sourceID := "11111111-1111-1111-1111-111111111111"
	tools := []registry.CachedTool{{
		Name:           "search",
		NamespacedName: "demo__search",
		Description:    "Search upstream",
		InputSchema:    map[string]any{"type": "object", "properties": map[string]any{"q": map[string]any{"type": "string"}}},
	}}

	if _, err := mirror.SyncTools(ctx, registry.ToolSource{ID: sourceID, Slug: "demo"}, tools); err != nil {
		t.Fatal(err)
	}

	art, err := repo.GetByName(ctx, "demo__search")
	if err != nil {
		t.Fatal(err)
	}
	if err := repo.UpdateOntologyRefs(ctx, art.ID, []string{"domain.web", "stack.search", "risk.low"}, repository.TransitionMeta{Actor: "admin"}); err != nil {
		t.Fatal(err)
	}
	if err := repo.UpdateStatus(ctx, art.ID, repository.StatusDeprecated, repository.TransitionMeta{Actor: "admin"}); err != nil {
		t.Fatal(err)
	}

	tools[0].Description = "Search upstream v2"
	tools[0].InputSchema = map[string]any{
		"type": "object",
		"properties": map[string]any{
			"q":     map[string]any{"type": "string"},
			"limit": map[string]any{"type": "integer"},
		},
	}
	if _, err := mirror.SyncTools(ctx, registry.ToolSource{ID: sourceID, Slug: "demo"}, tools); err != nil {
		t.Fatal(err)
	}

	after, err := repo.GetByName(ctx, "demo__search")
	if err != nil {
		t.Fatal(err)
	}
	if after.Status != repository.StatusDeprecated {
		t.Errorf("status = %s, want deprecated (operator edit preserved)", after.Status)
	}
	wantRefs := []string{"domain.web", "stack.search", "risk.low"}
	if len(after.OntologyRefs) != len(wantRefs) {
		t.Fatalf("ontology_refs = %v, want %v", after.OntologyRefs, wantRefs)
	}
	for i, ref := range wantRefs {
		if after.OntologyRefs[i] != ref {
			t.Errorf("ontology_refs[%d] = %q, want %q", i, after.OntologyRefs[i], ref)
		}
	}
	upstream, _ := after.Content["upstream"].(map[string]any)
	if upstream == nil {
		t.Fatal("missing content.upstream snapshot after resync")
	}
	if upstream["description"] != "Search upstream v2" {
		t.Errorf("upstream description = %v, want Search upstream v2", upstream["description"])
	}
	schema, _ := after.ParametersSchema["properties"].(map[string]any)
	if schema["limit"] == nil {
		t.Errorf("parameters_schema not updated from upstream: %v", after.ParametersSchema)
	}
}

func TestMergeFederatedToolPreservesDescription(t *testing.T) {
	existing := repository.Artifact{
		Name:             "demo__search",
		Description:      "Operator description",
		Status:           repository.StatusDraft,
		OntologyRefs:     []string{"domain.web"},
		Content:          map[string]any{"kind": "federated_tool", "catalog_kind": "federated_tool"},
		ParametersSchema: map[string]any{"type": "object"},
	}
	incoming := repository.Artifact{
		Name:        "demo__search",
		Description: "Upstream description",
		Type:        repository.TypeTool,
		Content: map[string]any{
			"kind": "federated_tool", "catalog_kind": "federated_tool",
			"source_id": "src", "tool_name": "search", "federated": true,
		},
		ParametersSchema: map[string]any{"type": "object", "properties": map[string]any{"q": map[string]any{"type": "string"}}},
	}
	merged := registry.MergeFederatedTool(existing, incoming)
	if merged.Description != "Operator description" {
		t.Errorf("description = %q, want operator value preserved", merged.Description)
	}
	if merged.Status != repository.StatusDraft {
		t.Errorf("status = %s, want experimental", merged.Status)
	}
	if merged.OntologyRefs[0] != "domain.web" {
		t.Errorf("ontology_refs = %v, want preserved", merged.OntologyRefs)
	}
}
