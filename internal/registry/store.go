package registry

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"

	registryv1 "github.com/aes-platform/aes/gen/registry/v1"
)

// ErrNotFound is returned when a tool source does not exist.
var ErrNotFound = errors.New("tool source not found")

// ToolSource is the domain model for a federated provider.
type ToolSource struct {
	ID         string
	Name       string
	Slug       string
	Kind       registryv1.ToolSourceKind
	Config     map[string]any
	Status     registryv1.ToolSourceStatus
	LastSyncAt *time.Time
	LastError  string
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

// NamespaceKey returns the operator-facing prefix for federated tool names.
func (ts ToolSource) NamespaceKey() string {
	if ts.Slug != "" {
		return ts.Slug
	}
	return ts.ID
}

// CachedTool is a synced tool entry from an external source.
type CachedTool struct {
	SourceID       string
	Name           string
	NamespacedName string
	Description    string
	InputSchema    map[string]any
	SyncedAt       time.Time
}

// Store persists tool sources and cached tools.
type Store struct {
	db *sql.DB
}

// NewStore wraps a database handle.
func NewStore(db *sql.DB) *Store {
	return &Store{db: db}
}

func kindToString(k registryv1.ToolSourceKind) string {
	switch k {
	case registryv1.ToolSourceKind_TOOL_SOURCE_KIND_MCP_HTTP:
		return "mcp_http"
	case registryv1.ToolSourceKind_TOOL_SOURCE_KIND_MCP_STDIO:
		return "mcp_stdio"
	case registryv1.ToolSourceKind_TOOL_SOURCE_KIND_BUILTIN:
		return "builtin"
	case registryv1.ToolSourceKind_TOOL_SOURCE_KIND_SCRIPT:
		return "script"
	case registryv1.ToolSourceKind_TOOL_SOURCE_KIND_REPOSITORY:
		return "repository"
	default:
		return "unspecified"
	}
}

func kindFromString(s string) registryv1.ToolSourceKind {
	switch s {
	case "mcp_http":
		return registryv1.ToolSourceKind_TOOL_SOURCE_KIND_MCP_HTTP
	case "mcp_stdio":
		return registryv1.ToolSourceKind_TOOL_SOURCE_KIND_MCP_STDIO
	case "builtin":
		return registryv1.ToolSourceKind_TOOL_SOURCE_KIND_BUILTIN
	case "script":
		return registryv1.ToolSourceKind_TOOL_SOURCE_KIND_SCRIPT
	case "repository":
		return registryv1.ToolSourceKind_TOOL_SOURCE_KIND_REPOSITORY
	default:
		return registryv1.ToolSourceKind_TOOL_SOURCE_KIND_UNSPECIFIED
	}
}

func statusToString(s registryv1.ToolSourceStatus) string {
	switch s {
	case registryv1.ToolSourceStatus_TOOL_SOURCE_STATUS_ACTIVE:
		return "active"
	case registryv1.ToolSourceStatus_TOOL_SOURCE_STATUS_DISABLED:
		return "disabled"
	case registryv1.ToolSourceStatus_TOOL_SOURCE_STATUS_ERROR:
		return "error"
	default:
		return "active"
	}
}

func statusFromString(s string) registryv1.ToolSourceStatus {
	switch s {
	case "active":
		return registryv1.ToolSourceStatus_TOOL_SOURCE_STATUS_ACTIVE
	case "disabled":
		return registryv1.ToolSourceStatus_TOOL_SOURCE_STATUS_DISABLED
	case "error":
		return registryv1.ToolSourceStatus_TOOL_SOURCE_STATUS_ERROR
	default:
		return registryv1.ToolSourceStatus_TOOL_SOURCE_STATUS_UNSPECIFIED
	}
}

// Create inserts a new tool source.
func (s *Store) Create(ctx context.Context, name string, kind registryv1.ToolSourceKind, config map[string]any, slug string) (ToolSource, error) {
	if config == nil {
		config = map[string]any{}
	}
	cfgJSON, err := json.Marshal(config)
	if err != nil {
		return ToolSource{}, err
	}
	id := uuid.NewString()
	row := s.db.QueryRowContext(ctx, `
		INSERT INTO tool_sources (id, name, kind, config, status, slug)
		VALUES ($1, $2, $3, $4::jsonb, 'active', NULLIF($5, ''))
		RETURNING last_sync_at, last_error, created_at, updated_at, COALESCE(slug, '')`,
		id, name, kindToString(kind), cfgJSON, slug)
	var ts ToolSource
	ts.ID = id
	ts.Name = name
	ts.Slug = slug
	ts.Kind = kind
	ts.Config = config
	ts.Status = registryv1.ToolSourceStatus_TOOL_SOURCE_STATUS_ACTIVE
	if err := row.Scan(&ts.LastSyncAt, &ts.LastError, &ts.CreatedAt, &ts.UpdatedAt, &ts.Slug); err != nil {
		return ToolSource{}, fmt.Errorf("insert tool source: %w", err)
	}
	return ts, nil
}

// Get loads one tool source by id or slug.
func (s *Store) Get(ctx context.Context, idOrSlug string) (ToolSource, error) {
	row := s.db.QueryRowContext(ctx, `
		SELECT id, name, kind, config, status, last_sync_at, last_error, created_at, updated_at, COALESCE(slug, '')
		FROM tool_sources WHERE id::text = $1 OR slug = $1`, idOrSlug)
	return scanToolSource(row)
}

// List returns tool sources with optional filters.
func (s *Store) List(ctx context.Context, kind registryv1.ToolSourceKind, status registryv1.ToolSourceStatus) ([]ToolSource, error) {
	query := `SELECT id, name, kind, config, status, last_sync_at, last_error, created_at, updated_at, COALESCE(slug, '') FROM tool_sources WHERE 1=1`
	args := []any{}
	if kind != registryv1.ToolSourceKind_TOOL_SOURCE_KIND_UNSPECIFIED {
		args = append(args, kindToString(kind))
		query += fmt.Sprintf(" AND kind = $%d", len(args))
	}
	if status != registryv1.ToolSourceStatus_TOOL_SOURCE_STATUS_UNSPECIFIED {
		args = append(args, statusToString(status))
		query += fmt.Sprintf(" AND status = $%d", len(args)) // #nosec G202 -- placeholder index only
	}
	query += " ORDER BY name"
	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var out []ToolSource
	for rows.Next() {
		ts, err := scanToolSource(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, ts)
	}
	return out, rows.Err()
}

// Update modifies a tool source.
func (s *Store) Update(ctx context.Context, id, name string, kind registryv1.ToolSourceKind, config map[string]any, status registryv1.ToolSourceStatus) (ToolSource, error) {
	if config == nil {
		config = map[string]any{}
	}
	cfgJSON, err := json.Marshal(config)
	if err != nil {
		return ToolSource{}, err
	}
	row := s.db.QueryRowContext(ctx, `
		UPDATE tool_sources
		SET name = $2, kind = $3, config = $4::jsonb, status = $5, updated_at = now()
		WHERE id = $1
		RETURNING id, name, kind, config, status, last_sync_at, last_error, created_at, updated_at, COALESCE(slug, '')`,
		id, name, kindToString(kind), cfgJSON, statusToString(status))
	ts, err := scanToolSource(row)
	if errors.Is(err, sql.ErrNoRows) {
		return ToolSource{}, ErrNotFound
	}
	return ts, err
}

// Delete removes a tool source.
func (s *Store) Delete(ctx context.Context, id string) error {
	res, err := s.db.ExecContext(ctx, `DELETE FROM tool_sources WHERE id = $1`, id)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

// SetSyncResult updates sync metadata and replaces cached tools.
func (s *Store) SetSyncResult(ctx context.Context, id string, tools []CachedTool, syncErr error) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback() //nolint:errcheck

	status := "active"
	lastError := ""
	if syncErr != nil {
		status = "error"
		lastError = syncErr.Error()
	}
	if _, err := tx.ExecContext(ctx, `
		UPDATE tool_sources SET status = $2, last_error = $3, last_sync_at = now(), updated_at = now()
		WHERE id = $1`, id, status, lastError); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM tool_source_tools WHERE source_id = $1`, id); err != nil {
		return err
	}
	for _, t := range tools {
		schemaJSON, err := json.Marshal(t.InputSchema)
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO tool_source_tools (source_id, name, namespaced_name, description, input_schema)
			VALUES ($1, $2, $3, $4, $5::jsonb)`,
			id, t.Name, t.NamespacedName, t.Description, schemaJSON); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// ListCachedTools returns cached tools for one source or all active sources.
func (s *Store) ListCachedTools(ctx context.Context, sourceID string) ([]CachedTool, error) {
	query := `
		SELECT t.source_id, t.name, t.namespaced_name, t.description, t.input_schema, t.synced_at
		FROM tool_source_tools t
		JOIN tool_sources s ON s.id = t.source_id
		WHERE s.status = 'active'`
	args := []any{}
	if sourceID != "" {
		args = append(args, sourceID)
		query += fmt.Sprintf(" AND t.source_id = $%d", len(args)) // #nosec G202 -- placeholder index only
	}
	query += " ORDER BY t.namespaced_name"
	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var out []CachedTool
	for rows.Next() {
		var ct CachedTool
		var schemaJSON []byte
		if err := rows.Scan(&ct.SourceID, &ct.Name, &ct.NamespacedName, &ct.Description, &schemaJSON, &ct.SyncedAt); err != nil {
			return nil, err
		}
		_ = json.Unmarshal(schemaJSON, &ct.InputSchema)
		out = append(out, ct)
	}
	return out, rows.Err()
}

// ListActiveSources returns all active tool sources.
func (s *Store) ListActiveSources(ctx context.Context) ([]ToolSource, error) {
	return s.List(ctx, registryv1.ToolSourceKind_TOOL_SOURCE_KIND_UNSPECIFIED, registryv1.ToolSourceStatus_TOOL_SOURCE_STATUS_ACTIVE)
}

// ListReconcilableSources returns tool sources eligible for periodic sync.
// Active sources are always included. Error sources are retried after errorRetry.
func (s *Store) ListReconcilableSources(ctx context.Context, errorRetry time.Duration) ([]ToolSource, error) {
	sources, err := s.List(ctx, registryv1.ToolSourceKind_TOOL_SOURCE_KIND_UNSPECIFIED, registryv1.ToolSourceStatus_TOOL_SOURCE_STATUS_UNSPECIFIED)
	if err != nil {
		return nil, err
	}
	now := time.Now()
	out := make([]ToolSource, 0, len(sources))
	for _, src := range sources {
		if reconcilableSource(src, errorRetry, now) {
			out = append(out, src)
		}
	}
	return out, nil
}

func reconcilableSource(src ToolSource, errorRetry time.Duration, now time.Time) bool {
	switch src.Status {
	case registryv1.ToolSourceStatus_TOOL_SOURCE_STATUS_DISABLED:
		return false
	case registryv1.ToolSourceStatus_TOOL_SOURCE_STATUS_ACTIVE:
		return true
	case registryv1.ToolSourceStatus_TOOL_SOURCE_STATUS_ERROR:
		return src.LastSyncAt == nil || now.Sub(*src.LastSyncAt) >= errorRetry
	default:
		return false
	}
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanToolSource(row rowScanner) (ToolSource, error) {
	var ts ToolSource
	var kind, status string
	var cfgJSON []byte
	if err := row.Scan(&ts.ID, &ts.Name, &kind, &cfgJSON, &status, &ts.LastSyncAt, &ts.LastError, &ts.CreatedAt, &ts.UpdatedAt, &ts.Slug); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ToolSource{}, ErrNotFound
		}
		return ToolSource{}, err
	}
	ts.Kind = kindFromString(kind)
	ts.Status = statusFromString(status)
	_ = json.Unmarshal(cfgJSON, &ts.Config)
	return ts, nil
}
