package ontology

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
)

// ErrNotFound is returned when a requested row does not exist.
var ErrNotFound = errors.New("not found")

// Store persists entity types and relations in PostgreSQL.
type Store struct {
	db *sql.DB
}

// NewStore wraps an open database handle.
func NewStore(db *sql.DB) *Store {
	return &Store{db: db}
}

// CreateEntityType inserts a new entity type and returns it with
// generated fields populated.
func (s *Store) CreateEntityType(ctx context.Context, et EntityType) (EntityType, error) {
	if err := et.Validate(); err != nil {
		return EntityType{}, err
	}
	schemaJSON, err := json.Marshal(et.Schema)
	if err != nil {
		return EntityType{}, fmt.Errorf("marshal schema: %w", err)
	}

	row := s.db.QueryRowContext(ctx, `
		INSERT INTO entity_types (name, kind, schema)
		VALUES ($1, $2, $3)
		RETURNING id, version, created_at, updated_at`,
		et.Name, string(et.Kind), schemaJSON)

	if err := row.Scan(&et.ID, &et.Version, &et.CreatedAt, &et.UpdatedAt); err != nil {
		return EntityType{}, fmt.Errorf("insert entity type: %w", err)
	}
	if err := s.bumpSchemaVersion(ctx, bumpMinor); err != nil {
		return EntityType{}, err
	}
	return et, nil
}

// GetEntityType fetches an entity type by id.
func (s *Store) GetEntityType(ctx context.Context, id string) (EntityType, error) {
	row := s.db.QueryRowContext(ctx, `
		SELECT id, name, kind, schema, version, created_at, updated_at
		FROM entity_types WHERE id = $1`, id)
	return scanEntityType(row)
}

// GetEntityTypeByName fetches an entity type by unique name.
func (s *Store) GetEntityTypeByName(ctx context.Context, name string) (EntityType, error) {
	row := s.db.QueryRowContext(ctx, `
		SELECT id, name, kind, schema, version, created_at, updated_at
		FROM entity_types WHERE name = $1`, name)
	return scanEntityType(row)
}

// ListEntityTypes returns entity types, optionally filtered by kind.
func (s *Store) ListEntityTypes(ctx context.Context, kind Kind) ([]EntityType, error) {
	list, _, err := s.ListEntityTypesPage(ctx, kind, 0, 0)
	return list, err
}

// ListEntityTypesPage returns a page of entity types ordered by name.
// limit 0 means no limit (all rows from offset).
func (s *Store) ListEntityTypesPage(ctx context.Context, kind Kind, offset, limit int) ([]EntityType, string, error) {
	query := `SELECT id, name, kind, schema, version, created_at, updated_at
	          FROM entity_types`
	args := []any{}
	if kind != "" {
		query += ` WHERE kind = $1`
		args = append(args, string(kind))
	}
	query += ` ORDER BY name`
	if offset > 0 {
		args = append(args, offset)
		query += fmt.Sprintf(" OFFSET $%d", len(args))
	}
	fetchLimit := limit
	if limit > 0 {
		args = append(args, fetchLimit+1)
		query += fmt.Sprintf(" LIMIT $%d", len(args)) // #nosec G202 -- placeholder index only
	}

	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, "", fmt.Errorf("list entity types: %w", err)
	}
	defer func() { _ = rows.Close() }()

	var out []EntityType
	for rows.Next() {
		et, err := scanEntityType(rows)
		if err != nil {
			return nil, "", err
		}
		out = append(out, et)
	}
	if err := rows.Err(); err != nil {
		return nil, "", err
	}

	var nextToken string
	if limit > 0 && len(out) > limit {
		out = out[:limit]
		nextToken = encodePageToken(offset+limit, limit)
	}
	return out, nextToken, nil
}

