-- Registry cut (OpenSpec 2026-12-14-project-manifest-registry):
-- three-state lifecycle, content-addressed revisions, package releases.

-- 1. Lifecycle: draft | published | deprecated.
ALTER TABLE artifacts DROP CONSTRAINT IF EXISTS artifacts_status_check;
ALTER TABLE artifacts ADD COLUMN IF NOT EXISTS published_hash TEXT NOT NULL DEFAULT '';

UPDATE artifacts SET status = 'published' WHERE status = 'approved';
UPDATE artifacts SET status = 'draft' WHERE status IN ('experimental', 'verified', 'in_review');
UPDATE artifacts SET status = 'deprecated' WHERE status IN ('rejected', 'archived');
UPDATE artifacts SET published_hash = content_hash WHERE status = 'published' AND published_hash = '';

ALTER TABLE artifacts ADD CONSTRAINT artifacts_status_check
    CHECK (status IN ('draft', 'published', 'deprecated'));

-- 2. Revisions: artifact_versions keeps the body of every revision, keyed by
-- content hash. `version` stays as a display label.
ALTER TABLE artifact_versions ADD COLUMN IF NOT EXISTS parent_hash TEXT NOT NULL DEFAULT '';
ALTER TABLE artifact_versions ADD COLUMN IF NOT EXISTS author TEXT NOT NULL DEFAULT '';

-- Older rows never stored a body; the current revision can be recovered.
UPDATE artifact_versions v SET body = a.content
FROM artifacts a
WHERE v.artifact_id = a.id AND v.content_hash = a.content_hash AND v.body = '{}'::jsonb;

-- Same content twice is one revision: keep the earliest row.
DELETE FROM artifact_versions v
USING artifact_versions w
WHERE v.artifact_id = w.artifact_id AND v.content_hash = w.content_hash
  AND (v.created_at, v.id::text) > (w.created_at, w.id::text);

CREATE UNIQUE INDEX IF NOT EXISTS idx_artifact_versions_hash
    ON artifact_versions (artifact_id, content_hash);
ALTER TABLE artifact_versions DROP COLUMN IF EXISTS status;

-- 3. Package releases: immutable, flattened, revision-pinned.
CREATE TABLE IF NOT EXISTS package_releases (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    package_id  UUID NOT NULL REFERENCES artifacts (id) ON DELETE RESTRICT,
    version     TEXT NOT NULL,
    digest      TEXT NOT NULL,
    atoms       JSONB NOT NULL DEFAULT '[]',
    includes    JSONB NOT NULL DEFAULT '[]',
    notes       TEXT NOT NULL DEFAULT '',
    actor       TEXT NOT NULL DEFAULT '',
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (package_id, version)
);
CREATE INDEX IF NOT EXISTS idx_package_releases_package ON package_releases (package_id, created_at DESC);
