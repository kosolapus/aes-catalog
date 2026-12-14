package repository

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/lib/pq"
)

// ErrNotFound is returned when a requested artifact does not exist.
var ErrNotFound = errors.New("artifact not found")

// AuditWriter persists lifecycle audit entries.
type AuditWriter interface {
	Write(ctx context.Context, actor, action, artifactID string, details map[string]any) error
}

// Store persists artifacts in PostgreSQL (+pgvector).
type Store struct {
	db    *sql.DB
	audit AuditWriter
}

// NewStore wraps an open database handle.
func NewStore(db *sql.DB) *Store {
	return &Store{db: db}
}

// WithAudit enables audit_log writes on status transitions.
func (s *Store) WithAudit(audit AuditWriter) *Store {
	if s == nil {
		return nil
	}
	s.audit = audit
	return s
}

// ListFilter narrows ListArtifacts results.
type ListFilter struct {
	Status      Status
	Type        Type
	OntologyRef string
	Name        string
	CatalogKind string
	// Query is a case-insensitive substring match on name or description.
	Query  string
	Limit  int
	Offset int
}

// UpsertOptions controls upsert behaviour for seed/admin paths.
type UpsertOptions struct {
	// RefreshMetadata updates description, schema, status, and provenance
	// even when the content hash is unchanged. Interceptor dedup must leave
	// this false (default).
	RefreshMetadata bool
	// Bump selects the semver component incremented on content change.
	// The zero value keeps the historical default (minor).
	Bump *Bump
	// ExpectedContentHash enables optimistic concurrency: when set and the
	// stored row has a different hash the write fails with
	// ErrPreconditionFailed (RFC 7232 If-Match semantics).
	ExpectedContentHash string
	// Publish makes a content change the published revision at once
	// (seed and import paths that bring already-reviewed content). Without
	// it a content change on an existing artifact lands as a draft revision
	// and the previously published revision keeps being delivered.
	Publish bool
	// Actor is recorded as the revision author.
	Actor string
	// Parent overrides the parent revision recorded for a content change
	// (a proposal built on an older revision than the current one).
	Parent string
}

// ErrPreconditionFailed is returned when ExpectedContentHash does not match
// the stored artifact.
var ErrPreconditionFailed = errors.New("precondition failed: artifact changed since it was read")

// ParseBump reads a bump name (patch|minor|major).
func ParseBump(raw string) (Bump, bool) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "patch":
		return BumpPatch, true
	case "minor", "":
		return BumpMinor, true
	case "major":
		return BumpMajor, true
	}
	return BumpMinor, false
}

// Upsert inserts a new artifact or updates the existing one with the same
// name. On content change a new version row is appended (E02-F04); when the
// content hash is unchanged the row is left intact (dedup by hash) unless
// UpsertOptions.RefreshMetadata is set.
func (s *Store) Upsert(ctx context.Context, a Artifact, opts ...UpsertOptions) (Artifact, error) {
	var opt UpsertOptions
	if len(opts) > 0 {
		opt = opts[0]
	}
	if err := a.Validate(); err != nil {
		return Artifact{}, err
	}
	if a.ContentHash == "" {
		a.ContentHash = ContentHash(a.Content)
	}
	if a.Version == "" {
		a.Version = "0.1.0"
	}
	if a.OntologyRefs == nil {
		a.OntologyRefs = []string{}
	}
	if a.RiskLevel == "" {
		a.RiskLevel = RiskLow
	}
	if opt.Publish {
		a.Status = StatusPublished
	}
	author := opt.Actor
	if author == "" {
		author = a.Provenance.CreatedBy
	}

	existing, err := s.GetByName(ctx, a.Name)
	switch {
	case errors.Is(err, ErrNotFound):
		if a.Status == StatusPublished {
			a.PublishedHash = a.ContentHash
		}
		return s.insert(ctx, a, author)
	case err != nil:
		return Artifact{}, err
	}

	if opt.ExpectedContentHash != "" && opt.ExpectedContentHash != existing.ContentHash {
		return Artifact{}, fmt.Errorf("%w (have %s)", ErrPreconditionFailed, existing.ContentHash)
	}

	if existing.ContentHash == a.ContentHash {
		if !opt.RefreshMetadata || metadataEqual(existing, a) {
			return existing, nil // dedup: no change
		}
		a.ID = existing.ID
		a.Version = existing.Version
		a.ContentHash = existing.ContentHash
		a.PublishedHash = existing.PublishedHash
		if a.Status == StatusPublished {
			a.PublishedHash = a.ContentHash
		}
		return s.updateMetadata(ctx, a)
	}

	// A content change is a new revision. Unless the caller publishes it,
	// it is a draft and the previous published revision stays deliverable.
	a.PublishedHash = existing.PublishedHash
	switch {
	case a.Status == StatusPublished && opt.Publish:
		a.PublishedHash = a.ContentHash
	case existing.Status == StatusDeprecated && !opt.Publish:
		a.Status = StatusDeprecated
	default:
		a.Status = StatusDraft
	}

	bump := BumpMinor
	if opt.Bump != nil {
		bump = *opt.Bump
	}
	next, err := NextVersion(existing.Version, bump)
	if err != nil {
		return Artifact{}, err
	}
	a.ID = existing.ID
	a.Version = next
	parent := existing.ContentHash
	if opt.Parent != "" {
		parent = opt.Parent
	}
	return s.update(ctx, a, parent, author)
}

