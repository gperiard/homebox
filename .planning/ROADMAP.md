# Roadmap: HomeBox Maintenance Plans

## Overview

This roadmap delivers recurring maintenance scheduling for HomeBox. Users can create maintenance plans for items (e.g., "change air filter every 90 days"), and when they complete a maintenance task, the system automatically schedules the next occurrence. The journey spans four phases: database schema and migrations, backend API with auto-generation logic, frontend UI integration, and final polish with transaction safety and testing.

## Phases

**Phase Numbering:**
- Integer phases (1, 2, 3): Planned milestone work
- Decimal phases (2.1, 2.2): Urgent insertions (marked with INSERTED)

Decimal phases appear between their surrounding integers in numeric order.

- [x] **Phase 1: Database Foundation** - Schema and migrations for maintenance plans
- [x] **Phase 2: Backend Core** - API endpoints and auto-generation logic
- [x] **Phase 3: Frontend Integration** - UI for plan management and viewing
- [x] **Phase 4: Polish & Validation** - Transaction safety and edge case handling

## Phase Details

### Phase 1: Database Foundation
**Goal**: Database schema supports maintenance plans with proper relationships to items and maintenance entries
**Depends on**: Nothing (first phase)
**Requirements**: DB-01, DB-02, DB-03, DB-04, DB-05
**Success Criteria** (what must be TRUE):
  1. MaintenancePlan entity exists in ent schema with all required fields (name, description, interval, cost, active)
  2. MaintenanceEntry has maintenance_plan_id foreign key linking to plans
  3. Database migrations exist for both SQLite3 and PostgreSQL
  4. Indexes created for item_id and maintenance_plan_id lookups
  5. Backend server starts successfully with new schema
**Plans**: 2 plans

Plans:
- [x] 01-01-PLAN.md - Create ent schemas (MaintenancePlan entity + update MaintenanceEntry + update Item edges)
- [x] 01-02-PLAN.md - Create database migrations (SQLite3 + PostgreSQL) and verify server startup

### Phase 2: Backend Core
**Goal**: RESTful API endpoints handle plan CRUD operations with automatic entry generation
**Depends on**: Phase 1
**Requirements**: PLAN-01, PLAN-02, PLAN-03, PLAN-04, PLAN-05, PLAN-06, AUTO-01, AUTO-02, AUTO-03, AUTO-04, AUTO-05, AUTO-06, DATA-01, DATA-02, DATA-03, DATA-04, DATA-05, API-01, API-02, API-03, API-04, API-05, API-06
**Success Criteria** (what must be TRUE):
  1. User can create maintenance plan via POST /api/v1/items/{id}/maintenance/plans
  2. First maintenance entry auto-generates when plan is created
  3. Next maintenance entry auto-generates when current entry marked complete (rolling schedule from completion date)
  4. User can view all plans for an item via GET endpoint
  5. User can update plan details (name, description, interval, cost) via PATCH endpoint
  6. User can toggle plan active/inactive status
  7. User can delete plan without losing maintenance history (orphaned entries preserved)
  8. System prevents duplicate entry generation within ±7 day window per plan
  9. Inactive plans do not generate new entries but existing entries can be completed
  10. Multiple plans per item work correctly
  11. Plan cost cascades to generated maintenance entries
  12. WebSocket events published for plan mutations
  13. Swagger documentation auto-generated for all endpoints
  14. TypeScript types auto-generated from Swagger spec
**Plans**: 4 plans

Plans:
- [x] 02-01-PLAN.md - Create MaintenancePlanRepository with CRUD operations and EventBus integration
- [x] 02-02-PLAN.md - Create MaintenancePlanService with transaction-safe auto-generation logic
- [x] 02-03-PLAN.md - Create API handlers with Swagger annotations and hook auto-generation trigger
- [x] 02-04-PLAN.md - Generate Swagger documentation and TypeScript types

### Phase 3: Frontend Integration
**Goal**: Users can manage maintenance plans through the UI with visual indicators for plan-generated entries
**Depends on**: Phase 2
**Requirements**: UI-01, UI-02, UI-03, UI-04, UI-05
**Success Criteria** (what must be TRUE):
  1. Plan list displays on item maintenance page showing all plans with details
  2. User can create new plan via modal with interval presets (weekly, monthly, quarterly, etc.)
  3. User can edit existing plan via modal
  4. User can toggle plan active/inactive from plan card
  5. Plan card shows name, interval, cost, active status, and next scheduled date
  6. Plan-generated maintenance entries show visual indicator (icon/badge) in history
  7. Manual entries and plan-generated entries display together in maintenance history
  8. WebSocket updates refresh plan list when changes occur
**Plans**: 4 plans

Plans:
- [x] 03-01-PLAN.md - Add API client methods and dialog type registration
- [x] 03-02-PLAN.md - Create PlanCard and PlanEditModal components
- [x] 03-03-PLAN.md - Create maintenance entries table with plan indicators
- [x] 03-04-PLAN.md - Integrate plans into ListView with WebSocket and i18n

### Phase 4: Polish & Validation
**Goal**: All operations are transactionally safe and edge cases handled correctly
**Depends on**: Phase 3
**Requirements**: (Validates all previous requirements)
**Success Criteria** (what must be TRUE):
  1. Plan creation + entry generation happens atomically (transaction rollback on failure)
  2. Entry completion + next entry generation happens atomically
  3. Concurrent plan operations handled safely (no race conditions)
  4. Duplicate detection works correctly across timezone boundaries
  5. Plan deletion with orphaned entries tested and working
  6. Inactive plan behavior verified (no new generations, existing completable)
  7. Multi-tenant isolation enforced (users only see plans in their group)
  8. Cost cascade from plan to entries verified
  9. All error cases return appropriate HTTP status codes
  10. Integration tests cover critical paths
**Plans**: 4 plans

Plans:
- [x] 04-01-PLAN.md - Transaction atomicity and cascade behavior tests
- [x] 04-02-PLAN.md - Concurrent operations and duplicate detection tests
- [x] 04-03-PLAN.md - Multi-tenant isolation and inactive plan behavior tests
- [x] 04-04-PLAN.md - End-to-end integration tests and final validation

## Progress

**Execution Order:**
Phases execute in numeric order: 1 → 2 → 3 → 4

| Phase | Plans Complete | Status | Completed |
|-------|----------------|--------|-----------|
| 1. Database Foundation | 2/2 | ✓ Complete | 2026-02-01 |
| 2. Backend Core | 4/4 | ✓ Complete | 2026-02-01 |
| 3. Frontend Integration | 4/4 | ✓ Complete | 2026-02-01 |
| 4. Polish & Validation | 4/4 | ✓ Complete | 2026-02-02 |
