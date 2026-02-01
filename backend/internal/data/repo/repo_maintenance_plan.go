package repo

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/sysadminsmedia/homebox/backend/internal/core/services/reporting/eventbus"
	"github.com/sysadminsmedia/homebox/backend/internal/data/ent"
	"github.com/sysadminsmedia/homebox/backend/internal/data/ent/group"
	"github.com/sysadminsmedia/homebox/backend/internal/data/ent/item"
	"github.com/sysadminsmedia/homebox/backend/internal/data/ent/maintenanceplan"
	"github.com/sysadminsmedia/homebox/backend/internal/data/types"
)

// MaintenancePlanRepository is a repository for maintenance plans that are
// associated with an item in the database. A plan represents a recurring
// maintenance schedule for an item.
type MaintenancePlanRepository struct {
	db  *ent.Client
	bus *eventbus.EventBus
}

// MaintenancePlanCreate is the input for creating a maintenance plan.
type MaintenancePlanCreate struct {
	Name               string     `json:"name"               validate:"required,max=255"`
	Description        string     `json:"description"        validate:"max=2500"`
	IntervalDays       int        `json:"intervalDays"       validate:"required,min=1"`
	Cost               float64    `json:"cost,string"        validate:"gte=0"`
	Active             bool       `json:"active"`
	FirstScheduledDate types.Date `json:"firstScheduledDate" validate:"required"`
}

// MaintenancePlanUpdate is the input for updating a maintenance plan.
// All fields are optional to support PATCH semantics.
type MaintenancePlanUpdate struct {
	Name         string  `json:"name"         validate:"omitempty,max=255"`
	Description  string  `json:"description"  validate:"omitempty,max=2500"`
	IntervalDays int     `json:"intervalDays" validate:"omitempty,min=1"`
	Cost         float64 `json:"cost,string"  validate:"omitempty,gte=0"`
	Active       *bool   `json:"active"`
}

// MaintenancePlan is the output representation of a maintenance plan.
type MaintenancePlan struct {
	ID          uuid.UUID  `json:"id"`
	ItemID      uuid.UUID  `json:"itemId"`
	Name        string     `json:"name"`
	Description string     `json:"description"`
	IntervalDays int       `json:"intervalDays"`
	Cost        float64    `json:"cost,string"`
	Active      bool       `json:"active"`
	CreatedAt   time.Time  `json:"createdAt"`
	UpdatedAt   time.Time  `json:"updatedAt"`
}

var (
	mapMaintenancePlanErr  = mapTErrFunc(mapMaintenancePlan)
	mapEachMaintenancePlan = mapTEachFunc(mapMaintenancePlan)
)

func mapMaintenancePlan(plan *ent.MaintenancePlan) MaintenancePlan {
	return MaintenancePlan{
		ID:           plan.ID,
		ItemID:       plan.Edges.Item.ID,
		Name:         plan.Name,
		Description:  plan.Description,
		IntervalDays: plan.IntervalDays,
		Cost:         plan.Cost,
		Active:       plan.Active,
		CreatedAt:    plan.CreatedAt,
		UpdatedAt:    plan.UpdatedAt,
	}
}

// MapMaintenancePlan converts ent.MaintenancePlan to repo.MaintenancePlan (exported for service layer)
// Requires plan to have Item edge loaded
func MapMaintenancePlan(plan *ent.MaintenancePlan) MaintenancePlan {
	return mapMaintenancePlan(plan)
}

// publishMutationEvent publishes an item mutation event to the event bus.
// Maintenance plans are item-scoped, so we publish item mutations.
func (r *MaintenancePlanRepository) publishMutationEvent(gid uuid.UUID) {
	if r.bus != nil {
		r.bus.Publish(eventbus.EventItemMutation, eventbus.GroupMutationEvent{GID: gid})
	}
}

// PublishMutationEvent publishes an item mutation event for cache invalidation (exported for service layer)
func (r *MaintenancePlanRepository) PublishMutationEvent(gid uuid.UUID) {
	if r.bus != nil {
		r.bus.Publish(eventbus.EventItemMutation, eventbus.GroupMutationEvent{GID: gid})
	}
}