func metadataEqual(existing, desired Artifact) bool {
	if existing.Type != desired.Type ||
		existing.Status != desired.Status ||
		existing.RiskLevel != desired.RiskLevel ||
		existing.Description != desired.Description {
		return false
	}
	if !slices.Equal(existing.OntologyRefs, desired.OntologyRefs) {
		return false
	}
	if !jsonEqual(existing.ParametersSchema, desired.ParametersSchema) {
		return false
	}
	if !jsonEqual(existing.Content, desired.Content) {
		return false
	}
	return jsonEqual(existing.Provenance, desired.Provenance)
}

func jsonEqual(a, b any) bool {
	ja, err := json.Marshal(a)
	if err != nil {
		return false
	}
	jb, err := json.Marshal(b)
	if err != nil {
		return false
	}
	return bytes.Equal(ja, jb)
}

func (s *Store) updateMetadata(ctx context.Context, a Artifact) (Artifact, error) {
	paramsJSON, contentJSON, provJSON, metricsJSON, err := marshalArtifact(a)
	if err != nil {
		return Artifact{}, err
	}

	row := s.db.QueryRowContext(ctx, `
		UPDATE artifacts
		SET type=$2, status=$3, risk_level=$4,
		    description=$5, ontology_refs=$6, parameters_schema=$7, content=$8,
		    provenance=$9, metrics=$10, published_hash=$11, updated_at=now()
		WHERE id=$1
		RETURNING version, content_hash, created_at, updated_at`,
		a.ID, string(a.Type), string(a.Status), string(a.RiskLevel),
		a.Description, pq.Array(a.OntologyRefs), paramsJSON,
		contentJSON, provJSON, metricsJSON, a.PublishedHash)
	if err := row.Scan(&a.Version, &a.ContentHash, &a.CreatedAt, &a.UpdatedAt); err != nil {
		return Artifact{}, fmt.Errorf("update artifact metadata: %w", err)
	}
	return a, nil
}

func (s *Store) insert(ctx context.Context, a Artifact, author string) (Artifact, error) {
	paramsJSON, contentJSON, provJSON, metricsJSON, err := marshalArtifact(a)
	if err != nil {
		return Artifact{}, err
	}

	// A caller-provided id (e.g. the candidate's artifact_id from Kafka)
	// is preserved so downstream validation events can reference the row.
	row := s.db.QueryRowContext(ctx, `
		INSERT INTO artifacts (id, type, status, risk_level, version, content_hash, name,
		                       description, ontology_refs, parameters_schema, content,
		                       provenance, metrics, published_hash)
		VALUES (COALESCE(NULLIF($1, '')::uuid, gen_random_uuid()),
		        $2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14)
		RETURNING id, created_at, updated_at`,
		a.ID, string(a.Type), string(a.Status), string(a.RiskLevel), a.Version, a.ContentHash,
		a.Name, a.Description, pq.Array(a.OntologyRefs), paramsJSON, contentJSON,
		provJSON, metricsJSON, a.PublishedHash)
	if err := row.Scan(&a.ID, &a.CreatedAt, &a.UpdatedAt); err != nil {
		return Artifact{}, fmt.Errorf("insert artifact: %w", err)
	}
	const parent = ""

	if err := s.appendRevision(ctx, a, contentJSON, parent, author); err != nil {
		return Artifact{}, err
	}
	if len(a.Embedding) > 0 {
		if err := s.StoreEmbedding(ctx, a.ID, a.Embedding); err != nil {
			return Artifact{}, err
		}
	}
	return a, nil
}

