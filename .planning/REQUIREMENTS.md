# Requirements: HomeBox Maintenance Plans

**Defined:** 2026-02-01
**Core Value:** Users can set up recurring maintenance once and never manually reschedule again - the system handles it automatically.

## v1 Requirements

### Plan Management

- [ ] **PLAN-01**: User can create maintenance plan with name, description, interval (days), and optional cost
- [ ] **PLAN-02**: User can view list of all maintenance plans for an item
- [ ] **PLAN-03**: User can view details of a single maintenance plan
- [ ] **PLAN-04**: User can update maintenance plan (name, description, interval, cost, active status)
- [ ] **PLAN-05**: User can delete maintenance plan without losing maintenance history
- [ ] **PLAN-06**: User can toggle plan active/inactive to pause/resume auto-generation

### Auto-Generation

- [ ] **AUTO-01**: First maintenance entry is automatically created when plan is created
- [ ] **AUTO-02**: Next maintenance entry is automatically created when current entry marked complete
- [ ] **AUTO-03**: Next entry is scheduled from actual completion date (rolling schedule)
- [ ] **AUTO-04**: System prevents duplicate entry generation (±7 day window per plan)
- [ ] **AUTO-05**: Inactive plans do not auto-generate new entries
- [ ] **AUTO-06**: Existing entries from inactive plans can still be completed

### Data & Relationships

- [ ] **DATA-01**: System supports multiple maintenance plans per item
- [ ] **DATA-02**: Plan-generated entries link back to their source plan
- [ ] **DATA-03**: Plan cost cascades to generated maintenance entries
- [ ] **DATA-04**: Deleting plan orphans associated entries (preserves history)
- [ ] **DATA-05**: Manual maintenance entries coexist with plan-generated entries

### User Interface

- [ ] **UI-01**: Plan list displays on item maintenance page with plan details
- [ ] **UI-02**: Plan-generated entries show visual indicator (icon/badge) in maintenance history
- [ ] **UI-03**: Create/edit modal has interval presets (weekly, monthly, quarterly, etc.)
- [ ] **UI-04**: Plan card shows name, interval, cost, active status, and next scheduled date
- [ ] **UI-05**: User can toggle plan active/inactive from plan card

### API & Infrastructure

- [ ] **API-01**: RESTful endpoints for plan CRUD operations (POST, GET, PATCH, DELETE)
- [ ] **API-02**: WebSocket cache invalidation events for plan mutations
- [ ] **API-03**: Swagger documentation auto-generated from handler annotations
- [ ] **API-04**: TypeScript types auto-generated from Swagger spec
- [ ] **API-05**: Transaction safety for plan creation + entry generation
- [ ] **API-06**: Transaction safety for entry completion + next entry generation

### Database

- [ ] **DB-01**: MaintenancePlan entity schema created with ent ORM
- [ ] **DB-02**: MaintenanceEntry schema updated with maintenance_plan_id field
- [ ] **DB-03**: Database migration created for SQLite3
- [ ] **DB-04**: Database migration created for PostgreSQL
- [ ] **DB-05**: Indexes created for performance (item_id, maintenance_plan_id lookups)

## v2 Requirements

Deferred to future release:

### Calendar Integration

- **CAL-01**: User can export maintenance schedule to Google Calendar
- **CAL-02**: User can export maintenance schedule to iCal format
- **CAL-03**: User can sync completed maintenance back to calendar

### Notifications

- **NOTIF-01**: User receives notification for upcoming maintenance (email)
- **NOTIF-02**: User receives notification for overdue maintenance
- **NOTIF-03**: User can configure notification preferences per plan

## v3 Requirements

Future enhancements:

### Advanced Intervals

- **ADV-01**: User can set calendar-aware intervals ("first Monday of month")
- **ADV-02**: User can set mileage-based intervals ("every 5000 miles")
- **ADV-03**: User can set condition-based intervals with custom triggers

### Templates & Bulk Operations

- **TEMP-01**: User can create maintenance plan template
- **TEMP-02**: User can apply template to multiple items at once
- **TEMP-03**: User can bulk-update plans across items with same tag

### Analytics

- **ANLY-01**: User can view maintenance cost reports
- **ANLY-02**: User can view maintenance completion statistics
- **ANLY-03**: User can export maintenance history to CSV

## Out of Scope

| Feature | Reason |
|---------|--------|
| Real-time collaboration on plans | Multi-user editing not needed, single-tenant use case |
| Maintenance plan sharing between groups | Cross-tenant features increase complexity |
| Machine learning for interval optimization | Over-engineering for MVP, insufficient data |
| Mobile app native integration | Web-first approach, mobile can use web UI |
| Third-party service integrations (Zapier, IFTTT) | API complexity not justified for v1 |

## Traceability

Which phases cover which requirements. Updated during roadmap creation.

| Requirement | Phase | Status |
|-------------|-------|--------|
| DB-01 | Phase 1 | Complete |
| DB-02 | Phase 1 | Complete |
| DB-03 | Phase 1 | Complete |
| DB-04 | Phase 1 | Complete |
| DB-05 | Phase 1 | Complete |
| PLAN-01 | Phase 2 | Complete |
| PLAN-02 | Phase 2 | Complete |
| PLAN-03 | Phase 2 | Complete |
| PLAN-04 | Phase 2 | Complete |
| PLAN-05 | Phase 2 | Complete |
| PLAN-06 | Phase 2 | Complete |
| AUTO-01 | Phase 2 | Complete |
| AUTO-02 | Phase 2 | Complete |
| AUTO-03 | Phase 2 | Complete |
| AUTO-04 | Phase 2 | Complete |
| AUTO-05 | Phase 2 | Complete |
| AUTO-06 | Phase 2 | Complete |
| DATA-01 | Phase 2 | Complete |
| DATA-02 | Phase 2 | Complete |
| DATA-03 | Phase 2 | Complete |
| DATA-04 | Phase 2 | Complete |
| DATA-05 | Phase 2 | Complete |
| API-01 | Phase 2 | Complete |
| API-02 | Phase 2 | Complete |
| API-03 | Phase 2 | Complete |
| API-04 | Phase 2 | Complete |
| API-05 | Phase 2 | Complete |
| API-06 | Phase 2 | Complete |
| UI-01 | Phase 3 | Complete |
| UI-02 | Phase 3 | Complete |
| UI-03 | Phase 3 | Complete |
| UI-04 | Phase 3 | Complete |
| UI-05 | Phase 3 | Complete |

**Coverage:**
- v1 requirements: 33 total
- Mapped to phases: 33
- Unmapped: 0

---
*Requirements defined: 2026-02-01*
*Last updated: 2026-02-01 after Phase 3 completion*
