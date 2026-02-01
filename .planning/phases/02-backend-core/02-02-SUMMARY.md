---
phase: 02-backend-core
plan: 02
subsystem: api
tags: [go, service-layer, transactions, auto-generation, business-logic]

# Dependency graph
requires:
  - phase: 01-database-foundation
    provides: MaintenancePlan and MaintenanceEntry ent schemas
  - phase: 02-01
    provides: MaintenancePlanRepository with CRUD operations
provides:
  - MaintenancePlanService with transaction-safe auto-generation
  - CreateWithFirstEntry for atomic plan+entry creation
  - TryGenerateNext for automatic maintenance scheduling
  - Rolling schedule calculation from completion dates
  - Duplicate prevention with ±7 day window
affects: [02-03-handlers, 02-04-entry-completion, frontend-integration]

# Tech tracking
tech-stack:
  added: []
  patterns: [defer-rollback transaction pattern, service layer with repository injection, auto-generation business logic]

key-files:
  created: [backend/internal/core/services/service_maintenance_plan.go]
  modified: [backend/internal/core/services/all.go, backend/internal/data/repo/repo_maintenance_entry.go, backend/internal/data/repo/repo_maintenance_plan.go, backend/internal/data/repo/repos_all.go]

key-decisions:
  - "EventBus publish happens AFTER tx.Commit() to prevent race conditions"
  - "TryGenerateNext checks plan.Active before generation (AUTO-05)"
  - "Rolling schedule calculates next date from completion date, not scheduled date (AUTO-03)"
  - "±7 day duplicate window prevents multiple entries for same interval (AUTO-04)"
  - "Added ItemID and MaintenancePlanID to repo.MaintenanceEntry for service layer access"

patterns-established:
  - "Service layer uses defer-rollback transaction pattern for atomic operations"
  - "Auto-generation logic encapsulated in service layer, not repository"
  - "AllRepos exposes Db() method for transaction access from services"
  - "MapMaintenancePlan exported for service layer mapping after transaction commits"

# Metrics
duration: 4min
completed: 2026-02-01
---

# Phase 02 Plan 02: Service Layer Summary

**MaintenancePlanService with transaction-safe auto-generation: atomic plan+entry creation and rolling schedule maintenance**

## Performance

- **Duration:** 3 min 46 sec
- **Started:** 2026-02-01T18:13:29Z
- **Completed:** 2026-02-01T18:17:15Z
- **Tasks:** 3
- **Files modified:** 5

## Accomplishments
- Created MaintenancePlanService with CreateWithFirstEntry and TryGenerateNext methods
- Implemented transaction-safe plan+entry creation ensuring atomicity
- Implemented rolling schedule calculation from completion dates (AUTO-03)
- Implemented ±7 day duplicate prevention window (AUTO-04)
- Enforced plan.Active check before auto-generation (AUTO-05)
- EventBus publish after transaction commit to prevent race conditions

## Task Commits

Each task was committed atomically:

1. **Task 3: Add helper methods to repository for service layer access** - `95640881` (feat)
2. **Task 1: Create MaintenancePlanService with transaction-safe operations** - `0cf2ca98` (feat)
3. **Task 2: Register MaintenancePlanService in AllServices** - `3e8d6804` (feat)

## Files Created/Modified
- `backend/internal/core/services/service_maintenance_plan.go` - MaintenancePlanService with auto-generation logic (205 lines)
- `backend/internal/core/services/all.go` - Added MaintenancePlan field and initialization
- `backend/internal/data/repo/repo_maintenance_entry.go` - Added ItemID and MaintenancePlanID fields to MaintenanceEntry
- `backend/internal/data/repo/repo_maintenance_plan.go` - Exported MapMaintenancePlan and PublishMutationEvent
- `backend/internal/data/repo/repos_all.go` - Added db field and Db() method for transaction access

## Decisions Made

**EventBus timing:** Published mutation events AFTER tx.Commit() completes, not before. This prevents race conditions where cache invalidation happens before data is actually committed to the database.

**Rolling schedule:** TryGenerateNext calculates the next scheduled date from `entry.CompletedDate`, not `entry.ScheduledDate`. This implements a rolling schedule where delays in completion automatically push out future maintenance dates (AUTO-03).

**Duplicate prevention window:** Used ±7 day window around calculated next date to prevent duplicate entries. This handles edge cases where completion happens multiple times near the same date (AUTO-04).

**Active plan enforcement:** TryGenerateNext checks `plan.Active` before generating. Inactive plans do not generate new entries, allowing users to pause recurring maintenance without deleting the plan (AUTO-05).

**Repository enhancements:** Added ItemID and MaintenancePlanID to repo.MaintenanceEntry since these fields are critical for auto-generation logic. The original repo type was missing these fields needed by the service layer.

## Deviations from Plan

### Auto-fixed Issues

**1. [Rule 2 - Missing Critical] Added ItemID and MaintenancePlanID to repo.MaintenanceEntry**
- **Found during:** Task 1 (Service implementation)
- **Issue:** repo.MaintenanceEntry type was missing ItemID and MaintenancePlanID fields that TryGenerateNext needs to access. Without these, the service couldn't determine which item/plan an entry belongs to.
- **Fix:** Added ItemID (uuid.UUID) and MaintenancePlanID (*uuid.UUID) fields to repo.MaintenanceEntry struct and updated mapMaintenanceEntry to populate them from ent.MaintenanceEntry
- **Files modified:** backend/internal/data/repo/repo_maintenance_entry.go
- **Verification:** go build passed, fields accessible in service layer
- **Committed in:** 0cf2ca98 (Task 1 commit)

---

**Total deviations:** 1 auto-fixed (1 missing critical)
**Impact on plan:** Auto-fix necessary for service layer to function. These fields are essential for auto-generation logic and should have been included in the original repo type. No scope creep - just completing the repo.MaintenanceEntry contract.

## Issues Encountered
None - tasks executed smoothly after adding missing repository fields.

## User Setup Required
None - no external service configuration required.

## Next Phase Readiness
- Service layer complete with transaction-safe auto-generation logic
- Ready for handler implementation (Plan 03)
- CreateWithFirstEntry ensures every plan starts with a scheduled entry
- TryGenerateNext ready to be called from entry completion handlers
- All business rules implemented: rolling schedule, duplicate prevention, active status

**Blockers:** None

**Notes for next phase:**
- Handlers should call `services.MaintenancePlan.CreateWithFirstEntry` instead of directly using repository
- Entry completion handlers should call `services.MaintenancePlan.TryGenerateNext` after marking entry complete
- The service handles all transaction management - handlers don't need to manage transactions
- EventBus integration is automatic - no additional cache invalidation needed in handlers

---
*Phase: 02-backend-core*
*Completed: 2026-02-01*