// Create creates a new maintenance plan for the specified item.
func (r *MaintenancePlanRepository) Create(ctx context.Context, gid, itemID uuid.UUID, data MaintenancePlanCreate) (MaintenancePlan, error) {
	// Verify item exists and belongs to group
	exists, err := r.db.Item.Query().
		Where(
			item.ID(itemID),
			item.HasGroupWith(group.ID(gid)),
		).
		Exist(ctx)

	if err != nil {
		return MaintenancePlan{}, err
	}
	if !exists {
		return MaintenancePlan{}, &ent.NotFoundError{}
	}

	plan, err := r.db.MaintenancePlan.Create().
		SetItemID(itemID).
		SetName(data.Name).
		SetDescription(data.Description).
		SetIntervalDays(data.IntervalDays).
		SetCost(data.Cost).
		SetActive(data.Active).
		Save(ctx)

	if err != nil {
		return MaintenancePlan{}, err
	}

	// Fetch with item edge for mapping
	plan, err = r.db.MaintenancePlan.Query().
		Where(maintenanceplan.ID(plan.ID)).
		WithItem().
		Only(ctx)

	if err != nil {
		return MaintenancePlan{}, err
	}

	r.publishMutationEvent(gid)
	return mapMaintenancePlan(plan), nil
}

// GetByItemID returns all maintenance plans for a specific item.
func (r *MaintenancePlanRepository) GetByItemID(ctx context.Context, gid, itemID uuid.UUID) ([]MaintenancePlan, error) {
	plans, err := r.db.MaintenancePlan.Query().
		Where(
			maintenanceplan.HasItemWith(
				item.ID(itemID),
				item.HasGroupWith(group.ID(gid)),
			),
		).
		WithItem().
		Order(maintenanceplan.ByCreatedAt()).
		All(ctx)

	if err != nil {
		return nil, err
	}

	return mapEachMaintenancePlan(plans), nil
}

// GetOne returns a single maintenance plan by ID with group validation.
func (r *MaintenancePlanRepository) GetOne(ctx context.Context, gid, id uuid.UUID) (MaintenancePlan, error) {
	plan, err := r.db.MaintenancePlan.Query().
		Where(
			maintenanceplan.ID(id),
			maintenanceplan.HasItemWith(
				item.HasGroupWith(group.ID(gid)),
			),
		).
		WithItem().
		Only(ctx)

	return mapMaintenancePlanErr(plan, err)
}

// Update updates a maintenance plan by ID with group validation.
func (r *MaintenancePlanRepository) Update(ctx context.Context, gid, id uuid.UUID, data MaintenancePlanUpdate) (MaintenancePlan, error) {
	// First verify the plan exists and belongs to the group
	exists, err := r.db.MaintenancePlan.Query().
		Where(
			maintenanceplan.ID(id),
			maintenanceplan.HasItemWith(
				item.HasGroupWith(group.ID(gid)),
			),
		).
		Exist(ctx)

	if err != nil {
		return MaintenancePlan{}, err
	}
	if !exists {
		return MaintenancePlan{}, &ent.NotFoundError{}
	}

	// Build update query
	q := r.db.MaintenancePlan.UpdateOneID(id)

	// Only set fields that are provided (PATCH semantics)
	if data.Name != "" {
		q = q.SetName(data.Name)
	}
	if data.Description != "" {
		q = q.SetDescription(data.Description)
	}
	if data.IntervalDays > 0 {
		q = q.SetIntervalDays(data.IntervalDays)
	}
	if data.Cost >= 0 {
		q = q.SetCost(data.Cost)
	}
	if data.Active != nil {
		q = q.SetActive(*data.Active)
	}

	_, err = q.Save(ctx)
	if err != nil {
		return MaintenancePlan{}, err
	}

	r.publishMutationEvent(gid)

	// Fetch updated plan with item edge
	return r.GetOne(ctx, gid, id)
}

// Delete deletes a maintenance plan by ID with group validation.
// Associated entries are orphaned (maintenance_plan_id set to NULL) via SetNull annotation.
func (r *MaintenancePlanRepository) Delete(ctx context.Context, gid, id uuid.UUID) error {
	// Verify the plan exists and belongs to the group
	exists, err := r.db.MaintenancePlan.Query().
		Where(
			maintenanceplan.ID(id),
			maintenanceplan.HasItemWith(
				item.HasGroupWith(group.ID(gid)),
			),
		).
		Exist(ctx)

	if err != nil {
		return err
	}
	if !exists {
		return &ent.NotFoundError{}
	}

	// Delete the plan (entries will be orphaned via SetNull)
	err = r.db.MaintenancePlan.DeleteOneID(id).Exec(ctx)
	if err != nil {
		return err
	}

	r.publishMutationEvent(gid)
	return nil
}
