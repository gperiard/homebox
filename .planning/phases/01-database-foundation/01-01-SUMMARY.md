---
phase: 01-database-foundation
plan: 01
subsystem: database
tags: [ent, orm, schema, go, maintenance-plans]

# Dependency graph
requires:
  - phase: none
    provides: n/a (first plan)
provides:
  - MaintenancePlan entity schema with all required fields
  - Optional MaintenancePlan relationship on MaintenanceEntry
  - CASCADE delete from Item to MaintenancePlan
  - SetNull delete from MaintenancePlan to MaintenanceEntry (preserves history)
affects: [01-02-migrations, 01-03-repository, api-layer, scheduling-service]

# Tech tracking
tech-stack:
  added: []
  patterns:
    - "Ent schema with owned() helper for CASCADE relationships"
    - "Optional foreign key relationships without explicit field declaration"

key-files:
  created:
    - backend/internal/data/ent/schema/maintenance_plan.go
    - backend/internal/data/ent/maintenanceplan.go
    - backend/internal/data/ent/maintenanceplan_create.go
    - backend/internal/data/ent/maintenanceplan_query.go
    - backend/internal/data/ent/maintenanceplan_update.go
    - backend/internal/data/ent/maintenanceplan_delete.go
  modified:
    - backend/internal/data/ent/schema/maintenance_entry.go
    - backend/internal/data/ent/schema/item.go

key-decisions:
  - "Use SetNull on MaintenancePlan->MaintenanceEntry edge to preserve manual entries when plan deleted"
  - "Let ent auto-generate item_id foreign key instead of explicit field declaration"
  - "MaintenanceEntry.maintenance_plan_id is Optional to support both manual and auto-generated entries"

patterns-established:
  - "Use edge.From().Ref().Required().Unique() for many-to-one without explicit field"
  - "Use entsql.Annotation{OnDelete: entsql.SetNull} to orphan instead of cascade delete"
  - "Use owned() helper in Item edges for CASCADE delete relationships"

# Metrics
duration: 2.6min
completed: 2026-02-01
---

# Phase 01 Plan 01: Database Schema Foundation Summary

**Ent ORM schema for MaintenancePlan with bidirectional Item relationship and optional MaintenanceEntry linkage**

## Performance

- **Duration:** 2 min 38 sec
- **Started:** 2026-02-01T16:38:01Z
- **Completed:** 2026-02-01T16:40:39Z
- **Tasks:** 3
- **Files modified:** 33

## Accomplishments
- Created MaintenancePlan entity with fields: name, description, interval_days, cost, active
- Established required many-to-one relationship from MaintenancePlan to Item with CASCADE delete
- Added optional unique relationship from MaintenanceEntry to MaintenancePlan with SetNull delete
- Generated complete ent ORM code including create, query, update, delete operations
- Backend compiles successfully with new entity

## Task Commits

Each task was committed atomically:

1. **Task 1: Create MaintenancePlan schema** - `1a22f1b` (feat)
2. **Task 2: Update MaintenanceEntry schema** - `5ea54ae` (feat)
3. **Task 3: Update Item schema and generate ent code** - `a648120` (feat)

**Plan metadata:** (not yet committed - will be in final commit)

## Files Created/Modified

**Created:**
- `backend/internal/data/ent/schema/maintenance_plan.go` - MaintenancePlan schema definition
- `backend/internal/data/ent/maintenanceplan.go` - Generated MaintenancePlan entity model
- `backend/internal/data/ent/maintenanceplan_create.go` - Create operations
- `backend/internal/data/ent/maintenanceplan_query.go` - Query operations
- `backend/internal/data/ent/maintenanceplan_update.go` - Update operations
- `backend/internal/data/ent/maintenanceplan_delete.go` - Delete operations
- `backend/internal/data/ent/maintenanceplan/maintenanceplan.go` - Type definitions
- `backend/internal/data/ent/maintenanceplan/where.go` - Query predicates

**Modified:**
- `backend/internal/data/ent/schema/maintenance_entry.go` - Added optional maintenance_plan_id field and edge
- `backend/internal/data/ent/schema/item.go` - Added owned maintenance_plans edge
- `backend/internal/data/ent/maintenanceentry.go` - Updated with plan relationship
- 19+ other generated ent files (mutation, predicate, runtime, etc.)

## Decisions Made

**1. SetNull vs CASCADE for MaintenancePlan->MaintenanceEntry**
- Decision: Use entsql.SetNull instead of CASCADE
- Rationale: When a maintenance plan is deleted, we want to preserve the historical maintenance entries that were created from it. They become orphaned manual entries rather than being deleted.

**2. Auto-generated vs explicit foreign key for item_id**
- Decision: Let ent auto-generate the item_id foreign key field
- Rationale: When using edge.From().Ref().Required().Unique(), ent automatically manages the foreign key. Explicitly declaring it caused "not holding a foreign key" error. This is consistent with ent best practices for owned relationships.

**3. Optional MaintenanceEntry.maintenance_plan_id**
- Decision: Make the relationship optional (no Required() on edge)
- Rationale: Users can create manual maintenance entries without a plan. Only auto-generated entries from a plan have this field populated.

## Deviations from Plan

### Auto-fixed Issues

**1. [Rule 3 - Blocking] Removed explicit item_id field declaration**
- **Found during:** Task 3 (ent code generation)
- **Issue:** ent generation failed with "edge 'item' has a field 'item_id' but it is not holding a foreign key"
- **Fix:** Removed field.UUID("item_id", uuid.UUID{}) from Fields() method and unused uuid import. Let edge.From() auto-generate the foreign key.
- **Files modified:** backend/internal/data/ent/schema/maintenance_plan.go
- **Verification:** ent generation succeeded, backend compiled
- **Committed in:** a648120 (Task 3 commit)

---

**Total deviations:** 1 auto-fixed (blocking issue)
**Impact on plan:** Fix was necessary for ent code generation. This is the correct ent pattern for owned relationships. No scope impact.

## Issues Encountered

**Ent foreign key pattern learning curve:**
- Initial attempt to explicitly declare item_id field like MaintenanceEntry does failed
- Discovered that with owned() edges and required relationships, ent manages the foreign key automatically
- Solution: Use edge.From().Ref().Required().Unique() without explicit field declaration

## User Setup Required

None - no external service configuration required.

## Next Phase Readiness

**Ready for Phase 01 Plan 02 (Database Migrations):**
- MaintenancePlan schema complete and validated
- All relationships properly defined
- Ent code generated successfully
- Backend compiles without errors

**Next steps:**
- Create SQL migrations for both SQLite and PostgreSQL
- Add seed data for testing
- Build repository layer for CRUD operations

**No blockers or concerns.**

---
*Phase: 01-database-foundation*
*Completed: 2026-02-01*
