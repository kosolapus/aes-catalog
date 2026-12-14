DROP TABLE IF EXISTS package_releases;
DROP INDEX IF EXISTS idx_artifact_versions_hash;
ALTER TABLE artifact_versions ADD COLUMN IF NOT EXISTS status TEXT NOT NULL DEFAULT 'draft';
ALTER TABLE artifact_versions DROP COLUMN IF EXISTS author;
ALTER TABLE artifact_versions DROP COLUMN IF EXISTS parent_hash;
ALTER TABLE artifacts DROP CONSTRAINT IF EXISTS artifacts_status_check;
UPDATE artifacts SET status = 'approved' WHERE status = 'published';
ALTER TABLE artifacts DROP COLUMN IF EXISTS published_hash;
ALTER TABLE artifacts ADD CONSTRAINT artifacts_status_check
    CHECK (status IN ('draft', 'experimental', 'verified', 'approved', 'deprecated', 'rejected', 'in_review', 'archived'));
