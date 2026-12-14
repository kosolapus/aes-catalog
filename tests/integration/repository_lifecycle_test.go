package integration

import (
	"context"
	"database/sql"
	"errors"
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

// TestIntegrationDraftTTL covers E02-AC-7: expired DRAFTs are deprecated.
func TestIntegrationDraftTTL(t *testing.T) {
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
	t.Cleanup(func() { db.Close() })

	store := repository.NewStore(db)
	ctx := context.Background()

	stale, err := store.Upsert(ctx, repository.Artifact{
		Name: "stale-draft", Type: repository.TypeSkill, Status: repository.StatusDraft,
		Content: map[string]any{"v": 1.0},
	})
	if err != nil {
		t.Fatal(err)
	}
	fresh, err := store.Upsert(ctx, repository.Artifact{
		Name: "fresh-draft", Type: repository.TypeSkill, Status: repository.StatusDraft,
		Content: map[string]any{"v": 2.0},
	})
	if err != nil {
		t.Fatal(err)
	}

	// Age the stale draft beyond the TTL.
	if _, err := db.Exec(`UPDATE artifacts SET updated_at = now() - interval '8 days' WHERE id = $1`, stale.ID); err != nil {
		t.Fatal(err)
	}

	lc := repository.NewLifecycle(store, repository.LifecyclePolicy{
		DraftTTL: 7 * 24 * time.Hour,
	}, nil)

	n, err := lc.Sweep(ctx)
	if err != nil {
		t.Fatalf("sweep: %v", err)
	}
	if n != 1 {
		t.Errorf("swept = %d, want 1", n)
	}

	gotStale, _ := store.Get(ctx, stale.ID)
	if gotStale.Status != repository.StatusDeprecated {
		t.Errorf("stale status = %s, want deprecated", gotStale.Status)
	}
	gotFresh, _ := store.Get(ctx, fresh.ID)
	if gotFresh.Status != repository.StatusDraft {
		t.Errorf("fresh status = %s, want draft", gotFresh.Status)
	}
}

// TestIntegrationSweepDeprecates: the sweep deprecates never-published
// drafts past TTL, leaves drafts pending over a published revision alone,
// and hard-deletes old DEPRECATED rows unless a release still references
// them.
func TestIntegrationSweepDeprecates(t *testing.T) {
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
	t.Cleanup(func() { db.Close() })

	store := repository.NewStore(db)
	ctx := context.Background()
	age := func(id, interval string) {
		t.Helper()
		if _, err := db.Exec(`UPDATE artifacts SET updated_at = now() - $2::interval WHERE id = $1`, id, interval); err != nil {
			t.Fatal(err)
		}
	}

	stale, err := store.Upsert(ctx, repository.Artifact{
		Name: "stale-draft", Type: repository.TypeSkill, Status: repository.StatusDraft,
		Content: map[string]any{"v": 1.0},
	})
	if err != nil {
		t.Fatal(err)
	}
	age(stale.ID, "8 days")

	// Published, then edited: a pending draft over a published revision.
	pending, err := store.Upsert(ctx, repository.Artifact{
		Name: "pending", Type: repository.TypeSkill, Status: repository.StatusPublished,
		Content: map[string]any{"v": 1.0},
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.Upsert(ctx, repository.Artifact{
		Name: "pending", Type: repository.TypeSkill, Status: repository.StatusDraft,
		Content: map[string]any{"v": 2.0},
	}); err != nil {
		t.Fatal(err)
	}
	age(pending.ID, "30 days")

	oldDep, err := store.Upsert(ctx, repository.Artifact{
		Name: "ancient", Type: repository.TypeSkill, Status: repository.StatusDeprecated,
		Content: map[string]any{"old": true},
	})
	if err != nil {
		t.Fatal(err)
	}
	age(oldDep.ID, "100 days")

	kept, err := store.Upsert(ctx, repository.Artifact{
		Name: "frozen", Type: repository.TypeSkill, Status: repository.StatusDeprecated,
		Content: map[string]any{"frozen": true},
	})
	if err != nil {
		t.Fatal(err)
	}
	pkg, err := store.Upsert(ctx, repository.Artifact{
		Name: "holder", Type: repository.TypePackage, Status: repository.StatusPublished,
		Content: map[string]any{"pins": []any{}, "catalog_kind": "package"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO package_releases (package_id, version, digest, atoms)
		VALUES ($1, '1.0.0', 'd', jsonb_build_array(jsonb_build_object('artifact_id', $2::text)))`,
		pkg.ID, kept.ID); err != nil {
		t.Fatal(err)
	}
	age(kept.ID, "100 days")

	lc := repository.NewLifecycle(store, repository.LifecyclePolicy{
		DraftTTL:            7 * 24 * time.Hour,
		DeprecatedRetention: 90 * 24 * time.Hour,
	}, nil)

	n, err := lc.Sweep(ctx)
	if err != nil {
		t.Fatalf("sweep: %v", err)
	}
	if n != 1 {
		t.Errorf("swept = %d, want 1 (stale never-published draft)", n)
	}
	if a, _ := store.Get(ctx, stale.ID); a.Status != repository.StatusDeprecated {
		t.Errorf("stale status = %s, want deprecated", a.Status)
	}
	if a, _ := store.Get(ctx, pending.ID); a.Status != repository.StatusDraft || a.PublishedHash == "" {
		t.Errorf("pending = %s published=%q, want draft over a published revision", a.Status, a.PublishedHash)
	}
	if _, err := store.Get(ctx, oldDep.ID); err == nil {
		t.Error("expired deprecated artifact still present, want hard-deleted")
	}
	if _, err := store.Get(ctx, kept.ID); err != nil {
		t.Errorf("deprecated artifact referenced by a release was deleted: %v", err)
	}
}

// TestIntegrationLifecycleRun covers E02-F07: the background loop sweeps
// on its ticker with the default policy until cancelled.
func TestIntegrationLifecycleRun(t *testing.T) {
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
	t.Cleanup(func() { db.Close() })

	store := repository.NewStore(db)
	ctx := context.Background()

	stale, err := store.Upsert(ctx, repository.Artifact{
		Name: "stale-draft", Type: repository.TypeSkill, Status: repository.StatusDraft,
		Content: map[string]any{"v": 1.0},
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`UPDATE artifacts SET updated_at = now() - interval '8 days' WHERE id = $1`, stale.ID); err != nil {
		t.Fatal(err)
	}

	lc := repository.NewLifecycle(store, repository.DefaultLifecyclePolicy(), nil)
	runCtx, cancel := context.WithCancel(ctx)
	done := make(chan struct{})
	go func() {
		lc.Run(runCtx, 20*time.Millisecond)
		close(done)
	}()

	deadline := time.After(5 * time.Second)
	for {
		a, err := store.Get(ctx, stale.ID)
		if err != nil {
			t.Fatal(err)
		}
		if a.Status == repository.StatusDeprecated {
			break
		}
		select {
		case <-deadline:
			t.Fatal("background sweep never deprecated the stale draft")
		case <-time.After(50 * time.Millisecond):
		}
	}
	cancel()
	<-done
}

// TestIntegrationReflexStorage covers E02-AC-8: MinIO store/retrieve by hash.
func TestIntegrationReflexStorage(t *testing.T) {
	endpoint, accessKey, secretKey := testutil.StartMinio(t)
	ctx := context.Background()

	store, err := repository.NewReflexStore(ctx, endpoint, accessKey, secretKey, false)
	if err != nil {
		t.Fatalf("reflex store: %v", err)
	}

	code := []byte("compiled reflex bytecode")
	hash := repository.ContentHash(map[string]any{"code": "demo"})

	key, err := store.Store(ctx, hash, code)
	if err != nil {
		t.Fatalf("store: %v", err)
	}
	if key == "" {
		t.Error("empty object key")
	}

	got, err := store.Retrieve(ctx, hash)
	if err != nil {
		t.Fatalf("retrieve: %v", err)
	}
	if string(got) != string(code) {
		t.Errorf("retrieved %q, want %q", got, code)
	}

	_, err = store.Retrieve(ctx, "nonexistent-hash")
	if err == nil || errors.Is(err, nil) {
		t.Error("retrieve of missing object succeeded")
	}
}
