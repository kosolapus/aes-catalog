package kafka

import (
	"context"
	"database/sql"
	"fmt"
	"sync/atomic"
	"time"
)

// PGDeduper persists processed event ids in the shared event_dedup table
// (TRS §11): dedup survives restarts and catches re-published events with
// the same event_id, unlike offset-based tracking.
type PGDeduper struct {
	db  *sql.DB
	ttl time.Duration

	cleanups atomic.Int64
}

// cleanupEvery bounds how often the opportunistic TTL sweep runs.
const cleanupEvery = 1000

// NewPGDeduper wraps an open handle; ids older than ttl are swept lazily.
func NewPGDeduper(db *sql.DB, ttl time.Duration) *PGDeduper {
	if ttl <= 0 {
		ttl = 7 * 24 * time.Hour
	}
	return &PGDeduper{db: db, ttl: ttl}
}

// Seen implements Deduper: the first insert wins, replays return true.
func (d *PGDeduper) Seen(ctx context.Context, eventID string) (bool, error) {
	res, err := d.db.ExecContext(ctx,
		`INSERT INTO event_dedup (event_id) VALUES ($1) ON CONFLICT DO NOTHING`, eventID)
	if err != nil {
		return false, fmt.Errorf("dedup insert: %w", err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return false, fmt.Errorf("dedup rows: %w", err)
	}

	if d.cleanups.Add(1)%cleanupEvery == 0 {
		_, _ = d.db.ExecContext(ctx,
			`DELETE FROM event_dedup WHERE processed_at < now() - $1::interval`,
			d.ttl.String())
	}
	return n == 0, nil
}