func (s *Store) update(ctx context.Context, a Artifact, parent, author string) (Artifact, error) {
	paramsJSON, contentJSON, provJSON, metricsJSON, err := marshalArtifact(a)
	if err != nil {
		return Artifact{}, err
	}

	row := s.db.QueryRowContext(ctx, `
		UPDATE artifacts
		SET type=$2, status=$3, risk_level=$4, version=$5, content_hash=$6,
		    description=$7, ontology_refs=$8, parameters_schema=$9, content=$10,
		    provenance=$11, metrics=$12, published_hash=$13, updated_at=now()
		WHERE id=$1
		RETURNING created_at, updated_at`,
		a.ID, string(a.Type), string(a.Status), string(a.RiskLevel), a.Version,
		a.ContentHash, a.Description, pq.Array(a.OntologyRefs), paramsJSON,
		contentJSON, provJSON, metricsJSON, a.PublishedHash)
	if err := row.Scan(&a.CreatedAt, &a.UpdatedAt); err != nil {
		return Artifact{}, fmt.Errorf("update artifact: %w", err)
	}

	if err := s.appendRevision(ctx, a, contentJSON, parent, author); err != nil {
		return Artifact{}, err
	}
	if len(a.Embedding) > 0 {
		if err := s.StoreEmbedding(ctx, a.ID, a.Embedding); err != nil {
			return Artifact{}, err
		}
	}
	return a, nil
}

