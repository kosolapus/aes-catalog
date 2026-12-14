package catalog

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

// Comment is one operator note on an artifact version under review.
type Comment struct {
	ID         string `json:"id"`
	ArtifactID string `json:"artifact_id"`
	Version    string `json:"version"`
	// Revision is the content hash (or, for a package, the release version)
	// the comment is about.
	Revision  string    `json:"revision,omitempty"`
	Actor     string    `json:"actor"`
	Body      string    `json:"body"`
	CreatedAt time.Time `json:"created_at"`
}

// ReviewStore persists review comments in Postgres.
type ReviewStore struct {
	db *sql.DB
}

// NewReviewStore wraps an open database handle.
func NewReviewStore(db *sql.DB) *ReviewStore {
	return &ReviewStore{db: db}
}

// AddComment appends a comment to an artifact and returns the stored row.
func (s *ReviewStore) AddComment(ctx context.Context, c Comment) (Comment, error) {
	if c.ArtifactID == "" {
		return Comment{}, errors.New("artifact_id is required")
	}
	if c.Actor == "" {
		return Comment{}, errors.New("actor is required")
	}
	if c.Body == "" {
		return Comment{}, errors.New("body is required")
	}
	row := s.db.QueryRowContext(ctx, `
		INSERT INTO review_comments (artifact_id, version, revision, actor, body)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, artifact_id, version, revision, actor, body, created_at`,
		c.ArtifactID, c.Version, c.Revision, c.Actor, c.Body)
	var out Comment
	if err := row.Scan(&out.ID, &out.ArtifactID, &out.Version, &out.Revision, &out.Actor, &out.Body, &out.CreatedAt); err != nil {
		return Comment{}, fmt.Errorf("add review comment: %w", err)
	}
	return out, nil
}

// ListComments returns the comments of an artifact, oldest first. A non-empty
// version narrows the result to that version.
func (s *ReviewStore) ListComments(ctx context.Context, artifactID, version string) ([]Comment, error) {
	if artifactID == "" {
		return nil, errors.New("artifact_id is required")
	}
	query := `
		SELECT id, artifact_id, version, revision, actor, body, created_at
		FROM review_comments WHERE artifact_id = $1`
	args := []any{artifactID}
	if version != "" {
		args = append(args, version)
		query += " AND version = $2"
	}
	query += " ORDER BY created_at, id"

	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list review comments: %w", err)
	}
	defer func() { _ = rows.Close() }()

	var out []Comment
	for rows.Next() {
		var c Comment
		if err := rows.Scan(&c.ID, &c.ArtifactID, &c.Version, &c.Revision, &c.Actor, &c.Body, &c.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan review comment: %w", err)
		}
		out = append(out, c)
	}
	return out, rows.Err()
}
