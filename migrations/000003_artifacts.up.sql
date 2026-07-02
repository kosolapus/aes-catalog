-- Execution Repository tables (E02, ADR-005, ADR-008).
CREATE TABLE IF NOT EXISTS artifacts (
    id                UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    type              TEXT NOT NULL CHECK (type IN ('skill', 'routine', 'reflex')),
    status            TEXT NOT NULL CHECK (status IN ('draft', 'experimental', 'verified', 'approved', 'deprecated', 'rejected')),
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
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (artifact_id, version)
);

CREATE INDEX IF NOT EXISTS idx_artifact_versions_artifact ON artifact_versions (artifact_id);

-- Embeddings use a fixed dimension; 384 fits sentence-transformers MiniLM,
-- adjust via new migration when the embedding model changes.
CREATE TABLE IF NOT EXISTS artifact_embeddings (
    artifact_id   UUID PRIMARY KEY REFERENCES artifacts (id) ON DELETE CASCADE,
    embedding     vector(384) NOT NULL,
    model_version TEXT NOT NULL DEFAULT 'dev'
);

CREATE INDEX IF NOT EXISTS idx_artifact_embeddings_ivf
    ON artifact_embeddings USING ivfflat (embedding vector_cosine_ops) WITH (lists = 100);
