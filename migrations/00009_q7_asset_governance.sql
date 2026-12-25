-- +goose Up
-- Q7 M1: Extend existing asset_refs for transactional multi-owner reference protection
-- (projects, canvas nodes, motion runs/revisions, subjects) with ON DELETE RESTRICT on assets,
-- and add 1:1 asset_governance metadata decoupled from file storage.

PRAGMA foreign_keys = OFF;

CREATE TABLE IF NOT EXISTS asset_refs_v2 (
    id TEXT PRIMARY KEY,
    asset_id TEXT NOT NULL,
    project_id TEXT NULL,
    node_id TEXT NOT NULL DEFAULT '',
    ref_type TEXT NOT NULL DEFAULT 'project_node',
    owner_id TEXT NOT NULL DEFAULT '',
    usage_class TEXT NOT NULL DEFAULT 'production_asset',
    created_at TEXT NOT NULL,
    FOREIGN KEY (asset_id) REFERENCES assets(id) ON DELETE RESTRICT,
    FOREIGN KEY (project_id) REFERENCES projects(id) ON DELETE CASCADE
);

INSERT INTO asset_refs_v2 (id, asset_id, project_id, node_id, ref_type, owner_id, usage_class, created_at)
SELECT id, asset_id, CASE WHEN project_id = '' THEN NULL ELSE project_id END, node_id, 'project_node', COALESCE(project_id, ''), 'production_asset', created_at
FROM asset_refs;

DROP TABLE asset_refs;
ALTER TABLE asset_refs_v2 RENAME TO asset_refs;

CREATE INDEX IF NOT EXISTS idx_asset_refs_asset_id ON asset_refs(asset_id);
CREATE INDEX IF NOT EXISTS idx_asset_refs_project_id ON asset_refs(project_id);
CREATE INDEX IF NOT EXISTS idx_asset_refs_owner ON asset_refs(ref_type, owner_id);

CREATE TABLE IF NOT EXISTS asset_governance (
    asset_id TEXT PRIMARY KEY,
    origin_kind TEXT NOT NULL DEFAULT 'user_upload',
    usage_class TEXT NOT NULL DEFAULT 'production_asset',
    license TEXT NOT NULL DEFAULT 'unknown',
    has_alpha INTEGER NOT NULL DEFAULT 0,
    pixel_count INTEGER NOT NULL DEFAULT 0,
    verified INTEGER NOT NULL DEFAULT 0,
    provenance_json TEXT NOT NULL DEFAULT '{}',
    updated_at TEXT NOT NULL,
    FOREIGN KEY (asset_id) REFERENCES assets(id) ON DELETE CASCADE
);

PRAGMA foreign_keys = ON;

-- +goose Down
DROP TABLE IF EXISTS asset_governance;
