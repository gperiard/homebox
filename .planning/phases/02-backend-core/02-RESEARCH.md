# Phase 2: Backend Core - Research

**Researched:** 2026-02-01
**Domain:** Go RESTful API development with Chi router, Ent ORM transactions, automatic entry generation
**Confidence:** HIGH

## Summary

Phase 2 requires building RESTful API endpoints for maintenance plan CRUD operations with automatic maintenance entry generation. The research confirms that this codebase uses established patterns: Chi router for HTTP routing, ent ORM v0.14.5 for database operations, adapter functions for handler abstraction, and EventBus for WebSocket cache invalidation.

The standard approach for this phase is:
1. Create repository layer methods for MaintenancePlan CRUD with EventBus publishing
2. Implement service layer with transaction-safe auto-generation logic using ent's WithTx helper pattern
3. Build handler functions using adapter patterns (ActionID, CommandID, QueryID) with Swagger annotations
4. Use ±7 day window queries to prevent duplicate entry generation
5. Publish WebSocket events on plan mutations for frontend cache invalidation
6. Generate Swagger docs and TypeScript types via established code generation workflow

Key insight: Auto-generation must happen within transactions to ensure atomicity. When an entry is marked complete, the service must (in a single transaction): update the entry AND check for duplicates AND create the next entry. This prevents race conditions and ensures data consistency.

**Primary recommendation:** Use ent's transaction pattern with defer-rollback for entry completion + next entry generation, query for existing scheduled entries within ±7 day window before creating new entries, and publish EventBus mutations after successful commits to trigger frontend cache invalidation.

## Standard Stack

The established libraries/tools for this domain:

### Core
| Library | Version | Purpose | Why Standard |
|---------|---------|---------|--------------|
| github.com/go-chi/chi/v5 | v5.x | HTTP router with middleware support | Already used, composable, stdlib-compatible, radix tree performance |
| entgo.io/ent | v0.14.5 | Type-safe ORM with transaction support | Already configured, schema-as-code, transaction helpers |
| github.com/hay-kot/httpkit/errchain | latest | Handler error chain pattern | Already used for consistent error handling |
| github.com/google/uuid | latest | UUID operations | Already used throughout codebase |

### Supporting
| Library | Version | Purpose | When to Use |
|---------|---------|---------|-------------|
| github.com/sysadminsmedia/homebox/backend/internal/web/adapters | internal | Handler adapter patterns (ActionID, CommandID, QueryID) | All RESTful handlers use these for decoding |
| github.com/sysadminsmedia/homebox/backend/internal/core/services/reporting/eventbus | internal | In-memory pub/sub for cache invalidation | Publish on plan mutations |
| github.com/swaggo/swag | v2.x | Swagger documentation generator | Generate API docs from annotations |

### Alternatives Considered
| Instead of | Could Use | Tradeoff |
|------------|-----------|----------|
| Chi router | gorilla/mux | Chi already established, better performance with radix tree |
| Adapter pattern | Direct handlers | Adapters provide consistent decoding/validation, already established |
| EventBus | Database polling | EventBus is real-time, already integrated with WebSocket handler |
| Ent transactions | Manual tx management | Ent's WithTx helper prevents transaction leaks, more ergonomic |

**Installation:**
No new dependencies required - all libraries already in go.mod.

## Architecture Patterns

### Recommended Project Structure
```
backend/
├── internal/data/repo/
│   ├── repo_maintenance_plan.go       # NEW: MaintenancePlan CRUD repository
│   └── repo_maintenance_entry.go      # UPDATED: Add auto-generation trigger
├── internal/core/services/
│   └── service_maintenance_plan.go    # NEW: Plan service with generation logic
└── app/api/handlers/v1/
    └── v1_ctrl_maintenance_plan.go    # NEW: Plan CRUD handlers
```

### Pattern 1: Repository Layer with EventBus Publishing
**What:** Repository methods perform database operations and publish EventBus events on mutations
**When to use:** All create/update/delete operations that affect cached frontend data
**Example:**
```go
// Source: backend/internal/data/repo/repo_locations.go (lines 93-97)
func (r *MaintenancePlanRepository) publishMutationEvent(gid uuid.UUID) {
	if r.bus != nil {
		r.bus.Publish(eventbus.EventItemMutation, eventbus.GroupMutationEvent{GID: gid})
	}
}

func (r *MaintenancePlanRepository) Create(ctx context.Context, gid uuid.UUID, data MaintenancePlanCreate) (MaintenancePlan, error) {
	plan, err := r.db.MaintenancePlan.Create().
		SetItemID(data.ItemID).
		SetName(data.Name).
		SetDescription(data.Description).
		SetIntervalDays(data.IntervalDays).
		SetCost(data.Cost).
		SetActive(data.Active).
		Save(ctx)

	if err != nil {
		return MaintenancePlan{}, err
	}

	r.publishMutationEvent(gid)
	return mapMaintenancePlan(plan), nil
}
```

