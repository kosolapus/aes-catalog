package validation

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	eventsv1 "github.com/aes-platform/aes/gen/events/v1"
)

// ErrReviewNotFound is returned for missing review ids.
var ErrReviewNotFound = errors.New("review not found")

// Verdict is a reviewer decision.
type Verdict string

const (
	VerdictApprove Verdict = "approve"
	VerdictReject  Verdict = "reject"
	VerdictEdit    Verdict = "edit"
)

// ReviewItem is one queue entry.
type ReviewItem struct {
	ID           string
	ArtifactID   string
	ArtifactName string
	RiskLevel    string
	Status       string
	Card         map[string]any
	CreatedAt    time.Time
}

// ReviewQueue persists pending reviews in PostgreSQL (E06-F04-T01).
type ReviewQueue struct {
	db *sql.DB
}

// NewReviewQueue wraps an open handle.
func NewReviewQueue(db *sql.DB) *ReviewQueue {
	return &ReviewQueue{db: db}
}

// BuildReviewCard assembles visualization data for reviewers
// (E06-F04-T02): call graph, parameter schema and risk breakdown.
func BuildReviewCard(c *eventsv1.ArtifactCandidate) map[string]any {
	content := c.GetContent().AsMap()
	steps, _ := content["steps"].([]any)

	var nodes []any
	var edges []any
	for i, rs := range steps {
		m, _ := rs.(map[string]any)
		tool, _ := m["tool"].(string)
		nodes = append(nodes, map[string]any{"id": i, "tool": tool})
		if i > 0 {
			edges = append(edges, map[string]any{"from": i - 1, "to": i})
		}
	}

	card := map[string]any{
		"artifact_type": c.GetType().String(),
		"call_graph":    map[string]any{"nodes": nodes, "edges": edges},
		"risk_breakdown": map[string]any{
			"level":      c.GetRiskLevel().String(),
			"step_count": len(steps),
		},
	}
	if s := c.GetParametersSchema(); s != nil {
		card["param_diff"] = s.AsMap()
	}
	if p := c.GetProvenance(); p != nil {
		card["provenance"] = map[string]any{
			"source_sessions": p.GetSourceSessions(),
			"created_by":      p.GetCreatedBy(),
		}
	}
	return card
}

// Enqueue adds a candidate to the review queue.
func (q *ReviewQueue) Enqueue(ctx context.Context, c *eventsv1.ArtifactCandidate) (string, error) {
	card, err := json.Marshal(BuildReviewCard(c))
	if err != nil {
		return "", fmt.Errorf("marshal card: %w", err)
	}
	var id string
	err = q.db.QueryRowContext(ctx, `
		INSERT INTO review_queue (artifact_id, artifact_name, risk_level, card)
		VALUES ($1, $2, $3, $4) RETURNING id`,
		c.GetArtifactId(), c.GetName(), c.GetRiskLevel().String(), card).Scan(&id)
	if err != nil {
		return "", fmt.Errorf("enqueue review: %w", err)
	}
	return id, nil
}

// ListPending returns pending reviews in FIFO order.
func (q *ReviewQueue) ListPending(ctx context.Context, limit int) ([]ReviewItem, error) {
	if limit <= 0 {
		limit = 50
	}
	rows, err := q.db.QueryContext(ctx, `
		SELECT id, artifact_id, artifact_name, risk_level, status, card, created_at
		FROM review_queue WHERE status = 'pending'
		ORDER BY created_at LIMIT $1`, limit)
	if err != nil {
		return nil, fmt.Errorf("list pending: %w", err)
	}
	defer func() { _ = rows.Close() }()

	var out []ReviewItem
	for rows.Next() {
		item, err := scanReview(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, item)
	}
	return out, rows.Err()
}

// Get fetches one review by id.
func (q *ReviewQueue) Get(ctx context.Context, id string) (ReviewItem, error) {
	row := q.db.QueryRowContext(ctx, `
		SELECT id, artifact_id, artifact_name, risk_level, status, card, created_at
		FROM review_queue WHERE id = $1`, id)
	item, err := scanReview(row)
	if errors.Is(err, sql.ErrNoRows) {
		return ReviewItem{}, ErrReviewNotFound
	}
	return item, err
}

// Decide records a verdict; only pending reviews can be decided.
func (q *ReviewQueue) Decide(ctx context.Context, id string, v Verdict, reviewerID, comment string) (ReviewItem, error) {
	res, err := q.db.ExecContext(ctx, `
		UPDATE review_queue
		SET status = 'done', verdict = $2, reviewer_id = $3, comment = $4, decided_at = now()
		WHERE id = $1 AND status = 'pending'`,
		id, string(v), reviewerID, comment)
	if err != nil {
		return ReviewItem{}, fmt.Errorf("decide review: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ReviewItem{}, ErrReviewNotFound
	}
	return q.Get(ctx, id)
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanReview(row rowScanner) (ReviewItem, error) {
	var item ReviewItem
	var cardJSON []byte
	err := row.Scan(&item.ID, &item.ArtifactID, &item.ArtifactName, &item.RiskLevel,
		&item.Status, &cardJSON, &item.CreatedAt)
	if err != nil {
		return ReviewItem{}, err
	}
	_ = json.Unmarshal(cardJSON, &item.Card)
	return item, nil
}
