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
- As a user, I want to pause and resume maintenance plans without deleting them
- As a user, I want to see which maintenance entries were auto-generated vs manually created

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
        field.Bool("active").
            Default(true),
    }
}

func (MaintenancePlan) Edges() []ent.Edge {
    return []ent.Edge{
        edge.From("item", Item.Type).
            Field("item_id").
            Ref("maintenance_plan").
            Required().
            Unique(),
    }
}
```

**Key Points:**
- One plan per item (enforced by unique edge)
- `interval_days` stored as integer for simple date math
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
    - cost = 0.0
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
POST   /api/v1/items/{id}/maintenance/plan
GET    /api/v1/items/{id}/maintenance/plan
PATCH  /api/v1/items/{id}/maintenance/plan
DELETE /api/v1/items/{id}/maintenance/plan
```

#### POST Create Plan

**Request:**
```json
{
  "name": "Air Filter Replacement",
  "description": "Replace HVAC air filter",
  "intervalDays": 90,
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
  "active": true,
  "createdAt": "2026-01-30T10:00:00Z",
  "updatedAt": "2026-01-30T10:00:00Z"
}
```

Creates both the plan and the first scheduled maintenance entry.

#### GET Retrieve Plan

**Response:** 200 OK (same as POST response) or 404 Not Found

#### PATCH Update Plan

**Request:**
```json
{
  "name": "Air Filter Change",
  "intervalDays": 120,
  "active": false
}
```

**Response:** 200 OK (updated plan)

**Behavior:**
- Updating `intervalDays` does NOT affect existing scheduled entries
- New interval applies to future generations only
- Toggling `active` to false stops future auto-generation

#### DELETE Delete Plan

**Response:** 204 No Content

**Behavior:**
- Deletes the plan
- Sets `maintenance_plan_id` to null on all associated entries (orphan them)
- Does NOT delete maintenance entries

### Modified Endpoint

```
PATCH /api/v1/maintenance/entries/{id}
```

After successful update, if `completedDate` was set, call `MaintenancePlanService.TryGenerateNext(entry)`.

## Frontend Implementation

### New Components

1. **MaintenancePlanCard.vue** - Display plan summary
   - Plan name, interval display, active status
   - Toggle switch for active/inactive
   - Edit and Delete actions
   - "Next scheduled" date badge

2. **MaintenancePlanModal.vue** - Create/edit dialog
   - Form: name, description, interval, active
   - Interval dropdown with presets:
     - Weekly (7 days)
     - Monthly (30 days)
     - Quarterly (90 days)
     - Semi-Annual (180 days)
     - Annual (365 days)
     - Custom (number input)
   - First scheduled date picker (create only)

### UI Integration

Location: `/item/{id}/index/maintenance.vue`

Layout:
```
┌─────────────────────────────────────┐
│ Maintenance Plan (if exists)        │
│   🔄 Air Filter Change              │
│   Every 90 days • Active            │
│   Next: Feb 15, 2026                │
│   [Edit] [Delete]                   │
├─────────────────────────────────────┤
│ Maintenance History                 │
│   + Schedule Maintenance            │
│   [Entry list...]                   │
└─────────────────────────────────────┘
```

### Visual Indicators

- Plan-generated entries show 🔄 icon badge
- Subtle background color/border for plan entries
- Inactive plans show "Paused" badge with muted styling

### API Integration

```typescript
// Fetch plan on page load
const { data: plan } = await api.items.maintenancePlan.get(itemId);

// Create plan
await api.items.maintenancePlan.create(itemId, planData);

// Toggle active
await api.items.maintenancePlan.update(itemId, { active: !plan.active });

// WebSocket: listen for 'maintenance.plan.mutation' events
```

## Error Handling

### Edge Cases

1. **Plan exists, item deleted** - Cascade delete maintenance plan
2. **Multiple rapid completions** - Duplicate prevention check (±7 day window)
3. **Completing future entries** - Allow, generate next from actual completion date
4. **Manual entries mixed with plan entries** - Both coexist, manual entries don't trigger generation
5. **Interval update** - Existing entries unchanged, new interval for future generations
6. **Inactive plan completion** - Existing entry can be completed, but won't generate next

### HTTP Error Codes

- `400 Bad Request` - Invalid interval (must be > 0)
- `404 Not Found` - Item or plan doesn't exist
- `409 Conflict` - Plan already exists for item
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
    active INTEGER NOT NULL DEFAULT 1,
    created_at DATETIME NOT NULL,
    updated_at DATETIME NOT NULL,
    FOREIGN KEY (item_id) REFERENCES items(id) ON DELETE CASCADE,
    UNIQUE(item_id)
);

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
    active BOOLEAN NOT NULL DEFAULT true,
    created_at TIMESTAMPTZ NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL,
    FOREIGN KEY (item_id) REFERENCES items(id) ON DELETE CASCADE,
    UNIQUE(item_id)
);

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

- [ ] Create plan for item
- [ ] Verify first entry created automatically
- [ ] Complete first entry, verify next entry generated
- [ ] Toggle plan inactive, complete entry, verify no generation
- [ ] Toggle plan active again, complete entry, verify generation resumes
- [ ] Update plan interval, verify next generation uses new interval
- [ ] Delete plan, verify entries remain but orphaned
- [ ] Create manual entry, complete it, verify no auto-generation
- [ ] Complete multiple historical entries rapidly, verify only one next entry

## Future Enhancements

Not in MVP, but schema supports:

- Template-based plans (apply same plan to multiple items)
- Multiple plans per item (different maintenance types)
- Advanced intervals (calendar-aware: "first Monday of month")
- Notification/reminder system for upcoming maintenance
- Maintenance plan statistics and history tracking
- Bulk plan operations (apply to all items with tag)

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
