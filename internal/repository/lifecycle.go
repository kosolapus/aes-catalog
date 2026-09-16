package repository

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"time"
)

// LifecyclePolicy defines TTL, LRU and retention rules from ADR-008 §5.
type LifecyclePolicy struct {
	DraftTTL        time.Duration // default 7 days
	ExperimentalTTL time.Duration // default 30 days
	// ExperimentalLimit caps live EXPERIMENTAL artifacts; least recently
	// used beyond the cap are deprecated. 0 disables the cap.
	ExperimentalLimit int
	// DeprecatedRetention hard-deletes DEPRECATED artifacts after this
	// period. 0 disables hard deletion.
	DeprecatedRetention time.Duration
}

// DefaultLifecyclePolicy returns ADR-008 defaults.
func DefaultLifecyclePolicy() LifecyclePolicy {
	return LifecyclePolicy{
		DraftTTL:            7 * 24 * time.Hour,
		ExperimentalTTL:     30 * 24 * time.Hour,
		ExperimentalLimit:   1000,
		DeprecatedRetention: 90 * 24 * time.Hour,
	}
}

// Lifecycle applies TTL policies as a background job (E02-F07).
type Lifecycle struct {
	store    *Store
	db       *sql.DB
	policy   LifecyclePolicy
	archiver *ArchiveStore
	log      *slog.Logger
}

// NewLifecycle wires the job. store must be non-nil; publisher and archiver
// may be nil (no events / no archive before purge).
func NewLifecycle(store *Store, policy LifecyclePolicy, log *slog.Logger) *Lifecycle {
	if log == nil {
		log = slog.Default()
	}
	return &Lifecycle{store: store, db: store.db, policy: policy, log: log}
}

// WithArchiver enables MinIO export before hard delete (ADR-008 §6).
func (l *Lifecycle) WithArchiver(a *ArchiveStore) *Lifecycle {
	l.archiver = a
	return l
}

// Sweep performs one pass: expired DRAFT and EXPERIMENTAL artifacts become
// DEPRECATED, EXPERIMENTAL beyond
// the LRU cap are deprecated, and DEPRECATED beyond retention are archived
// then deleted. It returns the number of artifacts deprecated.
func (l *Lifecycle) Sweep(ctx context.Context) (int64, error) {
	var total int64

	n, err := l.deprecateByQuery(ctx, `
		SELECT id FROM artifacts
		WHERE status = 'draft' AND updated_at < now() - $1::interval`,
		"draft TTL expired", durationToInterval(l.policy.DraftTTL))
	if err != nil {
		return 0, fmt.Errorf("sweep drafts: %w", err)
	}
	total += n

	n, err = l.deprecateByQuery(ctx, `
		SELECT id FROM artifacts
		WHERE status = 'experimental' AND updated_at < now() - $1::interval`,
		"experimental TTL expired", durationToInterval(l.policy.ExperimentalTTL))
	if err != nil {
		return 0, fmt.Errorf("sweep experimental: %w", err)
	}
	total += n

	if l.policy.ExperimentalLimit > 0 {
		n, err = l.deprecateByQuery(ctx, `
			SELECT id FROM artifacts WHERE id IN (
				SELECT id FROM artifacts WHERE status = 'experimental'
				ORDER BY updated_at DESC OFFSET $1
			)`,
			"experimental LRU cap exceeded", l.policy.ExperimentalLimit)
		if err != nil {
			return 0, fmt.Errorf("sweep experimental LRU: %w", err)
		}
		total += n
	}

	if l.policy.DeprecatedRetention > 0 {
		if err := l.purgeDeprecated(ctx); err != nil {
			return 0, fmt.Errorf("purge deprecated: %w", err)
		}
	}

	if total > 0 {
		l.log.InfoContext(ctx, "lifecycle sweep deprecated artifacts", "count", total)
	}
	return total, nil
}

func (l *Lifecycle) deprecateByQuery(ctx context.Context, query, reason string, arg any) (int64, error) {
	rows, err := l.db.QueryContext(ctx, query, arg)
	if err != nil {
		return 0, err
	}
	defer func() { _ = rows.Close() }()

	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return 0, err
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		return 0, err
	}

	meta := TransitionMeta{Actor: "lifecycle", Reason: reason, Trigger: "lifecycle"}
	for _, id := range ids {
		if err := l.store.UpdateStatus(ctx, id, StatusDeprecated, meta); err != nil {
			return 0, fmt.Errorf("deprecate %s: %w", id, err)
		}
	}
	return int64(len(ids)), nil
}

func (l *Lifecycle) purgeDeprecated(ctx context.Context) error {
	rows, err := l.db.QueryContext(ctx, `
		SELECT id FROM artifacts
		WHERE status = 'deprecated' AND updated_at < now() - $1::interval`,
		durationToInterval(l.policy.DeprecatedRetention))
	if err != nil {
		return err
	}
	defer func() { _ = rows.Close() }()

	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return err
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		return err
	}

	for _, id := range ids {
		if l.archiver != nil {
			if _, err := l.archiver.Export(ctx, l.store, id); err != nil {
				return fmt.Errorf("archive %s: %w", id, err)
			}
		}
		if err := l.store.DeleteHard(ctx, id); err != nil {
			return fmt.Errorf("hard-delete %s: %w", id, err)
		}
	}
	if len(ids) > 0 {
		l.log.InfoContext(ctx, "lifecycle hard-deleted artifacts", "count", len(ids))
	}
	return nil
}

// Run sweeps periodically until ctx is cancelled.
func (l *Lifecycle) Run(ctx context.Context, every time.Duration) {
	ticker := time.NewTicker(every)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if _, err := l.Sweep(ctx); err != nil {
				l.log.ErrorContext(ctx, "lifecycle sweep failed", "err", err)
			}
		}
	}
}

func durationToInterval(d time.Duration) string {
	return fmt.Sprintf("%d seconds", int64(d.Seconds()))
}