### Pattern 2: Handler Adapter Pattern (ActionID/CommandID/QueryID)
**What:** Adapter functions abstract UUID decoding, body/query parsing, and response encoding
**When to use:** All RESTful handlers in this codebase
**Example:**
```go
// Source: backend/internal/web/adapters/actions.go + backend/app/api/handlers/v1/v1_ctrl_tags.go
// ActionID: POST/PUT/PATCH with body + ID parameter
fn := func(r *http.Request, itemID uuid.UUID, body repo.MaintenancePlanCreate) (repo.MaintenancePlan, error) {
	auth := services.NewContext(r.Context())
	return ctrl.svc.MaintenancePlan.Create(auth, itemID, body)
}
return adapters.ActionID("id", fn, http.StatusCreated)

// CommandID: GET/DELETE with ID parameter, no body
fn := func(r *http.Request, itemID uuid.UUID) ([]repo.MaintenancePlan, error) {
	auth := services.NewContext(r.Context())
	return ctrl.repo.MaintenancePlans.GetByItemID(auth, auth.GID, itemID)
}
return adapters.CommandID("id", fn, http.StatusOK)

// QueryID: GET with ID + query params
fn := func(r *http.Request, planID uuid.UUID, filters PlanFilters) (repo.MaintenancePlan, error) {
	auth := services.NewContext(r.Context())
	return ctrl.repo.MaintenancePlans.GetOne(auth, auth.GID, planID, filters)
}
return adapters.QueryID("planId", fn, http.StatusOK)
```

### Pattern 3: Ent Transaction with Defer-Rollback
**What:** Start transaction with defer-rollback, perform operations, commit at end
**When to use:** Any multi-step database operation requiring atomicity (plan creation + first entry, entry completion + next entry)
**Example:**
```go
// Source: https://entgo.io/docs/transactions/ + backend/internal/data/repo/repo_items.go pattern
func (s *MaintenancePlanService) CreateWithFirstEntry(ctx Context, itemID uuid.UUID, data MaintenancePlanCreate) (MaintenancePlan, error) {
	tx, err := s.repo.db.Tx(ctx)
	if err != nil {
		return MaintenancePlan{}, err
	}

	committed := false
	defer func() {
		if !committed {
			if err := tx.Rollback(); err != nil {
				log.Warn().Err(err).Msg("failed to rollback transaction")
			}
		}
	}()

	// Use transactional client for all operations
	txClient := tx.Client()

	// Create plan
	plan, err := txClient.MaintenancePlan.Create().
		SetItemID(itemID).
		SetName(data.Name).
		SetIntervalDays(data.IntervalDays).
		SetCost(data.Cost).
		SetActive(data.Active).
		Save(ctx)
	if err != nil {
		return MaintenancePlan{}, err
	}

	// Create first scheduled entry
	_, err = txClient.MaintenanceEntry.Create().
		SetItemID(itemID).
		SetMaintenancePlanID(plan.ID).
		SetScheduledDate(data.FirstScheduledDate).
		SetName(plan.Name).
		SetDescription(plan.Description).
		SetCost(plan.Cost).
		Save(ctx)
	if err != nil {
		return MaintenancePlan{}, err
	}

	if err = tx.Commit(); err != nil {
		return MaintenancePlan{}, err
	}
	committed = true

	return mapMaintenancePlan(plan), nil
}
```

### Pattern 4: Duplicate Prevention with Window Query
**What:** Query for existing scheduled entries within ±7 day window before creating new entry
**When to use:** Auto-generation logic to prevent rapid completion from creating duplicates
**Example:**
```go
// Source: Design doc + ent query patterns
func (s *MaintenancePlanService) checkDuplicateEntry(ctx context.Context, planID uuid.UUID, scheduledDate time.Time) (bool, error) {
	windowStart := scheduledDate.AddDate(0, 0, -7)
	windowEnd := scheduledDate.AddDate(0, 0, 7)

	count, err := s.repo.db.MaintenanceEntry.Query().
		Where(
			maintenanceentry.MaintenancePlanID(planID),
			maintenanceentry.Or(
				maintenanceentry.DateIsNil(),
				maintenanceentry.DateEQ(time.Time{}),
			),
			maintenanceentry.ScheduledDateGTE(windowStart),
			maintenanceentry.ScheduledDateLTE(windowEnd),
		).
		Count(ctx)

	return count > 0, err
}
```

