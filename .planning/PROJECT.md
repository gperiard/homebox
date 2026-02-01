# HomeBox: Maintenance Plans

## What This Is

A recurring maintenance scheduling feature for HomeBox's home inventory system. Users can create maintenance plans for items (e.g., "change air filter every 90 days"), and when they complete a maintenance task, the system automatically schedules the next occurrence based on the configured interval.

## Core Value

Users can set up recurring maintenance once and never manually reschedule again - the system handles it automatically.

## Requirements

### Validated

Existing HomeBox capabilities that this feature builds upon:

- ✓ Multi-tenant architecture with group-based data isolation — existing
- ✓ Item management with CRUD operations — existing
- ✓ Manual maintenance entry creation and tracking — existing
- ✓ RESTful API with Swagger documentation — existing
- ✓ Type-safe TypeScript client generation from Swagger — existing
- ✓ WebSocket-based real-time cache invalidation — existing
- ✓ Three-tier architecture: Handler → Service → Repository → ORM — existing
- ✓ Database support for both SQLite3 and PostgreSQL — existing
- ✓ ent ORM for type-safe database operations — existing

### Active

v1 (MVP) - Core maintenance plans functionality:

- [ ] Create maintenance plan for an item (name, description, interval in days, optional cost)
- [ ] First maintenance entry auto-generated when plan is created
- [ ] Next maintenance entry auto-generated when current entry marked complete
- [ ] List all maintenance plans for an item
- [ ] Update maintenance plan (interval, cost, name, description)
- [ ] Toggle maintenance plan active/inactive (pause/resume auto-generation)
- [ ] Delete maintenance plan (preserve all historical maintenance entries)
- [ ] Support multiple maintenance plans per item
- [ ] Display plan-generated entries with visual indicator in maintenance history
- [ ] Prevent duplicate entry generation (±7 day window)
- [ ] Transaction safety for plan creation + entry generation
- [ ] WebSocket cache invalidation for maintenance plan mutations

### Out of Scope

v2 - Deferred to future milestone:
- Calendar integration (Google Calendar, iCal export) — adds complexity, v2 feature
- Email/push notifications for upcoming maintenance — requires notification infrastructure
- Template-based plans (apply same plan to multiple items) — premature optimization

v3 - Future enhancement:
- Advanced intervals (calendar-aware: "first Monday of month", "every 5000 miles") — complexity not justified for MVP
- Maintenance plan statistics and history tracking — analytics can wait
- Bulk plan operations (apply to all items with tag) — edge case, low ROI for v1
- Cost tracking reports across all maintenance — reporting layer not in scope

## Context

**Origin:**
- Driven by GitHub issue #172 (user request) and personal need
- Design document exists at `docs/plans/2026-01-30-maintenance-plans-design.md` (approved)
- Design is guidance, not strict requirement - optimize during implementation

**Existing System:**
- HomeBox currently supports manual maintenance entries only
- Maintenance page exists at `/item/{id}/index/maintenance.vue`
- No automation - users must manually create each future maintenance entry
- This feature eliminates that friction

**Architecture Context:**
- Follows existing HomeBox patterns: Handler → Service → Repository → ent ORM
- Middleware chain provides authentication and tenant isolation
- EventBus publishes mutations for WebSocket cache invalidation
- Frontend is Nuxt 3 SPA with auto-generated TypeScript API client

## Constraints

- **Tech Stack**: Go backend (chi router, ent ORM), Nuxt 3 frontend — must fit existing architecture
- **Database**: Migrations required for both SQLite3 and PostgreSQL — dual database support
- **Multi-tenant**: All operations scoped by group ID via `X-Tenant` header — existing security model
- **Code Generation**: Changes to API require Swagger → TypeScript type regeneration — standard workflow
- **Transaction Safety**: Plan creation and entry generation must be atomic — data integrity requirement
- **Performance**: Consider performance, but don't over-engineer — balance pragmatism with scalability

## Key Decisions

| Decision | Rationale | Outcome |
|----------|-----------|---------|
| Store interval as days (integer), not complex recurrence rules | Simplifies MVP, covers 95% of use cases; advanced intervals deferred to v3 | — Pending |
| Auto-generate next entry on completion (not on schedule) | Rolling schedule is more intuitive for users ("90 days from when I did it") | — Pending |
| Preserve all entries when plan deleted | Users' maintenance history is valuable; orphaned entries better than data loss | — Pending |
| Active/inactive toggle instead of deletion | Users may want to pause plans temporarily without losing configuration | — Pending |
| Design document is guidance, not specification | Optimize during implementation for faster shipping; focus on working feature | — Pending |

---
*Last updated: 2026-02-01 after initialization*
