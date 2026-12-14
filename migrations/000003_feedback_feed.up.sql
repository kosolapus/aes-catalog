-- The babysitter feed orders comments and ratings by time.
CREATE INDEX IF NOT EXISTS idx_review_comments_created ON review_comments (created_at DESC);
CREATE INDEX IF NOT EXISTS idx_artifact_ratings_updated ON artifact_ratings (updated_at DESC);
