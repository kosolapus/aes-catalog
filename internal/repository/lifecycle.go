package repository

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"time"

	"github.com/google/uuid"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"

	eventsv1 "github.com/aes-platform/aes/gen/events/v1"
	"github.com/aes-platform/aes/pkg/kafka"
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

// LifecyclePublisher is the event-bus surface used by the sweep.
type LifecyclePublisher interface {
	Publish(ctx context.Context, topic, key string, msg proto.Message) error
}

// Lifecycle applies TTL policies as a background job (E02-F07).
type Lifecycle struct {
	db        *sql.DB
	policy    LifecyclePolicy
	publisher LifecyclePublisher
	log       *slog.Logger
}

// NewLifecycle wires the job. publisher may be nil (no events emitted).
func NewLifecycle(db *sql.DB, policy LifecyclePolicy, log *slog.Logger) *Lifecycle {
	if log == nil {
		log = slog.Default()
	}
	return &Lifecycle{db: db, policy: policy, log: log}
}

// WithPublisher enables artifact.deprecated events (TRS §5.3: producer of
// the topic is aes-repository).
func (l *Lifecycle) WithPublisher(p LifecyclePublisher) *Lifecycle {
	l.publisher = p
	return l
}

// Sweep performs one pass: expired DRAFT and EXPERIMENTAL artifacts become
// DEPRECATED (with an artifact.deprecated event each), EXPERIMENTAL beyond
// the LRU cap are deprecated, and DEPRECATED beyond retention are deleted.
// It returns the number of artifacts deprecated.
func (l *Lifecycle) Sweep(ctx context.Context) (int64, error) {
	var total int64

	n, err := l.deprecate(ctx, `
		UPDATE artifacts SET status = 'deprecated', updated_at = now()
		WHERE status = 'draft' AND updated_at < now() - $1::interval
		RETURNING id`,
		"draft TTL expired", durationToInterval(l.policy.DraftTTL))
	if err != nil {
		return 0, fmt.Errorf("sweep drafts: %w", err)
	}
	total += n

	n, err = l.deprecate(ctx, `
		UPDATE artifacts SET status = 'deprecated', updated_at = now()
		WHERE status = 'experimental' AND updated_at < now() - $1::interval
		RETURNING id`,
		"experimental TTL expired", durationToInterval(l.policy.ExperimentalTTL))
	if err != nil {
		return 0, fmt.Errorf("sweep experimental: %w", err)
	}
	total += n

	if l.policy.ExperimentalLimit > 0 {
		n, err = l.deprecate(ctx, `
			UPDATE artifacts SET status = 'deprecated', updated_at = now()
			WHERE id IN (
				SELECT id FROM artifacts WHERE status = 'experimental'
				ORDER BY updated_at DESC OFFSET $1
			)
			RETURNING id`,
			"experimental LRU cap exceeded", l.policy.ExperimentalLimit)
		if err != nil {
			return 0, fmt.Errorf("sweep experimental LRU: %w", err)
		}
		total += n
	}

	if l.policy.DeprecatedRetention > 0 {
		res, err := l.db.ExecContext(ctx, `
			DELETE FROM artifacts
			WHERE status = 'deprecated' AND updated_at < now() - $1::interval`,
			durationToInterval(l.policy.DeprecatedRetention))
		if err != nil {
			return 0, fmt.Errorf("hard-delete deprecated: %w", err)
		}
		if deleted, _ := res.RowsAffected(); deleted > 0 {
			l.log.InfoContext(ctx, "lifecycle hard-deleted artifacts", "count", deleted)
		}
	}

	if total > 0 {
		l.log.InfoContext(ctx, "lifecycle sweep deprecated artifacts", "count", total)
	}
	return total, nil
}

// deprecate runs an UPDATE ... RETURNING id query and emits an
// artifact.deprecated event per affected row.
func (l *Lifecycle) deprecate(ctx context.Context, query, reason string, arg any) (int64, error) {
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

	if l.publisher != nil {
		for _, id := range ids {
			ev := &eventsv1.ArtifactDeprecated{
				EventId:      uuid.NewString(),
				ArtifactId:   id,
				Reason:       reason,
				DeprecatedAt: timestamppb.Now(),
			}
			if err := l.publisher.Publish(ctx, kafka.TopicArtifactDeprecated, id, ev); err != nil {
				l.log.ErrorContext(ctx, "publish artifact.deprecated failed",
					"artifact_id", id, "err", err)
			}
		}
	}
	return int64(len(ids)), nil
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
