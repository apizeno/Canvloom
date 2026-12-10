-- +goose Up
-- Phase 2: asset reference tracking for safe non-destructive deletion

CREATE TABLE IF NOT EXISTS asset_refs (
    id TEXT PRIMARY KEY,
    asset_id TEXT NOT NULL,
    project_id TEXT NOT NULL,
    node_id TEXT NOT NULL DEFAULT '',
    created_at TEXT NOT NULL,
    FOREIGN KEY (asset_id) REFERENCES assets(id) ON DELETE CASCADE,
    FOREIGN KEY (project_id) REFERENCES projects(id) ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_asset_refs_asset_id ON asset_refs(asset_id);
CREATE INDEX IF NOT EXISTS idx_asset_refs_project_id ON asset_refs(project_id);

-- +goose Down
DROP TABLE IF EXISTS asset_refs;
