package services

import (
	"time"

	"github.com/google/uuid"
	"github.com/rs/zerolog/log"
	"github.com/sysadminsmedia/homebox/backend/internal/data/ent/maintenanceentry"
	"github.com/sysadminsmedia/homebox/backend/internal/data/ent/maintenanceplan"
	"github.com/sysadminsmedia/homebox/backend/internal/data/repo"
)

// MaintenancePlanService provides business logic for maintenance plans,
// including automatic generation of scheduled maintenance entries.
type MaintenancePlanService struct {
	repo *repo.AllRepos
}

// CreateWithFirstEntry creates a maintenance plan and atomically generates the first
// scheduled entry. This ensures plans always start with an entry.
// Requirements: AUTO-01, API-05, DATA-03
func (s *MaintenancePlanService) CreateWithFirstEntry(ctx Context, itemID uuid.UUID, data repo.MaintenancePlanCreate) (repo.MaintenancePlan, error) {
	// 1. Begin transaction
	tx, err := s.repo.Db().Tx(ctx)
	if err != nil {
		return repo.MaintenancePlan{}, err
	}

	// 2. Defer rollback (unless committed)
	committed := false
	defer func() {
		if !committed {
			if err := tx.Rollback(); err != nil {
				log.Warn().Err(err).Msg("failed to rollback create plan transaction")
			}
		}
	}()

	txClient := tx.Client()

	// 3. Create plan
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

	// 4. Create first scheduled entry (inherits name, description, cost from plan)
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

	// 5. Commit transaction
	if err = tx.Commit(); err != nil {
		return repo.MaintenancePlan{}, err
	}
	committed = true

	// 6. Publish event AFTER commit
	s.repo.MaintenancePlans.PublishMutationEvent(ctx.GID)

	// 7. Fetch the created plan with item edge for proper mapping
	plan, err = s.repo.Db().MaintenancePlan.Query().
		Where(maintenanceplan.ID(plan.ID)).
		WithItem().
		Only(ctx)
	if err != nil {
		return repo.MaintenancePlan{}, err
	}

	return repo.MapMaintenancePlan(plan), nil
}

// TryGenerateNext attempts to generate the next scheduled maintenance entry
// after a maintenance entry is completed. This implements the auto-generation
// logic that makes maintenance plans automatic.
//
// Requirements: AUTO-02, AUTO-03, AUTO-04, AUTO-05, API-06
//
// Rules:
// - Only generates if entry has a maintenance_plan_id (AUTO-02)
// - Only generates if plan is active (AUTO-05)
// - Calculates next date from completion date (rolling schedule - AUTO-03)
// - Prevents duplicates within ±7 day window (AUTO-04)
// - Creates next entry with plan's current name, description, and cost
func (s *MaintenancePlanService) TryGenerateNext(ctx Context, entry repo.MaintenanceEntry) error {
	// 1. Early exit if entry has no plan
	if entry.MaintenancePlanID == nil {
		return nil
	}

	// 2. Load plan to check active status
	plan, err := s.repo.MaintenancePlans.GetOne(ctx, ctx.GID, *entry.MaintenancePlanID)
	if err != nil {
		return err
	}

	// 3. Don't generate if plan is inactive (AUTO-05)
	if !plan.Active {
		log.Debug().
			Str("plan_id", plan.ID.String()).
			Msg("skipping generation for inactive plan")
		return nil
	}

	// 4. Calculate next scheduled date from completion (rolling schedule - AUTO-03)
	nextDate := entry.CompletedDate.Time().AddDate(0, 0, plan.IntervalDays)

	// 5. Begin transaction for duplicate check + creation
	tx, err := s.repo.Db().Tx(ctx)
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

	// 6. Check for duplicate within ±7 day window (AUTO-04)
	windowStart := nextDate.AddDate(0, 0, -7)
	windowEnd := nextDate.AddDate(0, 0, 7)

	count, err := txClient.MaintenanceEntry.Query().
		Where(
			maintenanceentry.ItemID(entry.ItemID),
			maintenanceentry.MaintenancePlanIDEQ(*entry.MaintenancePlanID),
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

	// 7. Create next scheduled entry (inherits name, description, cost from plan)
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

	// 8. Commit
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