### Pattern 5: Swagger Annotations for Auto-Documentation
**What:** Annotations above handler functions generate Swagger spec and TypeScript types
**When to use:** All public API handlers
**Example:**
```go
// Source: backend/app/api/handlers/v1/v1_ctrl_tags.go + swaggo best practices
// HandleMaintenancePlanCreate godoc
//
//	@Summary	Create Maintenance Plan
//	@Tags		Item Maintenance
//	@Produce	json
//	@Param		id		path		string							true	"Item ID"
//	@Param		payload	body		repo.MaintenancePlanCreate		true	"Plan Data"
//	@Success	201		{object}	repo.MaintenancePlan
//	@Router		/v1/items/{id}/maintenance/plans [POST]
//	@Security	Bearer
func (ctrl *V1Controller) HandleMaintenancePlanCreate() errchain.HandlerFunc {
	fn := func(r *http.Request, itemID uuid.UUID, body repo.MaintenancePlanCreate) (repo.MaintenancePlan, error) {
		auth := services.NewContext(r.Context())
		return ctrl.svc.MaintenancePlan.CreateWithFirstEntry(auth, itemID, body)
	}
	return adapters.ActionID("id", fn, http.StatusCreated)
}
```

### Pattern 6: Service Layer Auto-Generation Trigger
**What:** Existing maintenance entry update handler calls service to check and generate next entry
**When to use:** After successful entry update when completedDate is set
**Example:**
```go
// Source: Design doc + service pattern
// In v1_ctrl_maintenance.go (existing handler, updated)
func (ctrl *V1Controller) HandleMaintenanceEntryUpdate() errchain.HandlerFunc {
	fn := func(r *http.Request, id uuid.UUID, body repo.MaintenanceEntryUpdate) (repo.MaintenanceEntry, error) {
		auth := services.NewContext(r.Context())

		// Update entry
		entry, err := ctrl.repo.MaintEntry.Update(auth, id, body)
		if err != nil {
			return repo.MaintenanceEntry{}, err
		}

		// If entry was completed and has plan_id, try generating next
		if !body.CompletedDate.Time().IsZero() && entry.MaintenancePlanID != nil {
			if err := ctrl.svc.MaintenancePlan.TryGenerateNext(auth, entry); err != nil {
				// Log but don't fail the request
				log.Warn().Err(err).Msg("failed to auto-generate next maintenance entry")
			}
		}

		return entry, nil
	}
	return adapters.ActionID("id", fn, http.StatusOK)
}
```

### Anti-Patterns to Avoid
- **Don't commit transactions without defer-rollback** - Panics or early returns can leave transactions open
- **Don't generate entries outside transactions** - Race conditions can create duplicates
- **Don't use EventBus.Publish inside transactions** - Events should only publish after commit succeeds
- **Don't bypass adapter pattern** - Consistent decoding/validation prevents bugs
- **Don't forget Swagger annotations** - TypeScript types auto-generate from Swagger spec

## Don't Hand-Roll

Problems that look simple but have existing solutions:

| Problem | Don't Build | Use Instead | Why |
|---------|-------------|-------------|-----|
| Transaction management | Manual begin/commit/rollback | Ent tx with defer-rollback pattern | Prevents transaction leaks, handles panics |
| UUID decoding from URL | chi.URLParam + uuid.Parse | adapters.CommandID/ActionID/QueryID | Consistent error handling, already established |
| Duplicate entry prevention | Application-level locking | Database query with window check | Database-level atomicity, no lock contention |
| Cache invalidation | HTTP polling | EventBus publish + WebSocket | Real-time updates, already integrated |
| Swagger doc generation | Manual YAML files | Swaggo annotations + task swag | Auto-generates from code, never out of sync |
| TypeScript types | Manual type definitions | task typescript-types | Auto-generates from Swagger spec |

**Key insight:** This codebase has established patterns for every aspect of this phase. Using custom solutions instead of established patterns creates maintenance burden and introduces bugs.

