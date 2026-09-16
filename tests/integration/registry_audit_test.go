package integration

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/source/iofs"
	_ "github.com/lib/pq"

	registryv1 "github.com/aes-platform/aes/gen/registry/v1"
	"github.com/aes-platform/aes/internal/audit"
	"github.com/aes-platform/aes/internal/federation"
	"github.com/aes-platform/aes/internal/ontology"
	"github.com/aes-platform/aes/internal/registry"
	"github.com/aes-platform/aes/internal/repository"
	"github.com/aes-platform/aes/migrations"
	"github.com/aes-platform/aes/pkg/testutil"
)

func TestIntegrationRegistryToolAuditOnSyncAndDelete(t *testing.T) {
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

	ctx := context.Background()
	store := registry.NewStore(db)
	repoStore := repository.NewStore(db)
	ontStore := ontology.NewStore(db)
	mirror := registry.NewCatalogMirror(db, repoStore, ontStore, nil)
	auditor := registry.NewToolAuditor(audit.NewWriter(db))
	factory := federation.NewDefaultFactory(func(ctx context.Context, name string, args map[string]any) (map[string]any, error) {
		return map[string]any{"tool": name}, nil
	})
	syncer := registry.NewServiceSyncer(store, factory, nil, mirror, auditor)
	grpcSrv := registry.NewGRPCServer(store, syncer, mirror, auditor)

	created, err := grpcSrv.CreateToolSource(ctx, &registryv1.CreateToolSourceRequest{
		Name:   "audit-mcp",
		Kind:   registryv1.ToolSourceKind_TOOL_SOURCE_KIND_MCP_HTTP,
		Config: mustStruct(t, map[string]any{"url": mock.URL}),
	})
	if err != nil {
		t.Fatal(err)
	}
	sourceID := created.GetSource().GetId()

	if n := countAuditAction(ctx, db, "tool_source.registered"); n != 1 {
		t.Fatalf("tool_source.registered rows = %d, want 1", n)
	}

	// CreateToolSource kicks off a background Sync; wait for it instead of racing a second Sync.
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		if countAuditAction(ctx, db, "tool_source.synced") >= 1 &&
			countAuditAction(ctx, db, "tool.registered") >= 1 {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	if n := countAuditAction(ctx, db, "tool.registered"); n < 1 {
		t.Fatalf("tool.registered rows = %d, want at least 1", n)
	}
	if n := countAuditAction(ctx, db, "tool.ontology.registered"); n < 1 {
		t.Fatalf("tool.ontology.registered rows = %d, want at least 1", n)
	}
	if n := countAuditAction(ctx, db, "tool_source.synced"); n < 1 {
		t.Fatalf("tool_source.synced rows = %d, want at least 1", n)
	}

	if _, err := grpcSrv.DeleteToolSource(ctx, &registryv1.DeleteToolSourceRequest{Id: sourceID}); err != nil {
		t.Fatal(err)
	}
	if n := countAuditAction(ctx, db, "tool.removed"); n < 1 {
		t.Fatalf("tool.removed rows = %d, want at least 1", n)
	}
	if n := countAuditAction(ctx, db, "tool.ontology.removed"); n < 1 {
		t.Fatalf("tool.ontology.removed rows = %d, want at least 1", n)
	}
	if n := countAuditAction(ctx, db, "tool_source.deleted"); n != 1 {
		t.Fatalf("tool_source.deleted rows = %d, want 1", n)
	}
}

func countAuditAction(ctx context.Context, db *sql.DB, action string) int {
	var n int
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM audit_log WHERE action = $1`, action).Scan(&n); err != nil {
		panic(err)
	}
	return n
}
