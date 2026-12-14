-- Feedback on catalog atoms: one rating per actor (upserted), free-form
-- comments reuse review_comments. Ratings are 1..5 stars.
CREATE TABLE IF NOT EXISTS artifact_ratings (
    artifact_id UUID NOT NULL REFERENCES artifacts (id) ON DELETE CASCADE,
    actor       TEXT NOT NULL,
    score       SMALLINT NOT NULL CHECK (score BETWEEN 1 AND 5),
    note        TEXT NOT NULL DEFAULT '',
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (artifact_id, actor)
);
CREATE INDEX IF NOT EXISTS idx_artifact_ratings_artifact ON artifact_ratings (artifact_id);