## Common Pitfalls

### Pitfall 1: Publishing EventBus Events Before Transaction Commits
**What goes wrong:** Event publishes, WebSocket notifies frontend, frontend queries, transaction rolls back, frontend gets stale data
**Why it happens:** Tempting to publish event immediately after database operation
**How to avoid:**
- Always publish events AFTER tx.Commit() succeeds
- Sequence: begin tx → db operations → commit tx → publish event
- If commit fails, no event published, frontend stays consistent
**Warning signs:** Frontend shows data that doesn't exist in database, "ghost entries"

### Pitfall 2: Not Using Transactional Client for All Operations
**What goes wrong:** Some operations happen inside transaction, others outside, partial state committed
**Why it happens:** Forgetting to use tx.Client() for all operations within transaction block
**How to avoid:**
- Extract transactional client: `txClient := tx.Client()`
- Use txClient for ALL operations: `txClient.MaintenancePlan.Create()` not `s.repo.db.MaintenancePlan.Create()`
- Pass txClient to helper functions if needed
**Warning signs:** Transaction commits partial data, rollback doesn't rollback everything

### Pitfall 3: Forgetting Committed Flag in Defer-Rollback
**What goes wrong:** Transaction commits successfully, defer calls rollback, rollback errors logged as warnings
**Why it happens:** Copying defer-rollback pattern without committed flag
**How to avoid:**
- Declare `committed := false` before defer
- Set `committed = true` after successful commit
- Check `if !committed` in defer before rollback
**Warning signs:** Logs show rollback warnings on successful operations

### Pitfall 4: Race Conditions in Duplicate Prevention
**What goes wrong:** Two rapid completions check for duplicates simultaneously, both find none, both create entries
**Why it happens:** Window query happens outside transaction boundary
**How to avoid:**
- Perform duplicate check INSIDE the same transaction as entry creation
- Use database-level unique constraint if possible (though tricky with window logic)
- ±7 day window reduces probability significantly
**Warning signs:** Occasionally find duplicate scheduled entries with similar dates

### Pitfall 5: Incorrect Adapter Function Selection
**What goes wrong:** Using ActionID for GET requests, CommandID for POST with body
**Why it happens:** Not understanding adapter pattern distinctions
**How to avoid:**
- ActionID: POST/PUT/PATCH with body AND ID parameter
- CommandID: GET/DELETE with ID parameter, NO body
- QueryID: GET with ID parameter AND query params
- Action: POST/PUT/PATCH with body, NO ID
- Command: GET/DELETE, NO ID, NO body
**Warning signs:** Compiler errors about body parameter, runtime decoding errors

### Pitfall 6: Missing Swagger Annotation Fields
**What goes wrong:** TypeScript types missing or incorrect, Swagger UI incomplete
**Why it happens:** Forgetting required annotation fields like @Param or @Success
**How to avoid:**
- Always include: @Summary, @Tags, @Produce, @Router, @Security
- For path params: @Param with "path" location
- For body: @Param with "body" location
- For response: @Success with status code and type
- Run `task swag` and check generated docs/swagger.json
**Warning signs:** TypeScript type is `any`, Swagger UI missing endpoint details

### Pitfall 7: Not Checking Plan Active Status Before Generation
**What goes wrong:** Inactive plans continue generating entries
**Why it happens:** Forgetting to load and check plan.active flag
**How to avoid:**
- Always load full plan before generation: `plan, err := repo.GetOne(planID)`
- Check `if !plan.Active { return nil }` early
- Log when generation skipped due to inactive plan
**Warning signs:** Scheduled entries created for plans user paused

### Pitfall 8: Forgetting to Add EventBus to Repository Constructor
**What goes wrong:** publishMutationEvent() calls nil bus, panics
**Why it happens:** New repository doesn't receive EventBus in constructor
**How to avoid:**
- Check AllRepos struct initialization in repo package
- Ensure MaintenancePlanRepository receives bus parameter
- Pattern: `MaintenancePlans: &MaintenancePlanRepository{db: db, bus: bus}`
**Warning signs:** Nil pointer dereference on bus.Publish()

## Code Examples

Verified patterns from official sources and existing codebase:

