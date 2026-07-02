package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/lib/pq"
)

// ErrNotFound is returned when a requested artifact does not exist.
var ErrNotFound = errors.New("artifact not found")

// Store persists artifacts in PostgreSQL (+pgvector).
type Store struct {
	db *sql.DB
}

// NewStore wraps an open database handle.
func NewStore(db *sql.DB) *Store {
	return &Store{db: db}
}

// ListFilter narrows ListArtifacts results.
type ListFilter struct {
	Status      Status
	Type        Type
	OntologyRef string
	Name        string
	Limit       int
}

// Upsert inserts a new artifact or updates the existing one with the same
// name. On content change a new version row is appended (E02-F04); when the
// content hash is unchanged the row is left intact (dedup by hash).
func (s *Store) Upsert(ctx context.Context, a Artifact) (Artifact, error) {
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

	existing, err := s.GetByName(ctx, a.Name)
	switch {
	case errors.Is(err, ErrNotFound):
		return s.insert(ctx, a)
	case err != nil:
		return Artifact{}, err
	}

	if existing.ContentHash == a.ContentHash {
		return existing, nil // dedup: no change
	}

	next, err := NextVersion(existing.Version, BumpMinor)
	if err != nil {
		return Artifact{}, err
	}
	a.ID = existing.ID
	a.Version = next
	return s.update(ctx, a)
}

func (s *Store) insert(ctx context.Context, a Artifact) (Artifact, error) {
	paramsJSON, contentJSON, provJSON, metricsJSON, err := marshalArtifact(a)
	if err != nil {
		return Artifact{}, err
	}

	// A caller-provided id (e.g. the candidate's artifact_id from Kafka)
	// is preserved so downstream validation events can reference the row.
	row := s.db.QueryRowContext(ctx, `
		INSERT INTO artifacts (id, type, status, risk_level, version, content_hash, name,
		                       description, ontology_refs, parameters_schema, content,
		                       provenance, metrics)
		VALUES (COALESCE(NULLIF($1, '')::uuid, gen_random_uuid()),
		        $2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13)
		RETURNING id, created_at, updated_at`,
		a.ID, string(a.Type), string(a.Status), string(a.RiskLevel), a.Version, a.ContentHash,
		a.Name, a.Description, pq.Array(a.OntologyRefs), paramsJSON, contentJSON,
		provJSON, metricsJSON)
	if err := row.Scan(&a.ID, &a.CreatedAt, &a.UpdatedAt); err != nil {
		return Artifact{}, fmt.Errorf("insert artifact: %w", err)
	}

	if err := s.appendVersion(ctx, a); err != nil {
		return Artifact{}, err
	}
	if len(a.Embedding) > 0 {
		if err := s.StoreEmbedding(ctx, a.ID, a.Embedding); err != nil {
			return Artifact{}, err
		}
	}
	return a, nil
}

func (s *Store) update(ctx context.Context, a Artifact) (Artifact, error) {
	paramsJSON, contentJSON, provJSON, metricsJSON, err := marshalArtifact(a)
	if err != nil {
		return Artifact{}, err
	}

	row := s.db.QueryRowContext(ctx, `
		UPDATE artifacts
		SET type=$2, status=$3, risk_level=$4, version=$5, content_hash=$6,
		    description=$7, ontology_refs=$8, parameters_schema=$9, content=$10,
		    provenance=$11, metrics=$12, updated_at=now()
		WHERE id=$1
		RETURNING created_at, updated_at`,
		a.ID, string(a.Type), string(a.Status), string(a.RiskLevel), a.Version,
		a.ContentHash, a.Description, pq.Array(a.OntologyRefs), paramsJSON,
		contentJSON, provJSON, metricsJSON)
	if err := row.Scan(&a.CreatedAt, &a.UpdatedAt); err != nil {
		return Artifact{}, fmt.Errorf("update artifact: %w", err)
	}

	if err := s.appendVersion(ctx, a); err != nil {
		return Artifact{}, err
	}
	if len(a.Embedding) > 0 {
		if err := s.StoreEmbedding(ctx, a.ID, a.Embedding); err != nil {
			return Artifact{}, err
		}
	}
	return a, nil
}