// appendRevision stores the body of a revision. Content identical to an
// existing revision of the same artifact is not stored twice.
func (s *Store) appendRevision(ctx context.Context, a Artifact, body []byte, parent, author string) error {
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO artifact_versions (artifact_id, version, content_hash, body, parent_hash, author)
		VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT DO NOTHING`,
		a.ID, a.Version, a.ContentHash, body, parent, author)
	if err != nil {
		return fmt.Errorf("append revision: %w", err)
	}
	return nil
}

// Get fetches an artifact by id.
func (s *Store) Get(ctx context.Context, id string) (Artifact, error) {
	return s.getWhere(ctx, "id = $1", id)
}

// GetByName fetches an artifact by unique name.
func (s *Store) GetByName(ctx context.Context, name string) (Artifact, error) {
	return s.getWhere(ctx, "name = $1", name)
}

func (s *Store) getWhere(ctx context.Context, where string, arg any) (Artifact, error) {
	// #nosec G202 -- `where` is a compile-time constant ("id = $1" / "name = $1"),
	// values are always passed as query parameters.
	row := s.db.QueryRowContext(ctx, `
		SELECT `+artifactColumns+`
		FROM artifacts WHERE `+where, arg)
	return scanArtifact(row)
}

// List returns artifacts matching the filter, newest first.
func (s *Store) List(ctx context.Context, f ListFilter) ([]Artifact, error) {
	var conds []string
	var args []any
	add := func(cond string, val any) {
		args = append(args, val)
		conds = append(conds, fmt.Sprintf(cond, len(args)))
	}
	if f.Status != "" {
		add("status = $%d", string(f.Status))
	}
	if f.Type != "" {
		add("type = $%d", string(f.Type))
	}
	if f.OntologyRef != "" {
		add("$%d = ANY(ontology_refs)", f.OntologyRef)
	}
	if f.Name != "" {
		add("name = $%d", f.Name)
	}
	if f.CatalogKind != "" {
		add("content->>'catalog_kind' = $%d", f.CatalogKind)
	}
	if q := strings.TrimSpace(f.Query); q != "" {
		add("(name ILIKE $%d OR description ILIKE $%[1]d)", "%"+q+"%")
	}

	query := `SELECT ` + artifactColumns + `
	          FROM artifacts`
	if len(conds) > 0 {
		query += " WHERE " + strings.Join(conds, " AND ")
	}
	query += " ORDER BY updated_at DESC"
	if f.Offset > 0 {
		args = append(args, f.Offset)
		query += fmt.Sprintf(" OFFSET $%d", len(args)) // #nosec G202 -- placeholder index only
	}
	if f.Limit > 0 {
		args = append(args, f.Limit)
		query += fmt.Sprintf(" LIMIT $%d", len(args)) // #nosec G202 -- placeholder index only
	}

	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list artifacts: %w", err)
	}
	defer func() { _ = rows.Close() }()

	var out []Artifact
	for rows.Next() {
		a, err := scanArtifact(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

// UpdateStatus applies an ADR-008 transition; invalid transitions error.
func (s *Store) UpdateStatus(ctx context.Context, id string, to Status, meta ...TransitionMeta) error {
	var m TransitionMeta
	if len(meta) > 0 {
		m = meta[0]
	}
	if m.Actor == "" {
		m.Actor = "system"
	}
	if m.Trigger == "" {
		m.Trigger = "validation"
	}

	current, err := s.Get(ctx, id)
	if err != nil {
		return err
	}
	if current.Status == to {
		return nil // idempotent no-op (event redelivery)
	}
	if !CanTransition(current.Status, to) {
		return fmt.Errorf("invalid status transition %s -> %s", current.Status, to)
	}
	// Every transition is appended to provenance.promotion_history so the
	// full lifecycle chain is auditable (TRS §4.2).
	record, err := json.Marshal(PromotionRecord{
		From: string(current.Status), To: string(to), At: time.Now().UTC(),
		Actor: m.Actor, Reason: m.Reason, Trigger: m.Trigger,
	})
	if err != nil {
		return fmt.Errorf("encode promotion record: %w", err)
	}
	// Publishing makes the current revision the delivered one.
	_, err = s.db.ExecContext(ctx, `
		UPDATE artifacts SET status = $2, updated_at = now(),
		       published_hash = CASE WHEN $2 = 'published' THEN content_hash ELSE published_hash END,
		       provenance = jsonb_set(provenance, '{promotion_history}',
		           COALESCE(provenance->'promotion_history', '[]'::jsonb) || $3::jsonb)
		WHERE id = $1`,
		id, string(to), record)
	if err != nil {
		return fmt.Errorf("update status: %w", err)
	}
	if s.audit != nil {
		_ = s.audit.Write(ctx, m.Actor, "status.transition", id, map[string]any{
			"from": string(current.Status), "to": string(to),
			"reason": m.Reason, "trigger": m.Trigger,
		})
	}
	return nil
}

// AppendFormationPhase records an evolution phase on artifact provenance (ADR-018 lineage).
func (s *Store) AppendFormationPhase(ctx context.Context, id, phase, reason string) error {
	entry, err := json.Marshal(map[string]any{
		"phase": phase, "reason": reason, "at": time.Now().UTC().Format(time.RFC3339),
	})
	if err != nil {
		return err
	}
	_, err = s.db.ExecContext(ctx, `
		UPDATE artifacts SET updated_at = now(),
		       provenance = jsonb_set(
		           jsonb_set(provenance, '{formation_lineage,phase}', to_jsonb($2::text)),
		           '{formation_lineage,misfit_signals}',
		           COALESCE(provenance->'formation_lineage'->'misfit_signals', '[]'::jsonb) || $3::jsonb)
		WHERE id = $1::uuid`, id, phase, entry)
	if err != nil {
		return fmt.Errorf("append formation phase: %w", err)
	}
	return nil
}

// UpdateOntologyRefs replaces ontology_refs on an artifact (admin path).
func (s *Store) UpdateOntologyRefs(ctx context.Context, id string, refs []string, meta TransitionMeta) error {
	if meta.Actor == "" {
		meta.Actor = "system"
	}
	if meta.Trigger == "" {
		meta.Trigger = "admin"
	}
	if refs == nil {
		refs = []string{}
	}
	res, err := s.db.ExecContext(ctx, `
		UPDATE artifacts SET ontology_refs = $2, updated_at = now() WHERE id = $1`,
		id, pq.Array(refs))
	if err != nil {
		return fmt.Errorf("update ontology refs: %w", err)
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	if s.audit != nil {
		_ = s.audit.Write(ctx, meta.Actor, "ontology_refs.updated", id, map[string]any{
			"refs": refs, "reason": meta.Reason, "trigger": meta.Trigger,
		})
	}
	return nil
}

// DeleteHard removes an artifact row after archive (ADR-008 §6).
func (s *Store) DeleteHard(ctx context.Context, id string) error {
	res, err := s.db.ExecContext(ctx, `DELETE FROM artifacts WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("delete artifact: %w", err)
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

// VersionHistory returns all revisions of an artifact, oldest first.
func (s *Store) VersionHistory(ctx context.Context, artifactID string) ([]ArtifactVersion, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT v.version, v.content_hash, v.created_at, v.parent_hash, v.author,
		       v.content_hash = a.published_hash
		FROM artifact_versions v JOIN artifacts a ON a.id = v.artifact_id
		WHERE v.artifact_id = $1 ORDER BY v.created_at`, artifactID)
	if err != nil {
		return nil, fmt.Errorf("version history: %w", err)
	}
	defer func() { _ = rows.Close() }()

	var out []ArtifactVersion
	for rows.Next() {
		var v ArtifactVersion
		if err := rows.Scan(&v.Version, &v.ContentHash, &v.CreatedAt, &v.ParentHash, &v.Author, &v.Published); err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, rows.Err()
}

// StoreEmbedding upserts the artifact embedding vector.
func (s *Store) StoreEmbedding(ctx context.Context, artifactID string, embedding []float32) error {
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO artifact_embeddings (artifact_id, embedding)
		VALUES ($1, $2::vector)
		ON CONFLICT (artifact_id) DO UPDATE SET embedding = EXCLUDED.embedding`,
		artifactID, vectorLiteral(embedding))
	if err != nil {
		return fmt.Errorf("store embedding: %w", err)
	}
	return nil
}

