-- +goose Up
ALTER TABLE motion_knowledge_candidates ADD COLUMN tags TEXT NOT NULL DEFAULT '[]';
ALTER TABLE motion_knowledge_candidates ADD COLUMN language TEXT NOT NULL DEFAULT '';
ALTER TABLE motion_knowledge_candidates ADD COLUMN topic TEXT NOT NULL DEFAULT 'external-knowledge';
ALTER TABLE motion_knowledge_candidates ADD COLUMN applicable_tasks TEXT NOT NULL DEFAULT '[]';
ALTER TABLE motion_knowledge_candidates ADD COLUMN applicable_styles TEXT NOT NULL DEFAULT '[]';

-- +goose Down
ALTER TABLE motion_knowledge_candidates DROP COLUMN applicable_styles;
ALTER TABLE motion_knowledge_candidates DROP COLUMN applicable_tasks;
ALTER TABLE motion_knowledge_candidates DROP COLUMN topic;
ALTER TABLE motion_knowledge_candidates DROP COLUMN language;
ALTER TABLE motion_knowledge_candidates DROP COLUMN tags;
