package kafka

import (
	"context"
	"sync"
	"time"
)

// Deduper tracks processed event ids so consumers stay idempotent under
// at-least-once delivery (TRS §11). Implementations: in-memory (below) and
// PostgreSQL-backed (internal/repository).
type Deduper interface {
	// Seen records the id and reports whether it was already processed.
	Seen(ctx context.Context, eventID string) (bool, error)
}

// MemoryDeduper is a TTL-bounded in-memory Deduper, suitable for tests and
// single-replica consumers.
type MemoryDeduper struct {
	ttl time.Duration

	mu   sync.Mutex
	seen map[string]time.Time
}

// NewMemoryDeduper creates a deduper that forgets ids after ttl.
func NewMemoryDeduper(ttl time.Duration) *MemoryDeduper {
	return &MemoryDeduper{ttl: ttl, seen: map[string]time.Time{}}
}

// Seen implements Deduper.
func (d *MemoryDeduper) Seen(_ context.Context, eventID string) (bool, error) {
	d.mu.Lock()
	defer d.mu.Unlock()

	now := time.Now()
	// Opportunistic cleanup keeps the map bounded without a background goroutine.
	for id, at := range d.seen {
		if now.Sub(at) > d.ttl {
			delete(d.seen, id)
		}
	}

	if at, ok := d.seen[eventID]; ok && now.Sub(at) <= d.ttl {
		return true, nil
	}
	d.seen[eventID] = now
	return false, nil
}