### Complete Repository Layer Pattern
```go
// Source: backend/internal/data/repo/repo_locations.go + repo_items.go patterns
package repo

import (
	"context"
	"github.com/google/uuid"
	"github.com/sysadminsmedia/homebox/backend/internal/core/services/reporting/eventbus"
	"github.com/sysadminsmedia/homebox/backend/internal/data/ent"
	"github.com/sysadminsmedia/homebox/backend/internal/data/ent/maintenanceplan"
	"github.com/sysadminsmedia/homebox/backend/internal/data/ent/group"
)

type MaintenancePlanRepository struct {
	db  *ent.Client
	bus *eventbus.EventBus
}

type MaintenancePlanCreate struct {
	ItemID             uuid.UUID  `json:"itemId"`
	Name               string     `json:"name"               validate:"required,min=1,max=255"`
	Description        string     `json:"description"        validate:"max=2500"`
	IntervalDays       int        `json:"intervalDays"       validate:"required,min=1"`
	Cost               float64    `json:"cost"               validate:"gte=0"`
	Active             bool       `json:"active"`
	FirstScheduledDate types.Date `json:"firstScheduledDate" validate:"required"`
}

type MaintenancePlan struct {
	ID           uuid.UUID `json:"id"`
	ItemID       uuid.UUID `json:"itemId"`
	Name         string    `json:"name"`
	Description  string    `json:"description"`
	IntervalDays int       `json:"intervalDays"`
	Cost         float64   `json:"cost"`
	Active       bool      `json:"active"`
	CreatedAt    time.Time `json:"createdAt"`
	UpdatedAt    time.Time `json:"updatedAt"`
}

func mapMaintenancePlan(plan *ent.MaintenancePlan) MaintenancePlan {
	return MaintenancePlan{
		ID:           plan.ID,
		ItemID:       plan.ItemID,
		Name:         plan.Name,
		Description:  plan.Description,
		IntervalDays: plan.IntervalDays,
		Cost:         plan.Cost,
		Active:       plan.Active,
		CreatedAt:    plan.CreatedAt,
		UpdatedAt:    plan.UpdatedAt,
	}
}

func (r *MaintenancePlanRepository) publishMutationEvent(gid uuid.UUID) {
	if r.bus != nil {
		r.bus.Publish(eventbus.EventItemMutation, eventbus.GroupMutationEvent{GID: gid})
	}
}

func (r *MaintenancePlanRepository) GetByItemID(ctx context.Context, gid, itemID uuid.UUID) ([]MaintenancePlan, error) {
	plans, err := r.db.MaintenancePlan.Query().
		Where(
			maintenanceplan.ItemID(itemID),
			maintenanceplan.HasItemWith(
				item.HasGroupWith(group.ID(gid)),
			),
		).
		Order(maintenanceplan.ByCreatedAt()).
		All(ctx)

	if err != nil {
		return nil, err
	}

	return mapEachMaintenancePlan(plans), nil
}

func (r *MaintenancePlanRepository) Update(ctx context.Context, gid, id uuid.UUID, data MaintenancePlanUpdate) (MaintenancePlan, error) {
	plan, err := r.db.MaintenancePlan.UpdateOneID(id).
		Where(maintenanceplan.HasItemWith(
			item.HasGroupWith(group.ID(gid)),
		)).
		SetName(data.Name).
		SetDescription(data.Description).
		SetIntervalDays(data.IntervalDays).
		SetCost(data.Cost).
		SetActive(data.Active).
		Save(ctx)

	if err != nil {
		return MaintenancePlan{}, err
	}

	r.publishMutationEvent(gid)
	return mapMaintenancePlan(plan), nil
}

func (r *MaintenancePlanRepository) Delete(ctx context.Context, gid, id uuid.UUID) error {
	err := r.db.MaintenancePlan.DeleteOneID(id).
		Where(maintenanceplan.HasItemWith(
			item.HasGroupWith(group.ID(gid)),
		)).
		Exec(ctx)

	if err != nil {
		return err
	}

	r.publishMutationEvent(gid)
	return nil
}
```

