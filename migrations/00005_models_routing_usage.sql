-- +goose Up
-- Phase 4: model priority & pricing for AUTO routing + usage/cost audit log

ALTER TABLE models ADD COLUMN priority INTEGER NOT NULL DEFAULT 100;
ALTER TABLE models ADD COLUMN price_input_per_1m REAL NOT NULL DEFAULT 0;
ALTER TABLE models ADD COLUMN price_output_per_1m REAL NOT NULL DEFAULT 0;

CREATE TABLE IF NOT EXISTS usage_records (
    id TEXT PRIMARY KEY,
    project_id TEXT NOT NULL DEFAULT '',
    node_id TEXT NOT NULL DEFAULT '',
    provider_id TEXT NOT NULL DEFAULT '',
    channel_id TEXT NOT NULL DEFAULT '',
    model_id TEXT NOT NULL DEFAULT '',
    modality TEXT NOT NULL DEFAULT 'text',
    route_mode TEXT NOT NULL DEFAULT 'manual',
    status TEXT NOT NULL DEFAULT 'succeeded',
    duration_ms INTEGER NOT NULL DEFAULT 0,
    prompt_tokens INTEGER NOT NULL DEFAULT 0,
    completion_tokens INTEGER NOT NULL DEFAULT 0,
    total_tokens INTEGER NOT NULL DEFAULT 0,
    billing_mode TEXT NOT NULL DEFAULT 'unknown',
    estimated_cost_usd REAL NOT NULL DEFAULT 0,
    currency TEXT NOT NULL DEFAULT 'USD',
    created_at TEXT NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_usage_records_created_at ON usage_records(created_at DESC);

-- +goose Down
DROP TABLE IF EXISTS usage_records;