func (s *Store) appendVersion(ctx context.Context, a Artifact) error {
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO artifact_versions (artifact_id, version, content_hash)
		VALUES ($1, $2, $3)
		ON CONFLICT (artifact_id, version) DO NOTHING`,
		a.ID, a.Version, a.ContentHash)
	if err != nil {
		return fmt.Errorf("append version: %w", err)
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
		SELECT id, type, status, risk_level, version, content_hash, name, description,
		       ontology_refs, parameters_schema, content, provenance, metrics,
		       created_at, updated_at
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

	query := `SELECT id, type, status, risk_level, version, content_hash, name, description,
	                 ontology_refs, parameters_schema, content, provenance, metrics,
	                 created_at, updated_at
	          FROM artifacts`
	if len(conds) > 0 {
		query += " WHERE " + strings.Join(conds, " AND ")
	}
	query += " ORDER BY updated_at DESC"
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
func (s *Store) UpdateStatus(ctx context.Context, id string, to Status) error {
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
	})
	if err != nil {
		return fmt.Errorf("encode promotion record: %w", err)
	}
	_, err = s.db.ExecContext(ctx, `
		UPDATE artifacts SET status = $2, updated_at = now(),
		       provenance = jsonb_set(provenance, '{promotion_history}',
		           COALESCE(provenance->'promotion_history', '[]'::jsonb) || $3::jsonb)
		WHERE id = $1`,
		id, string(to), record)
	if err != nil {
		return fmt.Errorf("update status: %w", err)
	}
	return nil
}

// VersionHistory returns all versions of an artifact, oldest first.
func (s *Store) VersionHistory(ctx context.Context, artifactID string) ([]ArtifactVersion, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT version, content_hash, created_at
		FROM artifact_versions WHERE artifact_id = $1 ORDER BY created_at`, artifactID)
	if err != nil {
		return nil, fmt.Errorf("version history: %w", err)
	}
	defer func() { _ = rows.Close() }()

	var out []ArtifactVersion
	for rows.Next() {
		var v ArtifactVersion
		if err := rows.Scan(&v.Version, &v.ContentHash, &v.CreatedAt); err != nil {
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

// SearchResult couples an artifact with its similarity score.
type SearchResult struct {
	Artifact   Artifact
	Similarity float64
}

// SearchByEmbedding returns the topK most similar artifacts by cosine
// similarity, filtered by minimum similarity.
func (s *Store) SearchByEmbedding(ctx context.Context, embedding []float32, topK int, minSimilarity float64) ([]SearchResult, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT a.id, a.type, a.status, a.risk_level, a.version, a.content_hash, a.name,
		       a.description, a.ontology_refs, a.parameters_schema, a.content,
		       a.provenance, a.metrics, a.created_at, a.updated_at,
		       1 - (e.embedding <=> $1::vector) AS similarity
		FROM artifact_embeddings e
		JOIN artifacts a ON a.id = e.artifact_id
		WHERE 1 - (e.embedding <=> $1::vector) >= $2
		ORDER BY e.embedding <=> $1::vector
		LIMIT $3`,
		vectorLiteral(embedding), minSimilarity, topK)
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
		if err := rows.Scan(&a.ID, &kind, &st, &risk, &a.Version, &a.ContentHash, &a.Name,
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

type scanner interface {
	Scan(dest ...any) error
}

func scanArtifact(row scanner) (Artifact, error) {
	var a Artifact
	var kind, st, risk string
	var refs pq.StringArray
	var paramsJSON, contentJSON, provJSON, metricsJSON []byte

	err := row.Scan(&a.ID, &kind, &st, &risk, &a.Version, &a.ContentHash, &a.Name,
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
