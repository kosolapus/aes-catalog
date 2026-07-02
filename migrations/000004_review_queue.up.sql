-- Human review queue (E06-F04).
CREATE TABLE IF NOT EXISTS review_queue (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    artifact_id UUID NOT NULL,
    artifact_name TEXT NOT NULL DEFAULT '',
    risk_level  TEXT NOT NULL DEFAULT 'high',
    status      TEXT NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'in_review', 'done')),
    card        JSONB NOT NULL DEFAULT '{}',
    verdict     TEXT CHECK (verdict IN ('approve', 'reject', 'edit')),
    reviewer_id TEXT,
    comment     TEXT NOT NULL DEFAULT '',
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    decided_at  TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS idx_review_queue_pending
    ON review_queue (created_at) WHERE status = 'pending';
CREATE INDEX IF NOT EXISTS idx_review_queue_artifact ON review_queue (artifact_id);
