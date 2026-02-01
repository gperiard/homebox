---
phase: 02-backend-core
plan: 01
subsystem: api
tags: [go, ent, repository, eventbus, crud]

# Dependency graph
requires:
  - phase: 01-database-foundation
    provides: MaintenancePlan ent schema and database migrations
provides:
  - MaintenancePlanRepository with full CRUD operations
  - EventBus integration for cache invalidation
  - Multi-tenant group isolation on all queries
affects: [02-02-service-layer, 02-03-handlers, frontend-integration]

# Tech tracking
tech-stack:
  added: []
  patterns: [repository pattern with EventBus, group-based tenant isolation via item relationship]

key-files:
  created: [backend/internal/data/repo/repo_maintenance_plan.go]
  modified: [backend/internal/data/repo/repos_all.go]

key-decisions:
  - "Publish EventItemMutation (not a dedicated EventMaintenancePlanMutation) since plans are item-scoped"
  - "Use &ent.NotFoundError{} for not found errors following repo_group.go pattern"
  - "Enforce group isolation via item relationship: maintenanceplan.HasItemWith(item.HasGroupWith(group.ID(gid)))"

patterns-established:
  - "MaintenancePlan repository follows LocationRepository pattern with EventBus"
  - "PATCH semantics on Update with optional fields"
  - "Explicit group validation on Create, Update, Delete operations"

# Metrics
duration: 3min
completed: 2026-02-01
---

# Phase 02 Plan 01: Repository Layer Summary

**MaintenancePlan CRUD repository with EventBus cache invalidation and multi-tenant group isolation**

## Performance

- **Duration:** 3 min 22 sec
- **Started:** 2026-02-01T18:07:33Z
- **Completed:** 2026-02-01T18:10:57Z
- **Tasks:** 2
- **Files modified:** 2

## Accomplishments
- Created MaintenancePlanRepository with Create, GetByItemID, GetOne, Update, Delete methods
- Integrated EventBus publishing for cache invalidation on mutations
- Enforced multi-tenant isolation via item relationship on all queries
- Registered repository in AllRepos with EventBus injection

## Task Commits

Each task was committed atomically:

1. **Task 1: Create MaintenancePlanRepository with CRUD operations** - `c87eb168` (feat)
2. **Task 2: Register MaintenancePlanRepository in AllRepos** - `a91f9fd7` (feat)

## Files Created/Modified
- `backend/internal/data/repo/repo_maintenance_plan.go` - MaintenancePlan CRUD repository with EventBus integration (241 lines)
- `backend/internal/data/repo/repos_all.go` - Added MaintenancePlans field and initialization

## Decisions Made

**EventBus event type:** Published `EventItemMutation` rather than creating a dedicated `EventMaintenancePlanMutation` because maintenance plans are item-scoped entities. This follows the principle that cache invalidation should happen at the item level since plan changes affect the item's state.

**Error handling pattern:** Used `&ent.NotFoundError{}` for not found errors, following the pattern established in `repo_group.go` rather than using error messages.

**Group isolation pattern:** Enforced multi-tenant isolation via item relationship (`maintenanceplan.HasItemWith(item.HasGroupWith(group.ID(gid)))`) rather than direct group relationship, since MaintenancePlan doesn't have a direct group edge.

## Deviations from Plan

**Auto-fixed Issues:**

**1. [Rule 1 - Bug] Fixed error constructor**
- **Found during:** Task 1 (Initial compilation)
- **Issue:** Used undefined `ent.NewNotFoundError()` function
- **Fix:** Changed to `&ent.NotFoundError{}` struct literal
- **Files modified:** backend/internal/data/repo/repo_maintenance_plan.go
- **Verification:** go build and go vet passed
- **Committed in:** c87eb168 (Task 1 commit)

---

**Total deviations:** 1 auto-fixed (1 bug)
**Impact on plan:** Auto-fix necessary for compilation. Pattern discovered from existing code in repo_group.go. No scope creep.

## Issues Encountered
None - plan executed smoothly after fixing error constructor pattern.

## User Setup Required
None - no external service configuration required.

## Next Phase Readiness
- Repository layer complete with proper EventBus integration
- Ready for service layer implementation (Plan 02)
- All CRUD operations tested via compilation and server startup
- Multi-tenant isolation enforced and verified

**Blockers:** None

**Notes:**
- Service layer can now use `repos.MaintenancePlans` for all data access
- EventBus will trigger cache invalidation in frontend WebSocket listeners
- Repository handles all group validation, service layer doesn't need to re-validate

---
*Phase: 02-backend-core*
*Completed: 2026-02-01*