// UpdateEntityTypeSchema replaces the schema and bumps updated_at.
func (s *Store) UpdateEntityTypeSchema(ctx context.Context, id string, schema map[string]any) (EntityType, error) {
	schemaJSON, err := json.Marshal(schema)
	if err != nil {
		return EntityType{}, fmt.Errorf("marshal schema: %w", err)
	}
	res, err := s.db.ExecContext(ctx, `
		UPDATE entity_types SET schema = $2, updated_at = now() WHERE id = $1`,
		id, schemaJSON)
	if err != nil {
		return EntityType{}, fmt.Errorf("update entity type: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return EntityType{}, ErrNotFound
	}
	if err := s.bumpSchemaVersion(ctx, bumpMajor); err != nil {
		return EntityType{}, err
	}
	return s.GetEntityType(ctx, id)
}

// DeleteEntityType removes an entity type (relations cascade).
func (s *Store) DeleteEntityType(ctx context.Context, id string) error {
	res, err := s.db.ExecContext(ctx, `DELETE FROM entity_types WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("delete entity type: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return s.bumpSchemaVersion(ctx, bumpMajor)
}

// CreateRelation inserts a relation between two entity types.
func (s *Store) CreateRelation(ctx context.Context, r Relation) (Relation, error) {
	if err := r.Validate(); err != nil {
		return Relation{}, err
	}
	row := s.db.QueryRowContext(ctx, `
		INSERT INTO entity_relations (from_entity_id, to_entity_id, relation_type)
		VALUES ($1, $2, $3)
		RETURNING id`,
		r.FromEntityID, r.ToEntityID, string(r.Type))
	if err := row.Scan(&r.ID); err != nil {
		return Relation{}, fmt.Errorf("insert relation: %w", err)
	}
	if err := s.bumpSchemaVersion(ctx, bumpMinor); err != nil {
		return Relation{}, err
	}
	return r, nil
}

// ListRelationsByEntity returns all relations where the entity is either
// endpoint.
func (s *Store) ListRelationsByEntity(ctx context.Context, entityID string) ([]Relation, error) {
	return s.listRelations(ctx, `
		SELECT id, from_entity_id, to_entity_id, relation_type
		FROM entity_relations
		WHERE from_entity_id = $1 OR to_entity_id = $1`, entityID)
}

// ListOutgoingRelations returns relations from entityID, optionally filtered by type.
func (s *Store) ListOutgoingRelations(ctx context.Context, entityID string, relType RelationType) ([]Relation, error) {
	if relType == "" {
		return s.listRelations(ctx, `
			SELECT id, from_entity_id, to_entity_id, relation_type
			FROM entity_relations WHERE from_entity_id = $1`, entityID)
	}
	return s.listRelations(ctx, `
		SELECT id, from_entity_id, to_entity_id, relation_type
		FROM entity_relations
		WHERE from_entity_id = $1 AND relation_type = $2`, entityID, string(relType))
}

func (s *Store) listRelations(ctx context.Context, query string, args ...any) ([]Relation, error) {
	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list relations: %w", err)
	}
	defer func() { _ = rows.Close() }()

	var out []Relation
	for rows.Next() {
		var r Relation
		var rt string
		if err := rows.Scan(&r.ID, &r.FromEntityID, &r.ToEntityID, &rt); err != nil {
			return nil, err
		}
		r.Type = RelationType(rt)
		out = append(out, r)
	}
	return out, rows.Err()
}

// ListAllRelations returns every relation edge in the ontology graph.
func (s *Store) ListAllRelations(ctx context.Context) ([]Relation, error) {
	return s.listRelations(ctx, `
		SELECT id, from_entity_id, to_entity_id, relation_type
		FROM entity_relations`)
}

// DeleteRelation removes a relation by id.
func (s *Store) DeleteRelation(ctx context.Context, id string) error {
	res, err := s.db.ExecContext(ctx, `DELETE FROM entity_relations WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("delete relation: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return s.bumpSchemaVersion(ctx, bumpMajor)
}

type bumpPart string

const (
	// bumpMinor: additive change (new entity type or relation).
	bumpMinor bumpPart = "minor"
	// bumpMajor: breaking change (schema replaced, entity/relation removed).
	bumpMajor bumpPart = "major"
)

// bumpSchemaVersion auto-increments the global ontology semver on every
// schema mutation (TRS §4.1). The arithmetic runs inside a single UPDATE
// so concurrent admin operations cannot lose increments.
func (s *Store) bumpSchemaVersion(ctx context.Context, part bumpPart) error {
	_, err := s.db.ExecContext(ctx, `
		UPDATE ontology_schema_version SET version = CASE WHEN $1 = 'major'
			THEN (split_part(version, '.', 1)::int + 1) || '.0.0'
			ELSE split_part(version, '.', 1) || '.' ||
			     (split_part(version, '.', 2)::int + 1) || '.0'
		END
		WHERE singleton`, string(part))
	if err != nil {
		return fmt.Errorf("bump schema version (%s): %w", part, err)
	}
	return nil
}

// SchemaVersion returns the current global ontology schema version.
func (s *Store) SchemaVersion(ctx context.Context) (string, error) {
	var v string
	err := s.db.QueryRowContext(ctx,
		`SELECT version FROM ontology_schema_version WHERE singleton`).Scan(&v)
	if err != nil {
		return "", fmt.Errorf("schema version: %w", err)
	}
	return v, nil
}

type scanner interface {
	Scan(dest ...any) error
}

func scanEntityType(row scanner) (EntityType, error) {
	var et EntityType
	var kind string
	var schemaJSON []byte
	err := row.Scan(&et.ID, &et.Name, &kind, &schemaJSON, &et.Version, &et.CreatedAt, &et.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return EntityType{}, ErrNotFound
	}
	if err != nil {
		return EntityType{}, fmt.Errorf("scan entity type: %w", err)
	}
	et.Kind = Kind(kind)
	if len(schemaJSON) > 0 {
		if err := json.Unmarshal(schemaJSON, &et.Schema); err != nil {
			return EntityType{}, fmt.Errorf("unmarshal schema: %w", err)
		}
	}
	return et, nil
}
