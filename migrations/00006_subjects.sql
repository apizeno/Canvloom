-- +goose Up
CREATE TABLE IF NOT EXISTS subjects (
    id TEXT PRIMARY KEY,
    name TEXT NOT NULL,
    kind TEXT NOT NULL DEFAULT 'character',
    description TEXT NOT NULL DEFAULT '',
    asset_id TEXT NOT NULL DEFAULT '',
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_subjects_updated_at ON subjects(updated_at DESC);

-- +goose Down
DROP TABLE IF EXISTS subjects;
