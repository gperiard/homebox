# Maintenance Plans Feature Design

**Date:** 2026-01-30
**Issue:** [#172](https://github.com/sysadminsmedia/homebox/issues/172)
**Status:** Approved for Implementation

## Overview

Maintenance Plans enable automated recurring maintenance scheduling for items. When a maintenance entry is marked complete, the system automatically creates the next scheduled maintenance based on a configurable interval, eliminating manual scheduling friction.

## User Stories

- As a user, I want to set up recurring maintenance for my items (e.g., "change air filter every 90 days")
- As a user, when I complete a maintenance task, I want the next occurrence automatically scheduled
- As a user, I want the next maintenance date calculated from when I actually completed the task (rolling schedule)
- As a user, I want to see which maintenance entries were auto-generated vs manually created
- As a user, I want to create manual maintenance entries in addition to maintenance plans
- As a user, I want to set a default cost on a maintenance plan so generated entries have the cost pre-filled
- As a user, I want to create multiple maintenance plans for a single item (e.g., "oil change every 5000 miles" and "tire rotation every 10000 miles")
- As a user, I want to delete a maintenance plan without losing my completed maintenance history

## Goals

- **MVP Scope:** Item-specific maintenance plans with simple interval-based recurrence
- **Future-Proof:** Schema design allows future expansion to template-based plans
- **User-Friendly:** Hybrid interval model (stored as days, displayed with friendly presets)
- **Immediate Feedback:** Next entry created instantly upon completion
- **Flexible Control:** Active/inactive toggle to pause plans without data loss

## Database Schema

### New Entity: MaintenancePlan

```go
type MaintenancePlan struct {
    ent.Schema
}

func (MaintenancePlan) Fields() []ent.Field {
    return []ent.Field{
        field.UUID("item_id", uuid.UUID{}),
        field.String("name").
            MaxLen(255).
            NotEmpty(),
        field.String("description").
            MaxLen(2500).
            Optional(),
        field.Int("interval_days").
            Positive(),
        field.Float("cost").
            Default(0.0),
        field.Bool("active").
            Default(true),
    }
}

func (MaintenancePlan) Edges() []ent.Edge {
    return []ent.Edge{
        edge.From("item", Item.Type).
            Field("item_id").
            Ref("maintenance_plans").
            Required(),
    }
}
```

**Key Points:**
- Multiple plans per item supported (e.g., different maintenance types)
- `interval_days` stored as integer for simple date math
- `cost` field cascades to generated maintenance entries
- `active` flag controls auto-generation (false = paused)
- Includes BaseMixin (id, created_at, updated_at)

### Schema Changes: MaintenanceEntry

Add optional relationship to plan:

```go
field.UUID("maintenance_plan_id", uuid.UUID{}).Optional()

edge.From("maintenance_plan", MaintenancePlan.Type).
    Field("maintenance_plan_id").
    Ref("entries").
    Unique()
```

This links entries back to the plan that generated them.

## Auto-Generation Logic

### Trigger Point

When `MaintenanceEntry.Update()` sets `completedDate` (transition from null/empty to valid date):

1. Check if entry has `maintenance_plan_id`
2. If yes, load the maintenance plan
3. Verify plan.active == true
4. Generate next scheduled entry

### Generation Algorithm

```
next_scheduled_date = completedDate + plan.interval_days

Check for duplicate:
- Query MaintenanceEntry WHERE:
  - item_id = plan.item_id
  - maintenance_plan_id = plan.id
  - completedDate IS NULL
  - scheduledDate BETWEEN (next_scheduled_date - 7 days) AND (next_scheduled_date + 7 days)

If no duplicate found:
  Create MaintenanceEntry:
    - item_id = plan.item_id
    - maintenance_plan_id = plan.id
    - scheduledDate = next_scheduled_date
    - completedDate = null
    - name = plan.name
    - description = plan.description
    - cost = plan.cost
```

### Implementation Location

Service layer: `backend/internal/core/services/service_maintenance_plan.go`

The existing maintenance entry update handler calls this service after successful update.

### Transaction Safety

- Plan creation + first entry creation: single transaction
- Entry update + next entry generation: single transaction
- Rollback on failure ensures data consistency

## API Endpoints

### New Endpoints

```
POST   /api/v1/items/{id}/maintenance/plans
GET    /api/v1/items/{id}/maintenance/plans
GET    /api/v1/items/{id}/maintenance/plans/{planId}
PATCH  /api/v1/items/{id}/maintenance/plans/{planId}
DELETE /api/v1/items/{id}/maintenance/plans/{planId}
```

#### POST Create Plan

**Request:**
```json
{
  "name": "Air Filter Replacement",
  "description": "Replace HVAC air filter",
  "intervalDays": 90,
  "cost": 25.99,
  "active": true,
  "firstScheduledDate": "2026-02-01"
}
```

**Response:** 201 Created
```json
{
  "id": "uuid",
  "itemId": "uuid",
  "name": "Air Filter Replacement",
  "description": "Replace HVAC air filter",
  "intervalDays": 90,
  "cost": 25.99,
  "active": true,
  "createdAt": "2026-01-30T10:00:00Z",
  "updatedAt": "2026-01-30T10:00:00Z"
}
```

Creates both the plan and the first scheduled maintenance entry (with the plan's cost).

#### GET List Plans

**Response:** 200 OK
```json
[
  {
    "id": "uuid",
    "itemId": "uuid",
    "name": "Air Filter Replacement",
    "description": "Replace HVAC air filter",
    "intervalDays": 90,
    "cost": 25.99,
    "active": true,
    "createdAt": "2026-01-30T10:00:00Z",
    "updatedAt": "2026-01-30T10:00:00Z"
  }
]
```

#### GET Retrieve Single Plan

**Response:** 200 OK (same as POST response) or 404 Not Found

#### PATCH Update Plan

**Request:**
```json
{
  "name": "Air Filter Change",
  "intervalDays": 120,
  "cost": 29.99,
  "active": false
}
```

**Response:** 200 OK (updated plan)

**Behavior:**
- Updating `intervalDays` or `cost` does NOT affect existing scheduled entries
- New values apply to future generated entries only
- Toggling `active` to false stops future auto-generation

#### DELETE Delete Plan

**Response:** 204 No Content

**Behavior:**
- Deletes the plan only
- Sets `maintenance_plan_id` to null on all associated entries (orphans them)
- Does NOT delete any maintenance entries (both completed and scheduled entries are preserved)
- Previously completed maintenances remain in history as regular entries

### Modified Endpoint

```
PATCH /api/v1/maintenance/entries/{id}
```

After successful update, if `completedDate` was set, call `MaintenancePlanService.TryGenerateNext(entry)`.

## Frontend Implementation

### New Components

1. **MaintenancePlanCard.vue** - Display plan summary
   - Plan name, interval display, active status
   - Cost display (if set)
   - Toggle switch for active/inactive
   - Edit and Delete actions
   - "Next scheduled" date badge

2. **MaintenancePlanModal.vue** - Create/edit dialog
   - Form: name, description, interval, cost, active
   - Interval dropdown with presets:
     - Weekly (7 days)
     - Monthly (30 days)
     - Quarterly (90 days)
     - Semi-Annual (180 days)
     - Annual (365 days)
     - Custom (number input)
   - Cost input field (currency, optional)
   - First scheduled date picker (create only)

### UI Integration

Location: `/item/{id}/index/maintenance.vue`

Layout:
```
┌─────────────────────────────────────┐
│ Maintenance Plans                   │
│   + Add Maintenance Plan            │
│ ┌─────────────────────────────────┐ │
│ │ 🔄 Air Filter Change            │ │
│ │ Every 90 days • $25.99 • Active │ │
│ │ Next: Feb 15, 2026              │ │
│ │ [Edit] [Delete]                 │ │
│ └─────────────────────────────────┘ │
│ ┌─────────────────────────────────┐ │
│ │ 🔄 Belt Inspection              │ │
│ │ Every 365 days • Active         │ │
│ │ Next: Jan 30, 2027              │ │
│ │ [Edit] [Delete]                 │ │
│ └─────────────────────────────────┘ │
├─────────────────────────────────────┤
│ Maintenance History                 │
│   + Schedule Manual Maintenance     │
│   [Entry list - both plan-generated │
│    and manual entries combined]     │
└─────────────────────────────────────┘
```

**Key Points:**
- Multiple maintenance plans displayed in a list
- Manual maintenance entries coexist with plan-generated entries in history
- Plan-generated entries show plan badge/icon for identification
- Deleting a plan preserves all historical entries (completed and scheduled)

### Visual Indicators

- Plan-generated entries show 🔄 icon badge
- Subtle background color/border for plan entries
- Inactive plans show "Paused" badge with muted styling

### API Integration

```typescript
// Fetch all plans for item on page load
const { data: plans } = await api.items.maintenancePlans.getAll(itemId);

// Create plan
await api.items.maintenancePlans.create(itemId, planData);

// Toggle active
await api.items.maintenancePlans.update(itemId, planId, { active: !plan.active });

// Delete plan (entries preserved)
await api.items.maintenancePlans.delete(itemId, planId);

// WebSocket: listen for 'maintenance.plan.mutation' events
```

## Error Handling

### Edge Cases

1. **Plan exists, item deleted** - Cascade delete all maintenance plans for item
2. **Multiple rapid completions** - Duplicate prevention check (±7 day window) per plan
3. **Completing future entries** - Allow, generate next from actual completion date
4. **Manual entries mixed with plan entries** - Both coexist, manual entries don't trigger generation
5. **Interval/cost update** - Existing entries unchanged, new values for future generations only
6. **Inactive plan completion** - Existing entry can be completed, but won't generate next
7. **Plan deletion** - Plan removed, all associated entries orphaned (maintenance_plan_id set to null), entries preserved in history
8. **Multiple plans per item** - Each plan operates independently, generates its own entry chain

### HTTP Error Codes

- `400 Bad Request` - Invalid interval (must be > 0) or invalid cost (must be >= 0)
- `404 Not Found` - Item or plan doesn't exist
- `422 Unprocessable Entity` - Validation errors
- `500 Internal Server Error` - Database/generation failures

### Logging

- INFO: Plan CRUD operations
- DEBUG: Auto-generated entries (include plan_id, next_date)
- ERROR: Generation failures with full context

## Database Migration

### SQLite Migration

```sql
-- Add maintenance_plans table
CREATE TABLE maintenance_plans (
    id TEXT PRIMARY KEY,
    item_id TEXT NOT NULL,
    name TEXT NOT NULL,
    description TEXT,
    interval_days INTEGER NOT NULL CHECK(interval_days > 0),
    cost REAL NOT NULL DEFAULT 0.0,
    active INTEGER NOT NULL DEFAULT 1,
    created_at DATETIME NOT NULL,
    updated_at DATETIME NOT NULL,
    FOREIGN KEY (item_id) REFERENCES items(id) ON DELETE CASCADE
);

-- Index for efficient lookup of plans by item
CREATE INDEX idx_maintenance_plans_item_id ON maintenance_plans(item_id);

-- Add maintenance_plan_id to maintenance_entries
ALTER TABLE maintenance_entries
ADD COLUMN maintenance_plan_id TEXT REFERENCES maintenance_plans(id) ON DELETE SET NULL;

-- Index for performance
CREATE INDEX idx_maintenance_entries_plan_id ON maintenance_entries(maintenance_plan_id);
CREATE INDEX idx_maintenance_entries_scheduled_lookup ON maintenance_entries(item_id, maintenance_plan_id, scheduled_date)
WHERE date IS NULL OR date = '';
```

### PostgreSQL Migration

```sql
-- Add maintenance_plans table
CREATE TABLE maintenance_plans (
    id UUID PRIMARY KEY,
    item_id UUID NOT NULL,
    name VARCHAR(255) NOT NULL,
    description VARCHAR(2500),
    interval_days INTEGER NOT NULL CHECK(interval_days > 0),
    cost DOUBLE PRECISION NOT NULL DEFAULT 0.0,
    active BOOLEAN NOT NULL DEFAULT true,
    created_at TIMESTAMPTZ NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL,
    FOREIGN KEY (item_id) REFERENCES items(id) ON DELETE CASCADE
);

-- Index for efficient lookup of plans by item
CREATE INDEX idx_maintenance_plans_item_id ON maintenance_plans(item_id);

-- Add maintenance_plan_id to maintenance_entries
ALTER TABLE maintenance_entries
ADD COLUMN maintenance_plan_id UUID REFERENCES maintenance_plans(id) ON DELETE SET NULL;

-- Index for performance
CREATE INDEX idx_maintenance_entries_plan_id ON maintenance_entries(maintenance_plan_id);
CREATE INDEX idx_maintenance_entries_scheduled_lookup ON maintenance_entries(item_id, maintenance_plan_id, scheduled_date)
WHERE completed_date IS NULL;
```

## Testing Strategy

### Backend Tests

- Unit tests for generation logic (duplicate prevention, date calculation)
- Integration tests for API endpoints
- Repository tests for plan CRUD operations
- Transaction rollback scenarios

### Frontend Tests

- Component tests for MaintenancePlanCard and Modal
- API client tests for plan endpoints
- E2E test: Create plan → Complete entry → Verify next entry created

### Manual Testing Checklist

- [ ] Create plan for item with cost
- [ ] Verify first entry created automatically with plan's cost
- [ ] Complete first entry, verify next entry generated with plan's cost
- [ ] Toggle plan inactive, complete entry, verify no generation
- [ ] Toggle plan active again, complete entry, verify generation resumes
- [ ] Update plan interval, verify next generation uses new interval
- [ ] Update plan cost, verify next generation uses new cost
- [ ] Delete plan, verify all entries remain (both completed and scheduled)
- [ ] Verify deleted plan's entries show as regular entries (orphaned)
- [ ] Create multiple plans for same item
- [ ] Verify each plan generates its own entries independently
- [ ] Create manual entry, complete it, verify no auto-generation
- [ ] Complete multiple historical entries rapidly, verify only one next entry per plan

## Future Enhancements

Not in MVP, but schema supports:

- Template-based plans (apply same plan to multiple items)
- Advanced intervals (calendar-aware: "first Monday of month")
- Notification/reminder system for upcoming maintenance
- Maintenance plan statistics and history tracking
- Bulk plan operations (apply to all items with tag)
- Cost tracking reports across all maintenance

## Implementation Checklist

- [ ] Create ent schema for MaintenancePlan
- [ ] Update MaintenanceEntry schema
- [ ] Generate ent code
- [ ] Create database migrations (SQLite + PostgreSQL)
- [ ] Implement repository layer
- [ ] Implement service layer (generation logic)
- [ ] Create API handlers
- [ ] Generate Swagger docs
- [ ] Generate TypeScript types
- [ ] Implement frontend components
- [ ] Update item maintenance page
- [ ] Add i18n translations
- [ ] Write backend tests
- [ ] Write frontend tests
- [ ] Write E2E tests
- [ ] Manual testing
- [ ] Documentation update