// RecordUsage folds one tool invocation into the artifact metrics
// (usage_count, success_rate, avg_latency_ms) using incremental averages.
// Matching is by artifact name = trace tool name; unknown tools are a
// no-op. Feeds canary decisions (ADR-009) and the LRU lifecycle recency.
func (s *Store) RecordUsage(ctx context.Context, toolName string, success bool, latencyMs int64) error {
	successVal := 0.0
	if success {
		successVal = 1.0
	}
	_, err := s.db.ExecContext(ctx, `
		UPDATE artifacts SET metrics = jsonb_build_object(
			'usage_count', cnt + 1,
			'success_rate', ((sr * cnt) + $2) / (cnt + 1),
			'avg_latency_ms', FLOOR(((lat * cnt) + $3) / (cnt + 1))
		), updated_at = now()
		FROM (
			SELECT id AS aid,
			       COALESCE((metrics->>'usage_count')::bigint, 0)::float8 AS cnt,
			       COALESCE((metrics->>'success_rate')::float8, 0) AS sr,
			       COALESCE((metrics->>'avg_latency_ms')::float8, 0) AS lat
			FROM artifacts WHERE name = $1
		) cur
		WHERE artifacts.id = cur.aid`,
		toolName, successVal, float64(latencyMs))
	if err != nil {
		return fmt.Errorf("record usage: %w", err)
	}
	return nil
}

// ListApprovedReflexTools returns names of published atomic tools and evolved reflexes.
func (s *Store) ListApprovedReflexTools(ctx context.Context) ([]string, error) {
	seen := map[string]bool{}
	var names []string
	for _, typ := range []Type{TypeTool, TypeReflex} {
		arts, err := s.List(ctx, ListFilter{Type: typ, Status: StatusPublished})
		if err != nil {
			return nil, err
		}
		for _, a := range arts {
			if !seen[a.Name] {
				seen[a.Name] = true
				names = append(names, a.Name)
			}
		}
	}
	return names, nil
}

// SearchResult couples an artifact with its similarity score.
type SearchResult struct {
	Artifact   Artifact
	Similarity float64
}

