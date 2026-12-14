package integration

import (
	"database/sql"
	"errors"
	"testing"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	"github.com/golang-migrate/migrate/v4/source/iofs"
	_ "github.com/lib/pq"

	"github.com/aes-platform/aes/migrations"
	"github.com/aes-platform/aes/pkg/testutil"
)

func newMigrator(t *testing.T, dsn string) *migrate.Migrate {
	t.Helper()
	src, err := iofs.New(migrations.FS, ".")
	if err != nil {
		t.Fatalf("iofs: %v", err)
	}
	m, err := migrate.NewWithSourceInstance("iofs", src, dsn)
	if err != nil {
		t.Fatalf("migrate: %v", err)
	}
	t.Cleanup(func() { m.Close() })
	return m
}

// TestIntegrationMigrationUpDownIdempotent covers E00-F04-T02:
// up applies cleanly, up again is a no-op, down rolls back.
func TestIntegrationMigrationUpDownIdempotent(t *testing.T) {
	dsn := testutil.StartPostgres(t)
	m := newMigrator(t, dsn)

	if err := m.Up(); err != nil {
		t.Fatalf("up: %v", err)
	}

	// Idempotent: second up reports no change.
	if err := m.Up(); !errors.Is(err, migrate.ErrNoChange) {
		t.Errorf("second up = %v, want ErrNoChange", err)
	}

	// Verify schema exists.
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	var count int
	if err := db.QueryRow("SELECT count(*) FROM artifacts").Scan(&count); err != nil {
		t.Errorf("artifacts not created: %v", err)
	}
	if err := db.QueryRow("SELECT count(*) FROM entity_types").Scan(&count); err != nil {
		t.Errorf("entity_types not created: %v", err)
	}
	if err := db.QueryRow("SELECT count(*) FROM review_comments").Scan(&count); err != nil {
		t.Errorf("review_comments not created: %v", err)
	}

	var hasVector bool
	if err := db.QueryRow("SELECT EXISTS(SELECT 1 FROM pg_extension WHERE extname='vector')").Scan(&hasVector); err != nil || !hasVector {
		t.Errorf("pgvector extension missing (err=%v)", err)
	}

	// Down rolls everything back.
	if err := m.Down(); err != nil {
		t.Fatalf("down: %v", err)
	}
	if err := db.QueryRow("SELECT count(*) FROM artifacts").Scan(&count); err == nil {
		t.Error("artifacts still exists after down migration")
	}
	if err := db.QueryRow("SELECT count(*) FROM entity_types").Scan(&count); err == nil {
		t.Error("entity_types still exists after down migration")
	}
}
