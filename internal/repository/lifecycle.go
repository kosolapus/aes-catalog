package repository

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"time"
)

// LifecyclePolicy defines TTL and retention rules for the registry.
type LifecyclePolicy struct {
	// DraftTTL deprecates drafts that were never published and have not
	// changed for this long. Drafts pending over a published revision are
	// left alone: deprecating them would hide the published revision.
	DraftTTL time.Duration // default 7 days
	// DeprecatedRetention hard-deletes DEPRECATED artifacts after this
	// period, unless a package release still references them. 0 disables
	// hard deletion.
	DeprecatedRetention time.Duration
}

// DefaultLifecyclePolicy returns the registry defaults.
func DefaultLifecyclePolicy() LifecyclePolicy {
	return LifecyclePolicy{
		DraftTTL:            7 * 24 * time.Hour,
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

// Sweep performs one pass: never-published drafts past their TTL become
// DEPRECATED, and DEPRECATED artifacts beyond retention that no release
// references are archived then deleted. It returns the number deprecated.
func (l *Lifecycle) Sweep(ctx context.Context) (int64, error) {
	total, err := l.deprecateByQuery(ctx, `
		SELECT id FROM artifacts
		WHERE status = 'draft' AND published_hash = '' AND updated_at < now() - $1::interval`,
		"draft TTL expired", durationToInterval(l.policy.DraftTTL))
	if err != nil {
		return 0, fmt.Errorf("sweep drafts: %w", err)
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
		SELECT a.id FROM artifacts a
		WHERE a.status = 'deprecated' AND a.updated_at < now() - $1::interval
		  AND NOT EXISTS (SELECT 1 FROM package_releases r WHERE r.package_id = a.id)
		  AND NOT EXISTS (
		      SELECT 1 FROM package_releases r
		      WHERE r.atoms @> jsonb_build_array(jsonb_build_object('artifact_id', a.id::text)))`,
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
