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
	"github.com/aes-platform/aes/internal/registry"
	"github.com/aes-platform/aes/migrations"
	"github.com/aes-platform/aes/pkg/testutil"
)

func TestIntegrationToolRegistryCRUDAndSync(t *testing.T) {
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

	store := registry.NewStore(db)
	factory := federation.NewDefaultFactory(func(ctx context.Context, name string, args map[string]any) (map[string]any, error) {
		return map[string]any{"tool": name}, nil
	})
	syncer := registry.NewServiceSyncer(store, factory, nil, nil, nil)

	ctx := context.Background()
	created, err := store.Create(ctx, "baseline-builtin", registryv1.ToolSourceKind_TOOL_SOURCE_KIND_BUILTIN, map[string]any{
		"tools": []any{"echo", "fetch"},
	}, "baseline-builtin")
	if err != nil {
		t.Fatal(err)
	}

	updated, n, err := syncer.Sync(ctx, created.ID)
	if err != nil {
		t.Fatal(err)
	}
	if n != 2 {
		t.Fatalf("synced %d tools, want 2", n)
	}
	if updated.Status != registryv1.ToolSourceStatus_TOOL_SOURCE_STATUS_ACTIVE {
		t.Fatalf("status %v", updated.Status)
	}

	cached, err := store.ListCachedTools(ctx, created.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(cached) != 2 {
		t.Fatalf("cached tools: %+v", cached)
	}
	if cached[0].NamespacedName != federation.NamespacedName(created.NamespaceKey(), cached[0].Name) {
		t.Fatalf("namespaced name mismatch: %s (key=%s)", cached[0].NamespacedName, created.NamespaceKey())
	}

	// Builtin provider executes through factory routing.
	srcModel := federation.Source{
		ID: created.ID, Name: created.Name, Kind: created.Kind, Config: created.Config,
	}
	out, err := factory.CallTool(ctx, srcModel, "echo", map[string]any{"x": 1})
	if err != nil {
		t.Fatal(err)
	}
	if out["tool"] != "echo" {
		t.Fatalf("call result: %+v", out)
	}

	// Idempotent list.
	items, err := store.List(ctx, registryv1.ToolSourceKind_TOOL_SOURCE_KIND_UNSPECIFIED, registryv1.ToolSourceStatus_TOOL_SOURCE_STATUS_UNSPECIFIED)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 {
		t.Fatalf("list len %d", len(items))
	}
}