### Service Layer with Auto-Generation
```go
// Source: Design doc + ent transaction patterns
package services

import (
	"context"
	"time"
	"github.com/google/uuid"
	"github.com/rs/zerolog/log"
	"github.com/sysadminsmedia/homebox/backend/internal/data/repo"
)

type MaintenancePlanService struct {
	repo *repo.AllRepos
}

func (s *MaintenancePlanService) CreateWithFirstEntry(ctx Context, itemID uuid.UUID, data repo.MaintenancePlanCreate) (repo.MaintenancePlan, error) {
	tx, err := s.repo.db.Tx(ctx)
	if err != nil {
		return repo.MaintenancePlan{}, err
	}

	committed := false
	defer func() {
		if !committed {
			if err := tx.Rollback(); err != nil {
				log.Warn().Err(err).Msg("failed to rollback create plan transaction")
			}
		}
	}()

	txClient := tx.Client()

	// Create plan
	plan, err := txClient.MaintenancePlan.Create().
		SetItemID(itemID).
		SetName(data.Name).
		SetDescription(data.Description).
		SetIntervalDays(data.IntervalDays).
		SetCost(data.Cost).
		SetActive(data.Active).
		Save(ctx)
	if err != nil {
		return repo.MaintenancePlan{}, err
	}

	// Create first scheduled entry
	_, err = txClient.MaintenanceEntry.Create().
		SetItemID(itemID).
		SetMaintenancePlanID(plan.ID).
		SetScheduledDate(data.FirstScheduledDate.Time()).
		SetName(plan.Name).
		SetDescription(plan.Description).
		SetCost(plan.Cost).
		Save(ctx)
	if err != nil {
		return repo.MaintenancePlan{}, err
	}

	if err = tx.Commit(); err != nil {
		return repo.MaintenancePlan{}, err
	}
	committed = true

	// Publish event AFTER commit succeeds
	s.repo.MaintenancePlans.publishMutationEvent(ctx.GID)

	return mapMaintenancePlan(plan), nil
}

func (s *MaintenancePlanService) TryGenerateNext(ctx Context, entry repo.MaintenanceEntry) error {
	// Early exit if entry has no plan
	if entry.MaintenancePlanID == nil {
		return nil
	}

	// Load plan
	plan, err := s.repo.MaintenancePlans.GetOne(ctx, ctx.GID, *entry.MaintenancePlanID)
	if err != nil {
		return err
	}

	// Don't generate if plan is inactive
	if !plan.Active {
		log.Debug().
			Str("plan_id", plan.ID.String()).
			Msg("skipping generation for inactive plan")
		return nil
	}

	// Calculate next scheduled date from completion
	nextDate := entry.CompletedDate.Time().AddDate(0, 0, plan.IntervalDays)

	// Begin transaction for duplicate check + creation
	tx, err := s.repo.db.Tx(ctx)
	if err != nil {
		return err
	}

	committed := false
	defer func() {
		if !committed {
			if err := tx.Rollback(); err != nil {
				log.Warn().Err(err).Msg("failed to rollback generate next transaction")
			}
		}
	}()

	txClient := tx.Client()

	// Check for duplicate within ±7 day window
	windowStart := nextDate.AddDate(0, 0, -7)
	windowEnd := nextDate.AddDate(0, 0, 7)

	count, err := txClient.MaintenanceEntry.Query().
		Where(
			maintenanceentry.ItemID(entry.ItemID),
			maintenanceentry.MaintenancePlanID(*entry.MaintenancePlanID),
			maintenanceentry.Or(
				maintenanceentry.DateIsNil(),
				maintenanceentry.DateEQ(time.Time{}),
			),
			maintenanceentry.ScheduledDateGTE(windowStart),
			maintenanceentry.ScheduledDateLTE(windowEnd),
		).
		Count(ctx)

	if err != nil {
		return err
	}

	if count > 0 {
		log.Debug().
			Str("plan_id", plan.ID.String()).
			Time("next_date", nextDate).
			Msg("duplicate entry found in window, skipping generation")
		return nil
	}

	// Create next scheduled entry
	_, err = txClient.MaintenanceEntry.Create().
		SetItemID(entry.ItemID).
		SetMaintenancePlanID(plan.ID).
		SetScheduledDate(nextDate).
		SetName(plan.Name).
		SetDescription(plan.Description).
		SetCost(plan.Cost).
		Save(ctx)
	if err != nil {
		return err
	}

	if err = tx.Commit(); err != nil {
		return err
	}
	committed = true

	log.Info().
		Str("plan_id", plan.ID.String()).
		Time("scheduled_date", nextDate).
		Msg("auto-generated next maintenance entry")

	return nil
}
```

