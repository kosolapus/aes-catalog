-- Feedback is about a concrete revision (or a package release), not about
-- whatever the artifact row holds when someone reads it.
ALTER TABLE review_comments ADD COLUMN IF NOT EXISTS revision TEXT NOT NULL DEFAULT '';
ALTER TABLE artifact_ratings ADD COLUMN IF NOT EXISTS revision TEXT NOT NULL DEFAULT '';

-- Comments carried the version label they were written against; map it to
-- the revision that had that label.
UPDATE review_comments c
SET revision = COALESCE((
    SELECT v.content_hash FROM artifact_versions v
    WHERE v.artifact_id = c.artifact_id AND v.version = c.version
    ORDER BY v.created_at DESC LIMIT 1), '')
WHERE c.revision = '' AND c.version <> '';
