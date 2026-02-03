-- +goose Up
-- Add maintenance_plans table for recurring maintenance scheduling
CREATE TABLE maintenance_plans (
    id TEXT PRIMARY KEY,
    item_maintenance_plans TEXT NOT NULL,
    name TEXT NOT NULL,
    description TEXT,
    interval_days INTEGER NOT NULL CHECK(interval_days > 0),
    cost REAL NOT NULL DEFAULT 0.0,
    active INTEGER NOT NULL DEFAULT 1,
    created_at DATETIME NOT NULL,
    updated_at DATETIME NOT NULL,
    FOREIGN KEY (item_maintenance_plans) REFERENCES items(id) ON DELETE CASCADE
);

-- Index for efficient lookup of plans by item
CREATE INDEX idx_maintenance_plans_item_id ON maintenance_plans(item_maintenance_plans);

-- Add maintenance_plan_id to maintenance_entries (nullable for manual entries)
ALTER TABLE maintenance_entries
ADD COLUMN maintenance_plan_id TEXT REFERENCES maintenance_plans(id) ON DELETE SET NULL;

-- Index for plan-based queries
CREATE INDEX idx_maintenance_entries_plan_id ON maintenance_entries(maintenance_plan_id);