// SearchByEmbedding returns the topK most similar artifacts by cosine
// similarity, filtered by minimum similarity.
func (s *Store) SearchByEmbedding(ctx context.Context, embedding []float32, topK int, minSimilarity float64, statusFilter Status) ([]SearchResult, error) {
	query := `
		SELECT a.id, a.type, a.status, a.risk_level, a.version, a.content_hash, a.published_hash, a.name,
		       a.description, a.ontology_refs, a.parameters_schema, a.content,
		       a.provenance, a.metrics, a.created_at, a.updated_at,
		       1 - (e.embedding <=> $1::vector) AS similarity
		FROM artifact_embeddings e
		JOIN artifacts a ON a.id = e.artifact_id
		WHERE 1 - (e.embedding <=> $1::vector) >= $2`
	args := []any{vectorLiteral(embedding), minSimilarity}
	if statusFilter != "" {
		args = append(args, string(statusFilter))
		query += fmt.Sprintf(" AND a.status = $%d", len(args)) // #nosec G202 -- placeholder index only
	}
	args = append(args, topK)
	query += fmt.Sprintf(" ORDER BY e.embedding <=> $1::vector LIMIT $%d", len(args)) // #nosec G202

	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("vector search: %w", err)
	}
	defer func() { _ = rows.Close() }()

	var out []SearchResult
	for rows.Next() {
		var a Artifact
		var sim float64
		var kind, st, risk string
		var refs pq.StringArray
		var paramsJSON, contentJSON, provJSON, metricsJSON []byte
		if err := rows.Scan(&a.ID, &kind, &st, &risk, &a.Version, &a.ContentHash, &a.PublishedHash, &a.Name,
			&a.Description, &refs, &paramsJSON, &contentJSON, &provJSON, &metricsJSON,
			&a.CreatedAt, &a.UpdatedAt, &sim); err != nil {
			return nil, err
		}
		fillArtifact(&a, kind, st, risk, refs, paramsJSON, contentJSON, provJSON, metricsJSON)
		out = append(out, SearchResult{Artifact: a, Similarity: sim})
	}
	return out, rows.Err()
}

// ArtifactVersion is one entry of the version history.
type ArtifactVersion struct {
	Version     string
	ContentHash string
	CreatedAt   sql.NullTime
	ParentHash  string
	Author      string
	// Published marks the revision resolve-by-name delivers.
	Published bool
}

func vectorLiteral(v []float32) string {
	var sb strings.Builder
	sb.WriteByte('[')
	for i, f := range v {
		if i > 0 {
			sb.WriteByte(',')
		}
		fmt.Fprintf(&sb, "%g", f)
	}
	sb.WriteByte(']')
	return sb.String()
}

func marshalArtifact(a Artifact) (params, content, prov, metrics []byte, err error) {
	if params, err = json.Marshal(orEmpty(a.ParametersSchema)); err != nil {
		return nil, nil, nil, nil, fmt.Errorf("marshal parameters: %w", err)
	}
	if content, err = json.Marshal(orEmpty(a.Content)); err != nil {
		return nil, nil, nil, nil, fmt.Errorf("marshal content: %w", err)
	}
	if prov, err = json.Marshal(a.Provenance); err != nil {
		return nil, nil, nil, nil, fmt.Errorf("marshal provenance: %w", err)
	}
	if metrics, err = json.Marshal(a.Metrics); err != nil {
		return nil, nil, nil, nil, fmt.Errorf("marshal metrics: %w", err)
	}
	return params, content, prov, metrics, nil
}

func orEmpty(m map[string]any) map[string]any {
	if m == nil {
		return map[string]any{}
	}
	return m
}

// artifactColumns is the column list scanArtifact expects.
const artifactColumns = `id, type, status, risk_level, version, content_hash, published_hash, name, description,
		       ontology_refs, parameters_schema, content, provenance, metrics,
		       created_at, updated_at`

type scanner interface {
	Scan(dest ...any) error
}

func scanArtifact(row scanner) (Artifact, error) {
	var a Artifact
	var kind, st, risk string
	var refs pq.StringArray
	var paramsJSON, contentJSON, provJSON, metricsJSON []byte

	err := row.Scan(&a.ID, &kind, &st, &risk, &a.Version, &a.ContentHash, &a.PublishedHash, &a.Name,
		&a.Description, &refs, &paramsJSON, &contentJSON, &provJSON, &metricsJSON,
		&a.CreatedAt, &a.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return Artifact{}, ErrNotFound
	}
	if err != nil {
		return Artifact{}, fmt.Errorf("scan artifact: %w", err)
	}
	fillArtifact(&a, kind, st, risk, refs, paramsJSON, contentJSON, provJSON, metricsJSON)
	return a, nil
}