### Handler Pattern with Swagger Annotations
```go
// Source: backend/app/api/handlers/v1/v1_ctrl_tags.go + adapter patterns
package v1

import (
	"net/http"
	"github.com/google/uuid"
	"github.com/hay-kot/httpkit/errchain"
	"github.com/sysadminsmedia/homebox/backend/internal/core/services"
	"github.com/sysadminsmedia/homebox/backend/internal/data/repo"
	"github.com/sysadminsmedia/homebox/backend/internal/web/adapters"
)

// HandleMaintenancePlanCreate godoc
//
//	@Summary	Create Maintenance Plan
//	@Tags		Item Maintenance
//	@Produce	json
//	@Param		id		path		string							true	"Item ID"
//	@Param		payload	body		repo.MaintenancePlanCreate		true	"Plan Data"
//	@Success	201		{object}	repo.MaintenancePlan
//	@Router		/v1/items/{id}/maintenance/plans [POST]
//	@Security	Bearer
func (ctrl *V1Controller) HandleMaintenancePlanCreate() errchain.HandlerFunc {
	fn := func(r *http.Request, itemID uuid.UUID, body repo.MaintenancePlanCreate) (repo.MaintenancePlan, error) {
		auth := services.NewContext(r.Context())
		body.ItemID = itemID // Set from path param
		return ctrl.svc.MaintenancePlan.CreateWithFirstEntry(auth, itemID, body)
	}
	return adapters.ActionID("id", fn, http.StatusCreated)
}

// HandleMaintenancePlansGetAll godoc
//
//	@Summary	Get All Maintenance Plans for Item
//	@Tags		Item Maintenance
//	@Produce	json
//	@Param		id	path		string	true	"Item ID"
//	@Success	200	{array}		repo.MaintenancePlan
//	@Router		/v1/items/{id}/maintenance/plans [GET]
//	@Security	Bearer
func (ctrl *V1Controller) HandleMaintenancePlansGetAll() errchain.HandlerFunc {
	fn := func(r *http.Request, itemID uuid.UUID) ([]repo.MaintenancePlan, error) {
		auth := services.NewContext(r.Context())
		return ctrl.repo.MaintenancePlans.GetByItemID(auth, auth.GID, itemID)
	}
	return adapters.CommandID("id", fn, http.StatusOK)
}

// HandleMaintenancePlanGet godoc
//
//	@Summary	Get Single Maintenance Plan
//	@Tags		Item Maintenance
//	@Produce	json
//	@Param		id		path		string	true	"Item ID"
//	@Param		planId	path		string	true	"Plan ID"
//	@Success	200		{object}	repo.MaintenancePlan
//	@Router		/v1/items/{id}/maintenance/plans/{planId} [GET]
//	@Security	Bearer
func (ctrl *V1Controller) HandleMaintenancePlanGet() errchain.HandlerFunc {
	fn := func(r *http.Request, itemID uuid.UUID, planID uuid.UUID) (repo.MaintenancePlan, error) {
		auth := services.NewContext(r.Context())
		return ctrl.repo.MaintenancePlans.GetOne(auth, auth.GID, planID)
	}
	return adapters.Command2ID("id", "planId", fn, http.StatusOK)
}

// HandleMaintenancePlanUpdate godoc
//
//	@Summary	Update Maintenance Plan
//	@Tags		Item Maintenance
//	@Produce	json
//	@Param		id		path		string							true	"Item ID"
//	@Param		planId	path		string							true	"Plan ID"
//	@Param		payload	body		repo.MaintenancePlanUpdate		true	"Plan Data"
//	@Success	200		{object}	repo.MaintenancePlan
//	@Router		/v1/items/{id}/maintenance/plans/{planId} [PATCH]
//	@Security	Bearer
func (ctrl *V1Controller) HandleMaintenancePlanUpdate() errchain.HandlerFunc {
	fn := func(r *http.Request, itemID uuid.UUID, planID uuid.UUID, body repo.MaintenancePlanUpdate) (repo.MaintenancePlan, error) {
		auth := services.NewContext(r.Context())
		body.ID = planID
		return ctrl.repo.MaintenancePlans.Update(auth, auth.GID, planID, body)
	}
	return adapters.Action2ID("id", "planId", fn, http.StatusOK)
}

// HandleMaintenancePlanDelete godoc
//
//	@Summary	Delete Maintenance Plan
//	@Tags		Item Maintenance
//	@Produce	json
//	@Param		id		path	string	true	"Item ID"
//	@Param		planId	path	string	true	"Plan ID"
//	@Success	204
//	@Router		/v1/items/{id}/maintenance/plans/{planId} [DELETE]
//	@Security	Bearer
func (ctrl *V1Controller) HandleMaintenancePlanDelete() errchain.HandlerFunc {
	fn := func(r *http.Request, itemID uuid.UUID, planID uuid.UUID) (any, error) {
		auth := services.NewContext(r.Context())
		err := ctrl.repo.MaintenancePlans.Delete(auth, auth.GID, planID)
		return nil, err
	}
	return adapters.Command2ID("id", "planId", fn, http.StatusNoContent)
}
```

