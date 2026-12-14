package integration

import (
	"context"
	"database/sql"
	"testing"

	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/source/iofs"
	_ "github.com/lib/pq"

	registryv1 "github.com/aes-platform/aes/gen/registry/v1"
	"github.com/aes-platform/aes/internal/federation"
	"github.com/aes-platform/aes/internal/ontology"
	"github.com/aes-platform/aes/internal/registry"
	"github.com/aes-platform/aes/internal/repository"
	"github.com/aes-platform/aes/migrations"
	"github.com/aes-platform/aes/pkg/testutil"
)

func TestIntegrationToolRegistryMCPHTTPSync(t *testing.T) {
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

	mock := startMockMCPServer(t)
	defer mock.Close()

	store := registry.NewStore(db)
	repoStore := repository.NewStore(db)
	ontStore := ontology.NewStore(db)
	mirror := registry.NewCatalogMirror(db, repoStore, ontStore, nil)
	factory := federation.NewDefaultFactory(func(ctx context.Context, name string, args map[string]any) (map[string]any, error) {
		return map[string]any{"tool": name}, nil
	})
	syncer := registry.NewServiceSyncer(store, factory, nil, mirror, nil)

	ctx := context.Background()
	created, err := store.Create(ctx, "external-mcp", registryv1.ToolSourceKind_TOOL_SOURCE_KIND_MCP_HTTP, map[string]any{
		"url": mock.URL,
	}, "external-mcp")
	if err != nil {
		t.Fatal(err)
	}

	updated, n, err := syncer.Sync(ctx, created.ID)
	if err != nil {
		t.Fatalf("sync: %v", err)
	}
	if n != 1 {
		t.Fatalf("synced %d tools, want 1", n)
	}
	if updated.Status != registryv1.ToolSourceStatus_TOOL_SOURCE_STATUS_ACTIVE {
		t.Fatalf("status %v, want ACTIVE", updated.Status)
	}

	cached, err := store.ListCachedTools(ctx, created.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(cached) != 1 {
		t.Fatalf("cached tools: %+v", cached)
	}
	if cached[0].Name != "echo" {
		t.Fatalf("tool name = %q", cached[0].Name)
	}
	wantNS := federation.NamespacedName(created.NamespaceKey(), "echo")
	if cached[0].NamespacedName != wantNS {
		t.Fatalf("namespaced = %q, want %q", cached[0].NamespacedName, wantNS)
	}

	art, err := repoStore.GetByName(ctx, wantNS)
	if err != nil {
		t.Fatalf("federated artifact missing from repository: %v", err)
	}
	if art.Status != repository.StatusPublished {
		t.Errorf("artifact status = %s, want approved", art.Status)
	}
	if art.Type != repository.TypeTool {
		t.Errorf("artifact type = %s, want tool", art.Type)
	}
	if art.Content["kind"] != "federated_tool" {
		t.Errorf("artifact kind = %v, want federated_tool", art.Content["kind"])
	}
	if art.Provenance.CreatedBy != "federation_sync" {
		t.Errorf("provenance = %q, want federation_sync", art.Provenance.CreatedBy)
	}

	types, err := ontStore.ListEntityTypes(ctx, ontology.KindDSLTool)
	if err != nil {
		t.Fatal(err)
	}
	foundType := false
	for _, et := range types {
		if et.Name == wantNS {
			foundType = true
			break
		}
	}
	if !foundType {
		t.Fatalf("ontology dsl_tool type %q not found", wantNS)
	}
}
