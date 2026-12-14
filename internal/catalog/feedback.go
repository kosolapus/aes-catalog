package catalog

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/lib/pq"
)

// Rating is one actor's score for an artifact. Scores are 1..5; an actor
// rating the same artifact again replaces their previous score.
type Rating struct {
	ArtifactID string `json:"artifact_id"`
	Actor      string `json:"actor"`
	Score      int    `json:"score"`
	Note       string `json:"note,omitempty"`
	// Revision is what the actor rated: a content hash, or a release
	// version for a package. Re-rating moves the score to the new revision.
	Revision  string    `json:"revision,omitempty"`
	UpdatedAt time.Time `json:"updated_at"`
}

// RatingSummary aggregates ratings for an artifact. Mine is the calling
// actor's own rating when one was requested and exists.
type RatingSummary struct {
	Average float64 `json:"average"`
	Count   int     `json:"count"`
	Mine    *Rating `json:"mine,omitempty"`
}

// Feedback is what a reader sees on an atom: aggregate rating plus comments.
type Feedback struct {
	ArtifactID string        `json:"artifact_id"`
	Rating     RatingSummary `json:"rating"`
	Comments   []Comment     `json:"comments"`
	Ratings    []Rating      `json:"ratings"`
}

// ErrInvalidScore is returned for scores outside 1..5.
var ErrInvalidScore = errors.New("score must be between 1 and 5")

// FeedbackStore persists ratings and comments.
type FeedbackStore struct {
	db      *sql.DB
	reviews *ReviewStore
}

// NewFeedbackStore wraps an open database handle.
func NewFeedbackStore(db *sql.DB) *FeedbackStore {
	return &FeedbackStore{db: db, reviews: NewReviewStore(db)}
}

// Rate upserts the actor's score for an artifact and returns the stored row.
func (s *FeedbackStore) Rate(ctx context.Context, r Rating) (Rating, error) {
	if r.ArtifactID == "" {
		return Rating{}, errors.New("artifact_id is required")
	}
	if r.Actor == "" {
		return Rating{}, errors.New("actor is required")
	}
	if r.Score < 1 || r.Score > 5 {
		return Rating{}, ErrInvalidScore
	}
	row := s.db.QueryRowContext(ctx, `
		INSERT INTO artifact_ratings (artifact_id, actor, score, note, revision)
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (artifact_id, actor)
		DO UPDATE SET score = EXCLUDED.score, note = EXCLUDED.note, revision = EXCLUDED.revision, updated_at = now()
		RETURNING artifact_id, actor, score, note, revision, updated_at`,
		r.ArtifactID, r.Actor, r.Score, r.Note, r.Revision)
	var out Rating
	if err := row.Scan(&out.ArtifactID, &out.Actor, &out.Score, &out.Note, &out.Revision, &out.UpdatedAt); err != nil {
		return Rating{}, fmt.Errorf("rate artifact: %w", err)
	}
	return out, nil
}

// Summary aggregates ratings; actor may be empty.
func (s *FeedbackStore) Summary(ctx context.Context, artifactID, actor string) (RatingSummary, error) {
	if artifactID == "" {
		return RatingSummary{}, errors.New("artifact_id is required")
	}
	var out RatingSummary
	row := s.db.QueryRowContext(ctx, `
		SELECT COALESCE(AVG(score), 0), COUNT(*) FROM artifact_ratings WHERE artifact_id = $1`, artifactID)
	if err := row.Scan(&out.Average, &out.Count); err != nil {
		return RatingSummary{}, fmt.Errorf("rating summary: %w", err)
	}
	if actor == "" {
		return out, nil
	}
	var mine Rating
	err := s.db.QueryRowContext(ctx, `
		SELECT artifact_id, actor, score, note, revision, updated_at
		FROM artifact_ratings WHERE artifact_id = $1 AND actor = $2`, artifactID, actor).
		Scan(&mine.ArtifactID, &mine.Actor, &mine.Score, &mine.Note, &mine.Revision, &mine.UpdatedAt)
	switch {
	case errors.Is(err, sql.ErrNoRows):
	case err != nil:
		return RatingSummary{}, fmt.Errorf("own rating: %w", err)
	default:
		out.Mine = &mine
	}
	return out, nil
}

// Summaries returns aggregates for many artifacts at once (list views).
func (s *FeedbackStore) Summaries(ctx context.Context, artifactIDs []string) (map[string]RatingSummary, error) {
	out := map[string]RatingSummary{}
	if len(artifactIDs) == 0 {
		return out, nil
	}
	rows, err := s.db.QueryContext(ctx, `
		SELECT artifact_id::text, AVG(score), COUNT(*)
		FROM artifact_ratings WHERE artifact_id::text = ANY($1)
		GROUP BY artifact_id`, pq.Array(artifactIDs))
	if err != nil {
		return nil, fmt.Errorf("rating summaries: %w", err)
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var id string
		var sum RatingSummary
		if err := rows.Scan(&id, &sum.Average, &sum.Count); err != nil {
			return nil, fmt.Errorf("scan rating summary: %w", err)
		}
		out[id] = sum
	}
	return out, rows.Err()
}

