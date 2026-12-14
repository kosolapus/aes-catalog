package integration

import (
	"context"
	"database/sql"
	"encoding/json"
	"testing"
	"time"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	"github.com/golang-migrate/migrate/v4/source/iofs"
	_ "github.com/lib/pq"

	"github.com/aes-platform/aes/internal/repository"
	"github.com/aes-platform/aes/migrations"
	"github.com/aes-platform/aes/pkg/testutil"
)

// TestDeprecatedArchiveBeforeDelete covers ADR-008 §6: deprecated artifacts
// are exported to aes-archives before PostgreSQL hard delete.
func TestDeprecatedArchiveBeforeDelete(t *testing.T) {
	dsn := testutil.StartPostgres(t)
	endpoint, accessKey, secretKey := testutil.StartMinio(t)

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

	ctx := context.Background()
	store := repository.NewStore(db)
	archiver, err := repository.NewArchiveStore(ctx, endpoint, accessKey, secretKey, false)
	if err != nil {
		t.Fatal(err)
	}

	oldDep, err := store.Upsert(ctx, repository.Artifact{
		Name: "archive-me", Type: repository.TypeSkill, Status: repository.StatusDeprecated,
		Description: "to be archived",
		Content:     map[string]any{"payload": true},
		Provenance: repository.Provenance{
			CreatedBy: "test",
			PromotionHistory: []repository.PromotionRecord{
				{From: "draft", To: "deprecated", At: time.Now().UTC(), Actor: "test", Trigger: "test"},
			},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`UPDATE artifacts SET updated_at = now() - interval '100 days' WHERE id = $1`, oldDep.ID); err != nil {
		t.Fatal(err)
	}

	lc := repository.NewLifecycle(store, repository.LifecyclePolicy{
		DeprecatedRetention: 90 * 24 * time.Hour,
	}, nil).WithArchiver(archiver)

	if _, err := lc.Sweep(ctx); err != nil {
		t.Fatalf("sweep: %v", err)
	}

	if _, err := store.Get(ctx, oldDep.ID); err == nil {
		t.Fatal("artifact still in PG after purge")
	}

	keys, err := archiver.ListKeys(ctx, oldDep.ID+"/")
	if err != nil {
		t.Fatal(err)
	}
	if len(keys) == 0 {
		t.Fatal("no archive objects written before delete")
	}

	data, err := archiver.Retrieve(ctx, keys[0])
	if err != nil {
		t.Fatal(err)
	}
	var export repository.ArchiveExport
	if err := json.Unmarshal(data, &export); err != nil {
		t.Fatalf("unmarshal archive: %v", err)
	}
	if export.Artifact.ID != oldDep.ID {
		t.Errorf("archived artifact id = %s, want %s", export.Artifact.ID, oldDep.ID)
	}
	if export.Artifact.Name != "archive-me" {
		t.Errorf("archived name = %q", export.Artifact.Name)
	}
	if export.ArchivedAt.IsZero() {
		t.Error("archived_at missing")
	}
	if len(export.Versions) == 0 {
		t.Error("expected version history in archive export")
	}
}
