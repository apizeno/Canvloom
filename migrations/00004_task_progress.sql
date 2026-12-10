-- +goose Up
-- Phase 3: add task kind, progress, and output_asset_id for persistent async tasks

ALTER TABLE tasks ADD COLUMN kind TEXT NOT NULL DEFAULT 'video';
ALTER TABLE tasks ADD COLUMN progress INTEGER NOT NULL DEFAULT 0;
ALTER TABLE tasks ADD COLUMN output_asset_id TEXT NOT NULL DEFAULT '';

-- +goose Down
-- SQLite does not support DROP COLUMN in all versions; no-op down migration.
