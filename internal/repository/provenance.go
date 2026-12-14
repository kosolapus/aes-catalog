package repository

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"
)

// ResolvedParent is a parent artifact with display fields.
type ResolvedParent struct {
	ID      string
	Name    string
	Type    Type
	Status  Status
	Version string
}

// ResolvedSession is a source session with display fields.
type ResolvedSession struct {
	SessionID string
	AgentID   string
	StartedAt time.Time
}

// ProvenanceView is the structured provenance read model.
type ProvenanceView struct {
	ArtifactID      string
	CreatedBy       string
	Parents         []ResolvedParent
	SourceSessions  []ResolvedSession
	PromotionChain  []PromotionRecord
}

// GetProvenance resolves parents, sessions and promotion chain for an artifact.
func (s *Store) GetProvenance(ctx context.Context, id string) (ProvenanceView, error) {
	a, err := s.Get(ctx, id)
	if err != nil {
		return ProvenanceView{}, err
	}
	view := ProvenanceView{
		ArtifactID:     a.ID,
		CreatedBy:      a.Provenance.CreatedBy,
		PromotionChain: a.Provenance.PromotionHistory,
	}
	if view.PromotionChain == nil {
		view.PromotionChain = []PromotionRecord{}
	}

	for _, pid := range a.Provenance.ParentArtifacts {
		parent, err := s.Get(ctx, pid)
		if err != nil {
			view.Parents = append(view.Parents, ResolvedParent{ID: pid})
			continue
		}
		view.Parents = append(view.Parents, ResolvedParent{
			ID:      parent.ID,
			Name:    parent.Name,
			Type:    parent.Type,
			Status:  parent.Status,
			Version: parent.Version,
		})
	}
	if view.Parents == nil {
		view.Parents = []ResolvedParent{}
	}

	for _, sid := range a.Provenance.SourceSessions {
		sess, err := s.resolveSession(ctx, sid)
		if err != nil {
			view.SourceSessions = append(view.SourceSessions, ResolvedSession{SessionID: sid})
			continue
		}
		view.SourceSessions = append(view.SourceSessions, sess)
	}
	if view.SourceSessions == nil {
		view.SourceSessions = []ResolvedSession{}
	}
	return view, nil
}

func (s *Store) resolveSession(ctx context.Context, sessionID string) (ResolvedSession, error) {
	row := s.db.QueryRowContext(ctx, `
		SELECT session_id, agent_id, started_at
		FROM mcp_sessions WHERE session_id = $1`, sessionID)
	var sess ResolvedSession
	if err := row.Scan(&sess.SessionID, &sess.AgentID, &sess.StartedAt); err != nil {
		// Slim catalog has no mcp_sessions table; treat as unresolved id.
		if err == sql.ErrNoRows || isUndefinedTable(err) {
			return ResolvedSession{SessionID: sessionID}, fmt.Errorf("session %s: %w", sessionID, ErrNotFound)
		}
		return ResolvedSession{}, err
	}
	return sess, nil
}

func isUndefinedTable(err error) bool {
	if err == nil {
		return false
	}
	msg := err.Error()
	return strings.Contains(msg, "does not exist") || strings.Contains(msg, "42P01")
}
