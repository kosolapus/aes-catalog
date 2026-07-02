-- Ontology & Schema Registry tables (E01).
CREATE TABLE IF NOT EXISTS entity_types (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name       TEXT NOT NULL UNIQUE,
    kind       TEXT NOT NULL CHECK (kind IN ('dsl_tool', 'skill', 'routine', 'reflex')),
    schema     JSONB NOT NULL DEFAULT '{}',
    version    TEXT NOT NULL DEFAULT '0.1.0',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_entity_types_kind ON entity_types (kind);

CREATE TABLE IF NOT EXISTS entity_relations (
    id             UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    from_entity_id UUID NOT NULL REFERENCES entity_types (id) ON DELETE CASCADE,
    to_entity_id   UUID NOT NULL REFERENCES entity_types (id) ON DELETE CASCADE,
    relation_type  TEXT NOT NULL CHECK (relation_type IN ('requires', 'composed_of', 'evolves_to')),
    UNIQUE (from_entity_id, to_entity_id, relation_type)
);

CREATE INDEX IF NOT EXISTS idx_entity_relations_from ON entity_relations (from_entity_id);
CREATE INDEX IF NOT EXISTS idx_entity_relations_to ON entity_relations (to_entity_id);

-- Single-row table tracking the global ontology schema version (semver).
CREATE TABLE IF NOT EXISTS ontology_schema_version (
    singleton  BOOLEAN PRIMARY KEY DEFAULT true CHECK (singleton),
    version    TEXT NOT NULL DEFAULT '1.0.0',
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

INSERT INTO ontology_schema_version (singleton, version)
VALUES (true, '1.0.0')
ON CONFLICT DO NOTHING;
