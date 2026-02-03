-- +goose Up
-- Add maintenance_plans table for recurring maintenance scheduling
CREATE TABLE maintenance_plans (
    id UUID PRIMARY KEY,
    item_maintenance_plans UUID NOT NULL,
    name VARCHAR(255) NOT NULL,
    description VARCHAR(2500),
    interval_days INTEGER NOT NULL CHECK(interval_days > 0),
    cost DOUBLE PRECISION NOT NULL DEFAULT 0.0,
    active BOOLEAN NOT NULL DEFAULT true,
    created_at TIMESTAMPTZ NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL,
    FOREIGN KEY (item_maintenance_plans) REFERENCES items(id) ON DELETE CASCADE
);

-- Index for efficient lookup of plans by item
CREATE INDEX idx_maintenance_plans_item_id ON maintenance_plans(item_maintenance_plans);

-- Add maintenance_plan_id to maintenance_entries (nullable for manual entries)
ALTER TABLE maintenance_entries
ADD COLUMN maintenance_plan_id UUID REFERENCES maintenance_plans(id) ON DELETE SET NULL;

-- Index for plan-based queries
CREATE INDEX idx_maintenance_entries_plan_id ON maintenance_entries(maintenance_plan_id);
