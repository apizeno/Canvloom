-- +goose Up
CREATE TABLE IF NOT EXISTS motion_knowledge_candidates (
    id TEXT PRIMARY KEY,
    kind TEXT NOT NULL,
    title TEXT NOT NULL,
    summary TEXT NOT NULL DEFAULT '',
    content TEXT NOT NULL,
    source_url TEXT NOT NULL DEFAULT '',
    source_license TEXT NOT NULL DEFAULT '',
    extraction_method TEXT NOT NULL DEFAULT '',
    status TEXT NOT NULL DEFAULT 'pending',
    version INTEGER NOT NULL DEFAULT 1,
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL,
    reviewed_at TEXT NOT NULL DEFAULT '',
    CHECK (kind IN ('knowledge', 'skill', 'primitive', 'case')),
    CHECK (status IN ('pending', 'approved', 'rejected', 'disabled'))
);
CREATE INDEX IF NOT EXISTS idx_motion_knowledge_candidates_status ON motion_knowledge_candidates(status, updated_at DESC);

-- +goose Down
DROP TABLE IF EXISTS motion_knowledge_candidates;