// Comment appends a comment to an artifact.
func (s *FeedbackStore) Comment(ctx context.Context, c Comment) (Comment, error) {
	return s.reviews.AddComment(ctx, c)
}

// Get returns the aggregate rating, the actor's own rating and all comments.
func (s *FeedbackStore) Get(ctx context.Context, artifactID, actor string) (Feedback, error) {
	summary, err := s.Summary(ctx, artifactID, actor)
	if err != nil {
		return Feedback{}, err
	}
	comments, err := s.reviews.ListComments(ctx, artifactID, "")
	if err != nil {
		return Feedback{}, err
	}
	if comments == nil {
		comments = []Comment{}
	}
	ratings, err := s.ratings(ctx, artifactID)
	if err != nil {
		return Feedback{}, err
	}
	return Feedback{ArtifactID: artifactID, Rating: summary, Comments: comments, Ratings: ratings}, nil
}

func (s *FeedbackStore) ratings(ctx context.Context, artifactID string) ([]Rating, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT artifact_id, actor, score, note, revision, updated_at
		FROM artifact_ratings WHERE artifact_id = $1 ORDER BY updated_at DESC`, artifactID)
	if err != nil {
		return nil, fmt.Errorf("list ratings: %w", err)
	}
	defer func() { _ = rows.Close() }()
	out := []Rating{}
	for rows.Next() {
		var r Rating
		if err := rows.Scan(&r.ArtifactID, &r.Actor, &r.Score, &r.Note, &r.Revision, &r.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scan rating: %w", err)
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// FeedFilter selects recent comments and rating changes across the catalog.
type FeedFilter struct {
	Since time.Time // exclusive; zero means no lower bound
	Tag   string    // ontology ref; empty means every artifact
	Limit int
}

// FeedEvent is one comment or rating a babysitter can act on.
type FeedEvent struct {
	ID            string    `json:"id"`
	Kind          string    `json:"kind"` // comment | rating
	At            time.Time `json:"at"`
	Actor         string    `json:"actor"`
	ArtifactID    string    `json:"artifact_id"`
	Name          string    `json:"name"`
	Version       string    `json:"version"`
	PinnedVersion string    `json:"pinned_version,omitempty"`
	Revision      string    `json:"revision,omitempty"`
	ArtifactKind  string    `json:"artifact_kind"`
	Tags          []string  `json:"tags"`
	Body          string    `json:"body,omitempty"`
	Score         int       `json:"score,omitempty"`
	Note          string    `json:"note,omitempty"`
}

// Feed returns comments and rating updates newest first. A comment is pinned
// to the artifact version it was written against; a rating is the actor's
// current score.
func (s *FeedbackStore) Feed(ctx context.Context, f FeedFilter) ([]FeedEvent, error) {
	limit := f.Limit
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	var since any
	if !f.Since.IsZero() {
		since = f.Since.UTC()
	}
	rows, err := s.db.QueryContext(ctx, `
		SELECT kind, at, actor, artifact_id, name, art_version, pinned_version, revision,
		       art_type, ontology_refs, body, score, note, event_id
		FROM (
			SELECT 'comment'::text AS kind, c.created_at AS at, c.actor,
			       c.artifact_id::text AS artifact_id, a.name, a.version AS art_version,
			       c.version AS pinned_version, c.revision, a.type AS art_type, a.ontology_refs,
			       c.body, 0 AS score, ''::text AS note, c.id::text AS event_id
			FROM review_comments c
			JOIN artifacts a ON a.id = c.artifact_id
			UNION ALL
			SELECT 'rating', r.updated_at, r.actor, r.artifact_id::text, a.name, a.version,
			       '', r.revision, a.type, a.ontology_refs, '', r.score, r.note,
			       r.artifact_id::text || ':' || r.actor
			FROM artifact_ratings r
			JOIN artifacts a ON a.id = r.artifact_id
		) events
		WHERE ($1::timestamptz IS NULL OR at > $1)
		  AND ($2 = '' OR $2 = ANY(ontology_refs))
		ORDER BY at DESC, event_id DESC
		LIMIT $3`, since, f.Tag, limit)
	if err != nil {
		return nil, fmt.Errorf("feedback feed: %w", err)
	}
	defer func() { _ = rows.Close() }()
	out := []FeedEvent{}
	for rows.Next() {
		var ev FeedEvent
		var tags pq.StringArray
		if err := rows.Scan(&ev.Kind, &ev.At, &ev.Actor, &ev.ArtifactID, &ev.Name, &ev.Version,
			&ev.PinnedVersion, &ev.Revision, &ev.ArtifactKind, &tags, &ev.Body, &ev.Score, &ev.Note, &ev.ID); err != nil {
			return nil, fmt.Errorf("scan feedback feed: %w", err)
		}
		ev.Tags = []string(tags)
		if ev.Tags == nil {
			ev.Tags = []string{}
		}
		out = append(out, ev)
	}
	return out, rows.Err()
}