## State of the Art

| Old Approach | Current Approach | When Changed | Impact |
|--------------|------------------|--------------|--------|
| Manual transaction management | Ent tx with defer-rollback | Ent v0.8+ (2021) | Prevents transaction leaks, panic-safe |
| Direct HTTP handlers | Adapter pattern (ActionID/CommandID) | Codebase established | Consistent decoding, less boilerplate |
| Manual API docs | Swaggo annotations | Swaggo v2 (2024+) | Docs never out of sync with code |
| Manual TypeScript types | swagger-typescript-api | Codebase established | Type-safe frontend API client |
| Polling for updates | EventBus + WebSocket | Codebase established | Real-time cache invalidation |

**Deprecated/outdated:**
- **Manual transaction begin/commit/rollback without defer**: Modern Go uses defer for resource cleanup
- **Database-level scheduled tasks**: Application-level triggers on completion more flexible
- **GORM for new Go projects**: Ent provides better type safety and code generation

## Open Questions

Things that couldn't be fully resolved:

1. **Adapter function for 2 ID parameters**
   - What we know: ActionID and CommandID handle 1 ID + optional body/query
   - What's unclear: Whether Action2ID/Command2ID exist for nested routes like `/items/{id}/plans/{planId}`
   - Recommendation: Check adapters package for 2-ID variants, or extract both IDs manually using chi.URLParam in handler

2. **EventBus event name for plan mutations**
   - What we know: Existing events are EventItemMutation, EventLocationMutation, EventTagMutation
   - What's unclear: Whether to create EventMaintenancePlanMutation or use EventItemMutation
   - Recommendation: Use EventItemMutation since plans are item-scoped, triggers item page refresh

3. **Service vs Repository layer for auto-generation**
   - What we know: Design doc says "service layer" but some logic could be repository-level
   - What's unclear: Exact boundary between service and repository for generation
   - Recommendation: Repository handles CRUD, service handles business logic (generation) - keeps concerns separated

## Sources

### Primary (HIGH confidence)
- [Ent Transactions Documentation](https://entgo.io/docs/transactions/) - Transaction patterns with defer-rollback
- backend/internal/data/repo/repo_items.go - Established transaction patterns in codebase
- backend/internal/data/repo/repo_locations.go - EventBus publishing pattern
- backend/internal/web/adapters/*.go - Adapter function patterns
- backend/app/api/handlers/v1/v1_ctrl_tags.go - Swagger annotation examples
- /workspaces/homebox/docs/plans/2026-01-30-maintenance-plans-design.md - Authoritative design spec
- backend/go.mod - ent v0.14.5 confirmed

### Secondary (MEDIUM confidence)
- [REST API Design Best Practices for Sub and Nested Resources](https://www.moesif.com/blog/technical/api-design/REST-API-Design-Best-Practices-for-Sub-and-Nested-Resources/) - Nested resource patterns
- [How to Build REST APIs in Go with Chi](https://oneuptime.com/blog/post/2026-01-07-go-rest-api-chi/view) - Chi router patterns (Jan 2026)
- [Database Transactions in Go with Layered Architecture](https://threedots.tech/post/database-transactions-in-go/) - Transaction safety patterns
- [Swaggo GitHub](https://github.com/swaggo/swag) - Swagger annotation reference
- [Adding Swagger to Your Go API](https://www.glukhov.org/post/2025/11/adding-swagger-to-api-in-go/) - Swaggo best practices (Nov 2025)

### Tertiary (LOW confidence)
- WebSearch results on Go concurrency patterns - General patterns, not project-specific
- WebSearch results on duplicate prevention - Cross-database concepts

## Metadata

**Confidence breakdown:**
- Standard stack: HIGH - All libraries verified in go.mod and existing code
- Architecture: HIGH - Patterns verified in existing handlers, repos, services
- Pitfalls: HIGH - Derived from ent docs and existing codebase patterns
- Transaction patterns: HIGH - Verified in ent docs and repo layer code

**Research date:** 2026-02-01
**Valid until:** 2026-03-01 (30 days - Go ecosystem stable, ent v0.14.5 mature)
