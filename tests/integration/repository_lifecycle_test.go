package integration

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	"github.com/golang-migrate/migrate/v4/source/iofs"
	_ "github.com/lib/pq"
	"google.golang.org/protobuf/proto"

	eventsv1 "github.com/aes-platform/aes/gen/events/v1"
	"github.com/aes-platform/aes/internal/repository"
	"github.com/aes-platform/aes/migrations"
	"github.com/aes-platform/aes/pkg/kafka"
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

	lc := repository.NewLifecycle(db, repository.LifecyclePolicy{
		DraftTTL:        7 * 24 * time.Hour,
		ExperimentalTTL: 30 * 24 * time.Hour,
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

type capturingPublisher struct {
	mu     sync.Mutex
	events []*eventsv1.ArtifactDeprecated
}

func (p *capturingPublisher) Publish(_ context.Context, topic, _ string, msg proto.Message) error {
	if topic != kafka.TopicArtifactDeprecated {
		return nil
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	p.events = append(p.events, proto.Clone(msg).(*eventsv1.ArtifactDeprecated))
	return nil
}

// TestIntegrationSweepPublishesDeprecated covers C7 / TRS §5.3: the
// repository lifecycle sweep emits artifact.deprecated, enforces the
// EXPERIMENTAL LRU cap and hard-deletes old DEPRECATED rows (ADR-008).
func TestIntegrationSweepPublishesDeprecated(t *testing.T) {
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

	// Three EXPERIMENTAL artifacts against an LRU cap of 2: the least
	// recently used one must be deprecated.
	var expIDs []string
	for i, name := range []string{"exp-a", "exp-b", "exp-c"} {
		a, err := store.Upsert(ctx, repository.Artifact{
			Name: name, Type: repository.TypeSkill, Status: repository.StatusExperimental,
			Content: map[string]any{"n": float64(i)},
		})
		if err != nil {
			t.Fatal(err)
		}
		expIDs = append(expIDs, a.ID)
		// Deterministic recency: exp-a is the oldest.
		if _, err := db.Exec(`UPDATE artifacts SET updated_at = now() - $2::interval WHERE id = $1`,
			a.ID, fmt.Sprintf("%d hours", 10-i)); err != nil {
			t.Fatal(err)
		}
	}

	// An old DEPRECATED artifact beyond retention must be hard-deleted.
	oldDep, err := store.Upsert(ctx, repository.Artifact{
		Name: "ancient", Type: repository.TypeSkill, Status: repository.StatusDeprecated,
		Content: map[string]any{"old": true},
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`UPDATE artifacts SET updated_at = now() - interval '100 days' WHERE id = $1`, oldDep.ID); err != nil {
		t.Fatal(err)
	}

	pub := &capturingPublisher{}
	lc := repository.NewLifecycle(db, repository.LifecyclePolicy{
		DraftTTL:            7 * 24 * time.Hour,
		ExperimentalTTL:     30 * 24 * time.Hour,
		ExperimentalLimit:   2,
		DeprecatedRetention: 90 * 24 * time.Hour,
	}, nil).WithPublisher(pub)

	n, err := lc.Sweep(ctx)
	if err != nil {
		t.Fatalf("sweep: %v", err)
	}
	if n != 2 {
		t.Errorf("swept = %d, want 2 (stale draft + LRU-evicted experimental)", n)
	}

	deprecatedIDs := map[string]string{}
	for _, ev := range pub.events {
		deprecatedIDs[ev.GetArtifactId()] = ev.GetReason()
		if ev.GetEventId() == "" {
			t.Error("deprecated event without event_id")
		}
	}
	if _, ok := deprecatedIDs[stale.ID]; !ok {
		t.Errorf("no artifact.deprecated event for stale draft %s; got %v", stale.ID, deprecatedIDs)
	}
	if _, ok := deprecatedIDs[expIDs[0]]; !ok {
		t.Errorf("no artifact.deprecated event for LRU-evicted %s; got %v", expIDs[0], deprecatedIDs)
	}

	// Hard-deleted artifact is gone.
	if _, err := store.Get(ctx, oldDep.ID); err == nil {
		t.Error("expired deprecated artifact still present, want hard-deleted")
	}
	// Recent experimental artifacts survive.
	for _, id := range expIDs[1:] {
		a, err := store.Get(ctx, id)
		if err != nil {
			t.Fatalf("get %s: %v", id, err)
		}
		if a.Status != repository.StatusExperimental {
			t.Errorf("artifact %s status = %s, want experimental", id, a.Status)
		}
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

	lc := repository.NewLifecycle(db, repository.DefaultLifecyclePolicy(), nil)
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
