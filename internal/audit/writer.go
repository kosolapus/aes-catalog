package audit

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
)

// Writer appends rows to audit_log.
type Writer struct {
	db *sql.DB
}

// NewWriter wraps an open database handle.
func NewWriter(db *sql.DB) *Writer {
	return &Writer{db: db}
}

// Write appends one audit row. artifactID may be empty for non-artifact actions.
func (w *Writer) Write(ctx context.Context, actor, action, artifactID string, details map[string]any) error {
	if w == nil || w.db == nil {
		return nil
	}
	if details == nil {
		details = map[string]any{}
	}
	detailsJSON, err := json.Marshal(details)
	if err != nil {
		return fmt.Errorf("marshal audit details: %w", err)
	}
	var artifactArg any
	if artifactID != "" {
		artifactArg = artifactID
	}
	_, err = w.db.ExecContext(ctx, `
		INSERT INTO audit_log (actor, action, artifact_id, details)
		VALUES ($1, $2, $3, $4::jsonb)`,
		actor, action, artifactArg, detailsJSON)
	if err != nil {
		return fmt.Errorf("insert audit log: %w", err)
	}
	return nil
}