func fillArtifact(a *Artifact, kind, st, risk string, refs pq.StringArray, paramsJSON, contentJSON, provJSON, metricsJSON []byte) {
	a.Type = Type(kind)
	a.Status = Status(st)
	a.RiskLevel = RiskLevel(risk)
	a.OntologyRefs = refs
	_ = json.Unmarshal(paramsJSON, &a.ParametersSchema)
	_ = json.Unmarshal(contentJSON, &a.Content)
	_ = json.Unmarshal(provJSON, &a.Provenance)
	_ = json.Unmarshal(metricsJSON, &a.Metrics)
}

// ErrNotPublished is returned when an artifact has no published revision.
var ErrNotPublished = errors.New("artifact has no published revision")

// ErrAmbiguousRevision is returned when a hash prefix matches several revisions.
var ErrAmbiguousRevision = errors.New("revision prefix is ambiguous")

// Revision returns the artifact as it was at one revision. hash may be a
// prefix of at least 7 hex characters. Metadata (name, type, status) is the
// artifact's current metadata; Content, ContentHash and Version come from
// the revision.
func (s *Store) Revision(ctx context.Context, artifactID, hash string) (Artifact, error) {
	a, err := s.Get(ctx, artifactID)
	if err != nil {
		return Artifact{}, err
	}
	return s.revisionOf(ctx, a, hash)
}

func (s *Store) revisionOf(ctx context.Context, a Artifact, hash string) (Artifact, error) {
	hash = strings.ToLower(strings.TrimSpace(hash))
	if hash == "" {
		return Artifact{}, fmt.Errorf("%w: empty revision", ErrNotFound)
	}
	if strings.HasPrefix(a.ContentHash, hash) {
		return a, nil
	}
	rows, err := s.db.QueryContext(ctx, `
		SELECT version, content_hash, body FROM artifact_versions
		WHERE artifact_id = $1 AND content_hash LIKE $2 || '%'
		LIMIT 2`, a.ID, hash)
	if err != nil {
		return Artifact{}, fmt.Errorf("revision: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var found []Artifact
	for rows.Next() {
		rev := a
		var body []byte
		if err := rows.Scan(&rev.Version, &rev.ContentHash, &body); err != nil {
			return Artifact{}, err
		}
		rev.Content = nil
		if err := json.Unmarshal(body, &rev.Content); err != nil {
			return Artifact{}, fmt.Errorf("revision body: %w", err)
		}
		found = append(found, rev)
	}
	if err := rows.Err(); err != nil {
		return Artifact{}, err
	}
	switch len(found) {
	case 0:
		return Artifact{}, fmt.Errorf("%w: %s@%s", ErrNotFound, a.Name, hash)
	case 1:
		if len(found[0].Content) == 0 {
			return Artifact{}, fmt.Errorf("%w: %s@%s has no stored body", ErrNotFound, a.Name, hash)
		}
		return found[0], nil
	default:
		return Artifact{}, fmt.Errorf("%w: %s@%s", ErrAmbiguousRevision, a.Name, hash)
	}
}

// Published returns the published revision of the artifact with this name.
// Deprecated artifacts are returned too; callers decide whether to offer them.
func (s *Store) Published(ctx context.Context, name string) (Artifact, error) {
	a, err := s.GetByName(ctx, name)
	if err != nil {
		return Artifact{}, err
	}
	return s.PublishedOf(ctx, a)
}

// PublishedOf returns the published revision of an already loaded artifact.
func (s *Store) PublishedOf(ctx context.Context, a Artifact) (Artifact, error) {
	if a.PublishedHash == "" {
		return Artifact{}, fmt.Errorf("%w: %s", ErrNotPublished, a.Name)
	}
	return s.revisionOf(ctx, a, a.PublishedHash)
}

// RevisionByName is Revision addressed by artifact name.
func (s *Store) RevisionByName(ctx context.Context, name, hash string) (Artifact, error) {
	a, err := s.GetByName(ctx, name)
	if err != nil {
		return Artifact{}, err
	}
	return s.revisionOf(ctx, a, hash)
}
