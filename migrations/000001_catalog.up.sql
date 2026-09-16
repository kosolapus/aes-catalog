-- Slim catalog baseline (AES catalog pivot). No Kafka event_dedup.
CREATE EXTENSION IF NOT EXISTS vector;
CREATE EXTENSION IF NOT EXISTS pgcrypto;

CREATE TABLE IF NOT EXISTS entity_types (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name       TEXT NOT NULL UNIQUE,
    kind       TEXT NOT NULL CHECK (kind IN ('dsl_tool', 'skill', 'routine', 'reflex', 'rule', 'prompt', 'tool', 'openspec')),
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
    relation_type  TEXT NOT NULL CHECK (relation_type IN ('requires', 'composed_of', 'evolves_to', 'contains')),
    UNIQUE (from_entity_id, to_entity_id, relation_type)
);
CREATE INDEX IF NOT EXISTS idx_entity_relations_from ON entity_relations (from_entity_id);
CREATE INDEX IF NOT EXISTS idx_entity_relations_to ON entity_relations (to_entity_id);

CREATE TABLE IF NOT EXISTS ontology_schema_version (
    singleton  BOOLEAN PRIMARY KEY DEFAULT true CHECK (singleton),
    version    TEXT NOT NULL DEFAULT '1.0.0',
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
INSERT INTO ontology_schema_version (singleton, version)
VALUES (true, '1.0.0')
ON CONFLICT DO NOTHING;

CREATE TABLE IF NOT EXISTS artifacts (
    id                UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    type              TEXT NOT NULL CHECK (type IN ('tool', 'skill', 'routine', 'reflex', 'rule', 'prompt', 'package', 'openspec_change')),
    status            TEXT NOT NULL CHECK (status IN ('draft', 'experimental', 'verified', 'approved', 'deprecated', 'rejected', 'in_review', 'archived')),
    risk_level        TEXT NOT NULL DEFAULT 'low' CHECK (risk_level IN ('low', 'medium', 'high')),
    version           TEXT NOT NULL DEFAULT '0.1.0',
    content_hash      TEXT NOT NULL,
    name              TEXT NOT NULL,
    description       TEXT NOT NULL DEFAULT '',
    ontology_refs     TEXT[] NOT NULL DEFAULT '{}',
    parameters_schema JSONB NOT NULL DEFAULT '{}',
    content           JSONB NOT NULL DEFAULT '{}',
    provenance        JSONB NOT NULL DEFAULT '{}',
    metrics           JSONB NOT NULL DEFAULT '{"usage_count":0,"success_rate":0,"avg_latency_ms":0}',
    created_at        TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at        TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_artifacts_status ON artifacts (status);
CREATE INDEX IF NOT EXISTS idx_artifacts_type ON artifacts (type);
CREATE INDEX IF NOT EXISTS idx_artifacts_ontology_refs ON artifacts USING GIN (ontology_refs);
CREATE UNIQUE INDEX IF NOT EXISTS idx_artifacts_name ON artifacts (name);

CREATE TABLE IF NOT EXISTS artifact_versions (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    artifact_id  UUID NOT NULL REFERENCES artifacts (id) ON DELETE CASCADE,
    version      TEXT NOT NULL,
    content_hash TEXT NOT NULL,
    body         JSONB NOT NULL DEFAULT '{}',
    status       TEXT NOT NULL DEFAULT 'draft',
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (artifact_id, version)
);
CREATE INDEX IF NOT EXISTS idx_artifact_versions_artifact ON artifact_versions (artifact_id);

CREATE TABLE IF NOT EXISTS artifact_embeddings (
    artifact_id   UUID PRIMARY KEY REFERENCES artifacts (id) ON DELETE CASCADE,
    embedding     vector(384) NOT NULL,
    model_version TEXT NOT NULL DEFAULT 'dev'
);
CREATE INDEX IF NOT EXISTS idx_artifact_embeddings_ivf
    ON artifact_embeddings USING ivfflat (embedding vector_cosine_ops) WITH (lists = 100);

CREATE TABLE IF NOT EXISTS audit_log (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    actor       TEXT NOT NULL,
    action      TEXT NOT NULL,
    artifact_id UUID,
    details     JSONB NOT NULL DEFAULT '{}',
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_audit_log_artifact ON audit_log (artifact_id);
CREATE INDEX IF NOT EXISTS idx_audit_log_created ON audit_log (created_at DESC);

CREATE TABLE IF NOT EXISTS review_comments (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    artifact_id UUID NOT NULL REFERENCES artifacts (id) ON DELETE CASCADE,
    version     TEXT NOT NULL DEFAULT '',
    actor       TEXT NOT NULL,
    body        TEXT NOT NULL,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_review_comments_artifact ON review_comments (artifact_id);

CREATE TABLE IF NOT EXISTS tool_sources (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name         TEXT NOT NULL UNIQUE,
    slug         TEXT,
    kind         TEXT NOT NULL,
    config       JSONB NOT NULL DEFAULT '{}',
    status       TEXT NOT NULL DEFAULT 'active',
    last_sync_at TIMESTAMPTZ,
    last_error   TEXT NOT NULL DEFAULT '',
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_tool_sources_status ON tool_sources (status);
CREATE INDEX IF NOT EXISTS idx_tool_sources_kind ON tool_sources (kind);
CREATE UNIQUE INDEX IF NOT EXISTS idx_tool_sources_slug ON tool_sources (slug) WHERE slug IS NOT NULL AND slug <> '';

CREATE TABLE IF NOT EXISTS tool_source_tools (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    source_id       UUID NOT NULL REFERENCES tool_sources(id) ON DELETE CASCADE,
    name            TEXT NOT NULL,
    namespaced_name TEXT NOT NULL,
    description     TEXT NOT NULL DEFAULT '',
    input_schema    JSONB NOT NULL DEFAULT '{}',
    synced_at       TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (source_id, name)
);
CREATE INDEX IF NOT EXISTS idx_tool_source_tools_source ON tool_source_tools (source_id);
CREATE INDEX IF NOT EXISTS idx_tool_source_tools_namespaced ON tool_source_tools (namespaced_name);

CREATE TABLE IF NOT EXISTS taxonomy_domains (
    name        TEXT PRIMARY KEY,
    parent      TEXT REFERENCES taxonomy_domains (name) ON DELETE SET NULL,
    description TEXT NOT NULL DEFAULT ''
);
CREATE INDEX IF NOT EXISTS idx_taxonomy_domains_parent ON taxonomy_domains (parent);

INSERT INTO taxonomy_domains (name, parent, description) VALUES
    ('domain.data', NULL, 'Data processing and ETL'),
    ('domain.frontend', NULL, 'Frontend development'),
    ('stack.fetch', 'domain.data', 'Fetch tool stack'),
    ('stack.parse', 'domain.data', 'Parse tool stack'),
    ('stack.react', 'domain.frontend', 'React framework'),
    ('level.junior', NULL, 'Junior skill level'),
    ('level.mid', NULL, 'Mid skill level'),
    ('level.senior', NULL, 'Senior skill level'),
    ('risk.low', NULL, 'Low risk tolerance'),
    ('risk.medium', NULL, 'Medium risk tolerance'),
    ('risk.high', NULL, 'High risk tolerance'),
    ('action.read', NULL, 'Read-only actions'),
    ('action.write', NULL, 'Mutating actions')
ON CONFLICT (name) DO NOTHING;
