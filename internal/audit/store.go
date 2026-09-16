package audit

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strconv"
	"time"
)

// Event is one audit log row.
type Event struct {
	ID         string
	Actor      string
	Action     string
	ArtifactID string
	Details    map[string]any
	CreatedAt  time.Time
}

// Store reads audit log entries.
type Store struct {
	db *sql.DB
}

// NewStore wraps a database handle.
func NewStore(db *sql.DB) *Store {
	return &Store{db: db}
}

// List returns paginated audit events.
func (s *Store) List(ctx context.Context, artifactID, actor, action string, pageSize int, pageToken string) ([]Event, string, error) {
	if pageSize <= 0 {
		pageSize = 50
	}
	offset := 0
	if pageToken != "" {
		n, err := strconv.Atoi(pageToken)
		if err != nil {
			return nil, "", fmt.Errorf("invalid page_token")
		}
		offset = n
	}

	query := `
		SELECT id, actor, action, COALESCE(artifact_id::text, ''), details, created_at
		FROM audit_log WHERE 1=1`
	args := []any{}
	if artifactID != "" {
		args = append(args, artifactID)
		query += fmt.Sprintf(" AND artifact_id = $%d", len(args))
	}
	if actor != "" {
		args = append(args, actor)
		query += fmt.Sprintf(" AND actor = $%d", len(args))
	}
	if action != "" {
		args = append(args, action)
		query += fmt.Sprintf(" AND action = $%d", len(args))
	}
	args = append(args, pageSize+1, offset)
	query += fmt.Sprintf(" ORDER BY created_at DESC LIMIT $%d OFFSET $%d", len(args)-1, len(args)) // #nosec G202 -- placeholder indices only

	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, "", err
	}
	defer func() { _ = rows.Close() }()

	var out []Event
	for rows.Next() {
		var ev Event
		var detailsJSON []byte
		if err := rows.Scan(&ev.ID, &ev.Actor, &ev.Action, &ev.ArtifactID, &detailsJSON, &ev.CreatedAt); err != nil {
			return nil, "", err
		}
		_ = json.Unmarshal(detailsJSON, &ev.Details)
		out = append(out, ev)
	}
	if err := rows.Err(); err != nil {
		return nil, "", err
	}

	next := ""
	if len(out) > pageSize {
		out = out[:pageSize]
		next = strconv.Itoa(offset + pageSize)
	}
	return out, next, nil
}
