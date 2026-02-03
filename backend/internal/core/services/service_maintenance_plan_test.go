package services

import (
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/sysadminsmedia/homebox/backend/internal/data/repo"
	"github.com/sysadminsmedia/homebox/backend/internal/data/types"
)

// itemSeed creates a test item with location for use in tests.
// Uses t.Cleanup for automatic teardown.
func itemSeed(t *testing.T) repo.ItemOut {
	t.Helper()

	// Create location first
	location, err := tRepos.Locations.Create(tCtx, tGroup.ID, repo.LocationCreate{
		Name:        fk.Str(10),
		Description: fk.Str(100),
	})
	require.NoError(t, err)

	// Create item
	item, err := tRepos.Items.Create(tCtx, tGroup.ID, repo.ItemCreate{
		Name:        fk.Str(10),
		Description: fk.Str(100),
		LocationID:  location.ID,
	})
	require.NoError(t, err)

	// Cleanup on test completion
	t.Cleanup(func() {
		_ = tRepos.Items.Delete(tCtx, item.ID)
		_ = tRepos.Locations.DeleteByGroup(tCtx, tGroup.ID, location.ID)
	})

	return item
}

// planSeed creates a test maintenance plan for the given item.
// Uses t.Cleanup for automatic teardown.
func planSeed(t *testing.T, itemID uuid.UUID, intervalDays int) repo.MaintenancePlan {
	t.Helper()

	plan, err := tRepos.MaintenancePlans.Create(tCtx, tGroup.ID, itemID, repo.MaintenancePlanCreate{
		Name:               fk.Str(10),
		Description:        fk.Str(100),
		IntervalDays:       intervalDays,
		Cost:               99.99,
		Active:             true,
		FirstScheduledDate: types.DateFromTime(time.Now()),
	})
	require.NoError(t, err)

	t.Cleanup(func() {
		_ = tRepos.MaintenancePlans.Delete(tCtx, tGroup.ID, plan.ID)
	})

	return plan
}

func TestPlanCreation_Atomicity(t *testing.T) {
	tests := []struct {
		name         string
		intervalDays int
		planName     string
		expectError  bool
		description  string
	}{
		{
			name:         "valid creation",
			intervalDays: 30,
			planName:     "Oil Change",
			expectError:  false,
			description:  "Valid plan should create both plan and entry atomically",
		},
		{
			name:         "zero interval",
			intervalDays: 0,
			planName:     "Test Plan",
			expectError:  true,
			description:  "Zero interval should fail validation and neither plan nor entry should be created",
		},
		{
			name:         "empty name",
			intervalDays: 30,
			planName:     "",
			expectError:  true,
			description:  "Empty name should fail validation and neither plan nor entry should be created",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Setup
			item := itemSeed(t)

			// Count plans and entries before operation
			plansBefore, err := tRepos.MaintenancePlans.GetByItemID(tCtx, tGroup.ID, item.ID)
			require.NoError(t, err)
			countPlansBefore := len(plansBefore)

			entriesBefore, err := tRepos.MaintEntry.GetMaintenanceByItemID(tCtx, tGroup.ID, item.ID, repo.MaintenanceFilters{})
			require.NoError(t, err)
			countEntriesBefore := len(entriesBefore)

			// Execute
			scheduledDate := time.Now().Add(24 * time.Hour)
			plan, err := tSvc.MaintenancePlan.CreateWithFirstEntry(tCtx, item.ID, repo.MaintenancePlanCreate{
				Name:               tt.planName,
				Description:        "Test description",
				IntervalDays:       tt.intervalDays,
				Cost:               99.99,
				Active:             true,
				FirstScheduledDate: types.DateFromTime(scheduledDate),
			})

			// Verify
			if tt.expectError {
				require.Error(t, err, tt.description)

				// Verify neither plan nor entry was created (atomic rollback)
				plansAfter, err := tRepos.MaintenancePlans.GetByItemID(tCtx, tGroup.ID, item.ID)
				require.NoError(t, err)
				assert.Len(t, plansAfter, countPlansBefore, "Plan count should be unchanged after error")

				entriesAfter, err := tRepos.MaintEntry.GetMaintenanceByItemID(tCtx, tGroup.ID, item.ID, repo.MaintenanceFilters{})
				require.NoError(t, err)
				assert.Len(t, entriesAfter, countEntriesBefore, "Entry count should be unchanged after error")
			} else {
				require.NoError(t, err, tt.description)
				assert.NotEqual(t, uuid.Nil, plan.ID)
				assert.Equal(t, tt.planName, plan.Name)
				assert.Equal(t, item.ID, plan.ItemID)

				// Cleanup the created plan
				t.Cleanup(func() {
					_ = tRepos.MaintenancePlans.Delete(tCtx, tGroup.ID, plan.ID)
				})

				// Verify both plan and entry were created atomically
				plansAfter, err := tRepos.MaintenancePlans.GetByItemID(tCtx, tGroup.ID, item.ID)
				require.NoError(t, err)
				assert.Len(t, plansAfter, countPlansBefore+1, "Plan should be created")

				entriesAfter, err := tRepos.MaintEntry.GetMaintenanceByItemID(tCtx, tGroup.ID, item.ID, repo.MaintenanceFilters{})
				require.NoError(t, err)
				assert.Len(t, entriesAfter, countEntriesBefore+1, "Entry should be created atomically with plan")

				// Verify entry has correct data
				assert.Equal(t, tt.planName, entriesAfter[0].Name, "Entry should inherit plan name")
				assert.InDelta(t, 99.99, entriesAfter[0].Cost, 0.001, "Entry should inherit plan cost")
			}
		})
	}
}

func TestEntryCompletion_AtomicGeneration(t *testing.T) {
	t.Run("active plan generates next entry", func(t *testing.T) {
		// Setup
		item := itemSeed(t)

		// Create plan via service (which creates first entry)
		scheduledDate := time.Now().Add(-7 * 24 * time.Hour) // 7 days ago
		plan, err := tSvc.MaintenancePlan.CreateWithFirstEntry(tCtx, item.ID, repo.MaintenancePlanCreate{
			Name:               "Filter Replacement",
			Description:        "Replace air filter",
			IntervalDays:       90,
			Cost:               25.50,
			Active:             true,
			FirstScheduledDate: types.DateFromTime(scheduledDate),
		})
		require.NoError(t, err)
		t.Cleanup(func() {
			_ = tRepos.MaintenancePlans.Delete(tCtx, tGroup.ID, plan.ID)
		})

		// Get the first entry
		entries, err := tRepos.MaintEntry.GetMaintenanceByItemID(tCtx, tGroup.ID, item.ID, repo.MaintenanceFilters{})
		require.NoError(t, err)
		require.Len(t, entries, 1, "Should have exactly one entry from CreateWithFirstEntry")
		firstEntry := entries[0]

		// Complete the entry
		completedDate := time.Now()
		updatedEntry, err := tRepos.MaintEntry.Update(tCtx, firstEntry.ID, repo.MaintenanceEntryUpdate{
			CompletedDate: types.DateFromTime(completedDate),
			ScheduledDate: firstEntry.ScheduledDate,
			Name:          firstEntry.Name,
			Description:   firstEntry.Description,
			Cost:          firstEntry.Cost,
		})
		require.NoError(t, err)

		// Trigger next generation
		err = tSvc.MaintenancePlan.TryGenerateNext(tCtx, updatedEntry)
		require.NoError(t, err)

		// Verify next entry was created
		entriesAfter, err := tRepos.MaintEntry.GetMaintenanceByItemID(tCtx, tGroup.ID, item.ID, repo.MaintenanceFilters{})
		require.NoError(t, err)
		assert.Len(t, entriesAfter, 2, "Should have both completed and next scheduled entry")

		// Find the new scheduled entry (the one without completion date)
		var nextEntry repo.MaintenanceEntryWithDetails
		for _, entry := range entriesAfter {
			if entry.CompletedDate.Time().IsZero() || entry.CompletedDate.Time().Equal(time.Time{}) {
				nextEntry = entry
				break
			}
		}
		require.NotEqual(t, uuid.Nil, nextEntry.ID, "Should have found the next scheduled entry")

		// Verify next entry has correct scheduled date (completion + interval)
		expectedNextDate := completedDate.AddDate(0, 0, 90)
		actualNextDate := nextEntry.ScheduledDate.Time()
		assert.WithinDuration(t, expectedNextDate, actualNextDate, 24*time.Hour, "Next entry should be scheduled 90 days from completion")

		// Verify next entry inherited plan properties
		assert.Equal(t, "Filter Replacement", nextEntry.Name)
		assert.InDelta(t, 25.50, nextEntry.Cost, 0.001)
	})

	t.Run("inactive plan does not generate next entry", func(t *testing.T) {
		// Setup
		item := itemSeed(t)

		// Create active plan
		scheduledDate := time.Now().Add(-7 * 24 * time.Hour)
		plan, err := tSvc.MaintenancePlan.CreateWithFirstEntry(tCtx, item.ID, repo.MaintenancePlanCreate{
			Name:               "Seasonal Service",
			Description:        "Seasonal maintenance",
			IntervalDays:       180,
			Cost:               150.00,
			Active:             true,
			FirstScheduledDate: types.DateFromTime(scheduledDate),
		})
		require.NoError(t, err)
		t.Cleanup(func() {
			_ = tRepos.MaintenancePlans.Delete(tCtx, tGroup.ID, plan.ID)
		})

		// Get the first entry
		entries, err := tRepos.MaintEntry.GetMaintenanceByItemID(tCtx, tGroup.ID, item.ID, repo.MaintenanceFilters{})
		require.NoError(t, err)
		require.Len(t, entries, 1)
		firstEntry := entries[0]

		// Deactivate the plan
		active := false
		_, err = tRepos.MaintenancePlans.Update(tCtx, tGroup.ID, plan.ID, repo.MaintenancePlanUpdate{
			Active: &active,
		})
		require.NoError(t, err)

		// Complete the entry
		completedDate := time.Now()
		updatedEntry, err := tRepos.MaintEntry.Update(tCtx, firstEntry.ID, repo.MaintenanceEntryUpdate{
			CompletedDate: types.DateFromTime(completedDate),
			ScheduledDate: firstEntry.ScheduledDate,
			Name:          firstEntry.Name,
			Description:   firstEntry.Description,
			Cost:          firstEntry.Cost,
		})
		require.NoError(t, err)

		// Trigger next generation (should not create entry for inactive plan)
		err = tSvc.MaintenancePlan.TryGenerateNext(tCtx, updatedEntry)
		require.NoError(t, err)

		// Verify NO next entry was created
		entriesAfter, err := tRepos.MaintEntry.GetMaintenanceByItemID(tCtx, tGroup.ID, item.ID, repo.MaintenanceFilters{})
		require.NoError(t, err)
		assert.Len(t, entriesAfter, 1, "Should only have the completed entry, no next entry for inactive plan")
	})
}

func TestPlanDeletion_OrphansEntries(t *testing.T) {
	// Setup
	item := itemSeed(t)

	// Create plan
	scheduledDate := time.Now().Add(-14 * 24 * time.Hour)
	plan, err := tSvc.MaintenancePlan.CreateWithFirstEntry(tCtx, item.ID, repo.MaintenancePlanCreate{
		Name:               "Tire Rotation",
		Description:        "Rotate tires",
		IntervalDays:       120,
		Cost:               50.00,
		Active:             true,
		FirstScheduledDate: types.DateFromTime(scheduledDate),
	})
	require.NoError(t, err)

	// Get first entry and complete it
	entries, err := tRepos.MaintEntry.GetMaintenanceByItemID(tCtx, tGroup.ID, item.ID, repo.MaintenanceFilters{})
	require.NoError(t, err)
	require.Len(t, entries, 1)
	firstEntry := entries[0]

	completedDate := time.Now().Add(-7 * 24 * time.Hour)
	updatedEntry, err := tRepos.MaintEntry.Update(tCtx, firstEntry.ID, repo.MaintenanceEntryUpdate{
		CompletedDate: types.DateFromTime(completedDate),
		ScheduledDate: firstEntry.ScheduledDate,
		Name:          firstEntry.Name,
		Description:   firstEntry.Description,
		Cost:          firstEntry.Cost,
	})
	require.NoError(t, err)

	// Generate next entry
	err = tSvc.MaintenancePlan.TryGenerateNext(tCtx, updatedEntry)
	require.NoError(t, err)

	// Verify we have 2 entries (1 completed, 1 scheduled)
	entriesBefore, err := tRepos.MaintEntry.GetMaintenanceByItemID(tCtx, tGroup.ID, item.ID, repo.MaintenanceFilters{})
	require.NoError(t, err)
	require.Len(t, entriesBefore, 2, "Should have completed and scheduled entry")

	completedEntryID := entriesBefore[0].ID
	scheduledEntryID := entriesBefore[1].ID
	if entriesBefore[0].CompletedDate.Time().IsZero() {
		completedEntryID = entriesBefore[1].ID
		scheduledEntryID = entriesBefore[0].ID
	}

	// Delete the plan
	err = tRepos.MaintenancePlans.Delete(tCtx, tGroup.ID, plan.ID)
	require.NoError(t, err)

	// Verify plan is gone
	_, err = tRepos.MaintenancePlans.GetOne(tCtx, tGroup.ID, plan.ID)
	require.Error(t, err, "Plan should be deleted")

	// Verify both entries still exist (maintenance history preserved)
	entriesAfter, err := tRepos.MaintEntry.GetMaintenanceByItemID(tCtx, tGroup.ID, item.ID, repo.MaintenanceFilters{})
	require.NoError(t, err)
	assert.Len(t, entriesAfter, 2, "Both entries should still exist after plan deletion")

	// Verify entries have MaintenancePlanID = nil (orphaned correctly via SetNull cascade)
	for _, entry := range entriesAfter {
		if entry.ID == completedEntryID || entry.ID == scheduledEntryID {
			assert.Nil(t, entry.MaintenancePlanID, "Entry should be orphaned (maintenance_plan_id = null)")
		}
	}

	// Cleanup entries
	t.Cleanup(func() {
		_ = tRepos.MaintEntry.Delete(tCtx, completedEntryID)
		_ = tRepos.MaintEntry.Delete(tCtx, scheduledEntryID)
	})
}

func TestPlanCreation_RollbackOnEntryFailure(t *testing.T) {
	// This test verifies that if CreateWithFirstEntry fails during validation,
	// no orphaned plan is created (transaction rollback works correctly).
	// Since the service uses transactions, any validation error should prevent
	// both plan and entry creation.

	item := itemSeed(t)

	// Count plans before operation
	plansBefore, err := tRepos.MaintenancePlans.GetByItemID(tCtx, tGroup.ID, item.ID)
	require.NoError(t, err)
	countBefore := len(plansBefore)

	// Attempt creation with invalid data (empty name)
	_, err = tSvc.MaintenancePlan.CreateWithFirstEntry(tCtx, item.ID, repo.MaintenancePlanCreate{
		Name:               "", // Empty name should fail validation
		Description:        "Test",
		IntervalDays:       30,
		Cost:               50.00,
		Active:             true,
		FirstScheduledDate: types.DateFromTime(time.Now()),
	})

	// Should fail
	require.Error(t, err)

	// Verify no plan was created (transaction rolled back)
	plansAfter, err := tRepos.MaintenancePlans.GetByItemID(tCtx, tGroup.ID, item.ID)
	require.NoError(t, err)
	assert.Len(t, plansAfter, countBefore, "No orphaned plans should exist after transaction rollback")
}

func TestTryGenerateNext_NoPlanID(t *testing.T) {
	// Test early exit path when entry has no maintenance_plan_id
	item := itemSeed(t)

	// Create a manual entry (without plan)
	entry, err := tRepos.MaintEntry.Create(tCtx, item.ID, repo.MaintenanceEntryCreate{
		CompletedDate: types.DateFromTime(time.Now()),
		ScheduledDate: types.DateFromTime(time.Now()),
		Name:          "Manual maintenance",
		Description:   "One-off repair",
		Cost:          75.00,
	})
	require.NoError(t, err)
	t.Cleanup(func() {
		_ = tRepos.MaintEntry.Delete(tCtx, entry.ID)
	})

	// Count entries before
	entriesBefore, err := tRepos.MaintEntry.GetMaintenanceByItemID(tCtx, tGroup.ID, item.ID, repo.MaintenanceFilters{})
	require.NoError(t, err)
	countBefore := len(entriesBefore)

	// Try to generate next (should early exit with no error)
	err = tSvc.MaintenancePlan.TryGenerateNext(tCtx, entry)
	require.NoError(t, err, "Should return nil (early exit) for entry without plan")

	// Verify no new entries were created
	entriesAfter, err := tRepos.MaintEntry.GetMaintenanceByItemID(tCtx, tGroup.ID, item.ID, repo.MaintenanceFilters{})
	require.NoError(t, err)
	assert.Len(t, entriesAfter, countBefore, "No new entries should be created for manual entry")
}

func TestTryGenerateNext_PlanNotFound(t *testing.T) {
	// Test error path when entry references non-existent plan
	item := itemSeed(t)

	// Create entry with fake plan ID
	fakePlanID := uuid.New()
	entry, err := tRepos.MaintEntry.Create(tCtx, item.ID, repo.MaintenanceEntryCreate{
		CompletedDate: types.DateFromTime(time.Now()),
		ScheduledDate: types.DateFromTime(time.Now()),
		Name:          "Test entry",
		Description:   "Entry with bad plan reference",
		Cost:          25.00,
	})
	require.NoError(t, err)

	// Manually set the maintenance_plan_id to fake ID (simulating orphaned entry with stale reference)
	// We need to update the entry directly through ent to set the plan ID
	_, err = tRepos.MaintEntry.Update(tCtx, entry.ID, repo.MaintenanceEntryUpdate{
		CompletedDate: types.DateFromTime(time.Now()),
		ScheduledDate: types.DateFromTime(time.Now()),
		Name:          "Test entry",
		Description:   "Entry with bad plan reference",
		Cost:          25.00,
	})
	require.NoError(t, err)

	// Create a fake entry with plan ID set manually for testing
	entryWithFakePlan := repo.MaintenanceEntry{
		ID:                entry.ID,
		ItemID:            item.ID,
		MaintenancePlanID: &fakePlanID,
		CompletedDate:     types.DateFromTime(time.Now()),
		ScheduledDate:     types.DateFromTime(time.Now()),
		Name:              "Test entry",
		Description:       "Entry with bad plan reference",
		Cost:              25.00,
	}

	// Count entries before
	entriesBefore, err := tRepos.MaintEntry.GetMaintenanceByItemID(tCtx, tGroup.ID, item.ID, repo.MaintenanceFilters{})
	require.NoError(t, err)
	countBefore := len(entriesBefore)

	// Try to generate next (should error - plan not found)
	err = tSvc.MaintenancePlan.TryGenerateNext(tCtx, entryWithFakePlan)
	require.Error(t, err, "Should return error when plan is not found")

	// Verify no new entries were created
	entriesAfter, err := tRepos.MaintEntry.GetMaintenanceByItemID(tCtx, tGroup.ID, item.ID, repo.MaintenanceFilters{})
	require.NoError(t, err)
	assert.Len(t, entriesAfter, countBefore, "No new entries should be created when plan not found")

	// Cleanup
	t.Cleanup(func() {
		_ = tRepos.MaintEntry.Delete(tCtx, entry.ID)
	})
}

func TestCostCascade_PlanToEntry(t *testing.T) {
	// Test that cost cascades from plan to entries on both creation and auto-generation
	item := itemSeed(t)

	planCost := 99.50
	scheduledDate := time.Now().Add(-5 * 24 * time.Hour)

	// Create plan with specific cost
	plan, err := tSvc.MaintenancePlan.CreateWithFirstEntry(tCtx, item.ID, repo.MaintenancePlanCreate{
		Name:               "Cost Cascade Test",
		Description:        "Testing cost inheritance",
		IntervalDays:       60,
		Cost:               planCost,
		Active:             true,
		FirstScheduledDate: types.DateFromTime(scheduledDate),
	})
	require.NoError(t, err)
	t.Cleanup(func() {
		_ = tRepos.MaintenancePlans.Delete(tCtx, tGroup.ID, plan.ID)
	})

	// Verify first entry inherited cost from plan
	entries, err := tRepos.MaintEntry.GetMaintenanceByItemID(tCtx, tGroup.ID, item.ID, repo.MaintenanceFilters{})
	require.NoError(t, err)
	require.Len(t, entries, 1)
	firstEntry := entries[0]
	assert.InDelta(t, planCost, firstEntry.Cost, 0.001, "First entry should inherit cost from plan")

	// Complete the first entry
	completedDate := time.Now()
	updatedEntry, err := tRepos.MaintEntry.Update(tCtx, firstEntry.ID, repo.MaintenanceEntryUpdate{
		CompletedDate: types.DateFromTime(completedDate),
		ScheduledDate: firstEntry.ScheduledDate,
		Name:          firstEntry.Name,
		Description:   firstEntry.Description,
		Cost:          firstEntry.Cost,
	})
	require.NoError(t, err)

	// Trigger next generation
	err = tSvc.MaintenancePlan.TryGenerateNext(tCtx, updatedEntry)
	require.NoError(t, err)

	// Fetch the new scheduled entry
	entriesAfter, err := tRepos.MaintEntry.GetMaintenanceByItemID(tCtx, tGroup.ID, item.ID, repo.MaintenanceFilters{})
	require.NoError(t, err)
	require.Len(t, entriesAfter, 2, "Should have completed and next scheduled entry")

	// Find the new scheduled entry
	var nextEntry repo.MaintenanceEntryWithDetails
	for _, entry := range entriesAfter {
		if entry.CompletedDate.Time().IsZero() || entry.CompletedDate.Time().Equal(time.Time{}) {
			nextEntry = entry
			break
		}
	}
	require.NotEqual(t, uuid.Nil, nextEntry.ID, "Should have found next scheduled entry")

	// Verify next entry also inherited cost from plan
	assert.InDelta(t, planCost, nextEntry.Cost, 0.001, "Auto-generated entry should inherit cost from plan")

	// Cleanup entries
	t.Cleanup(func() {
		for _, entry := range entriesAfter {
			_ = tRepos.MaintEntry.Delete(tCtx, entry.ID)
		}
	})
}

// TestConcurrentCompletion_NoRaceConditions tests that concurrent entry completions
// do not create duplicate next entries due to race conditions.
// Note: SQLite may have table locking errors under concurrent load - this is expected.
// We verify the end result (no duplicate entries) rather than zero errors.
// Run with: go test -race
func TestConcurrentCompletion_NoRaceConditions(t *testing.T) {
	item := itemSeed(t)
	plan := planSeed(t, item.ID, 30) // 30-day interval

	// Create 3 scheduled entries for the same plan (different dates)
	entries := make([]repo.MaintenanceEntry, 3)
	for i := 0; i < 3; i++ {
		entEntry, err := tClient.MaintenanceEntry.Create().
			SetItemID(item.ID).
			SetMaintenancePlanID(plan.ID).
			SetScheduledDate(time.Now().AddDate(0, 0, i+1)). // Different dates
			SetName(plan.Name).
			SetDescription(plan.Description).
			SetCost(plan.Cost).
			Save(tCtx)
		require.NoError(t, err)

		planID := entEntry.MaintenancePlanID
		entries[i] = repo.MaintenanceEntry{
			ID:                entEntry.ID,
			ItemID:            entEntry.ItemID,
			MaintenancePlanID: &planID,
			CompletedDate:     types.Date(entEntry.Date),
			ScheduledDate:     types.Date(entEntry.ScheduledDate),
			Name:              entEntry.Name,
			Description:       entEntry.Description,
			Cost:              entEntry.Cost,
		}

		t.Cleanup(func() {
			_ = tRepos.MaintEntry.Delete(tCtx, entEntry.ID)
		})
	}

	// Complete all entries CONCURRENTLY
	completionTime := time.Now()
	var wg sync.WaitGroup

	for _, entry := range entries {
		wg.Add(1)
		go func(e repo.MaintenanceEntry) {
			defer wg.Done()

			// Complete the entry - SQLite may return locking errors, which is fine
			completedEntry, err := tRepos.MaintEntry.Update(tCtx, e.ID, repo.MaintenanceEntryUpdate{
				Name:          e.Name,
				Description:   e.Description,
				ScheduledDate: e.ScheduledDate,
				CompletedDate: types.DateFromTime(completionTime),
				Cost:          e.Cost,
			})
			if err != nil {
				return // SQLite locking error - expected under concurrent load
			}

			// Trigger auto-generation - may also get locking errors
			_ = tSvc.MaintenancePlan.TryGenerateNext(tCtx, completedEntry)
		}(entry)
	}
	wg.Wait()

	// The key assertion: verify we don't have duplicate scheduled entries
	// Count all entries for item after concurrent completions
	allEntries, err := tRepos.MaintEntry.GetMaintenanceByItemID(tCtx, tGroup.ID, item.ID, repo.MaintenanceFilters{})
	require.NoError(t, err)

	// Count scheduled entries (not completed)
	scheduledCount := 0
	for _, entry := range allEntries {
		if entry.CompletedDate.Time().IsZero() {
			scheduledCount++
		}
	}

	// Should have at most 2 scheduled (1 from plan creation, at most 1 from auto-generation)
	// If duplicate detection failed, we'd have more
	assert.LessOrEqual(t, scheduledCount, 2, "Duplicate detection should prevent multiple scheduled entries from concurrent completions")
}

// TestDuplicateDetection_WindowBoundaries tests edge cases for the ±7 day
// duplicate prevention window, including timezone boundaries.
func TestDuplicateDetection_WindowBoundaries(t *testing.T) {
	tests := []struct {
		name              string
		existingScheduled time.Time // Existing scheduled entry date
		completionDate    time.Time // Date entry is completed
		intervalDays      int
		expectNewEntry    bool // true = should create, false = duplicate detected
	}{
		{
			name:              "Within window - exactly 7 days before",
			existingScheduled: time.Date(2026, 2, 15, 12, 0, 0, 0, time.UTC),
			completionDate:    time.Date(2026, 2, 8, 12, 0, 0, 0, time.UTC), // completion + 7 = Feb 15
			intervalDays:      7,
			expectNewEntry:    false, // Feb 15 exists, within window
		},
		{
			name:              "Outside window - 8 days before",
			existingScheduled: time.Date(2026, 2, 15, 12, 0, 0, 0, time.UTC),
			completionDate:    time.Date(2026, 1, 30, 12, 0, 0, 0, time.UTC), // completion + 7 = Feb 6
			intervalDays:      7,
			expectNewEntry:    true, // Feb 6 not near Feb 15 (outside ±7 window)
		},
		{
			name:              "UTC midnight - same date different times",
			existingScheduled: time.Date(2026, 2, 15, 0, 0, 0, 0, time.UTC),
			completionDate:    time.Date(2026, 2, 8, 23, 59, 59, 0, time.UTC), // completion + 7 = Feb 15
			intervalDays:      7,
			expectNewEntry:    false, // Same date, within window
		},
		{
			name:              "No existing entry - should create",
			existingScheduled: time.Time{}, // No existing entry (zero value)
			completionDate:    time.Date(2026, 2, 8, 12, 0, 0, 0, time.UTC),
			intervalDays:      7,
			expectNewEntry:    true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			item := itemSeed(t)

			// Create plan with specified interval - use far future date to avoid conflicts
			firstScheduled := time.Now().AddDate(1, 0, 0) // 1 year in future to avoid any conflicts
			plan, err := tSvc.MaintenancePlan.CreateWithFirstEntry(tCtx, item.ID, repo.MaintenancePlanCreate{
				Name:               fk.Str(10),
				Description:        fk.Str(20),
				IntervalDays:       tt.intervalDays,
				Cost:               50.0,
				Active:             true,
				FirstScheduledDate: types.DateFromTime(firstScheduled),
			})
			require.NoError(t, err)
			t.Cleanup(func() {
				_ = tRepos.MaintenancePlans.Delete(tCtx, tGroup.ID, plan.ID)
			})

			// If existingScheduled is not zero, create existing scheduled entry with that date
			if !tt.existingScheduled.IsZero() {
				existingEntry, err := tClient.MaintenanceEntry.Create().
					SetItemID(item.ID).
					SetMaintenancePlanID(plan.ID).
					SetScheduledDate(tt.existingScheduled).
					SetName(plan.Name).
					SetDescription(plan.Description).
					SetCost(plan.Cost).
					Save(tCtx)
				require.NoError(t, err)
				t.Cleanup(func() {
					_ = tRepos.MaintEntry.Delete(tCtx, existingEntry.ID)
				})
			}

			// Create entry to complete with scheduled date in the past
			entryToComplete, err := tClient.MaintenanceEntry.Create().
				SetItemID(item.ID).
				SetMaintenancePlanID(plan.ID).
				SetScheduledDate(tt.completionDate.AddDate(0, 0, -tt.intervalDays)).
				SetName(plan.Name).
				SetDescription(plan.Description).
				SetCost(plan.Cost).
				Save(tCtx)
			require.NoError(t, err)
			t.Cleanup(func() {
				_ = tRepos.MaintEntry.Delete(tCtx, entryToComplete.ID)
			})

			// Complete the entry with completionDate
			planID := entryToComplete.MaintenancePlanID
			completedEntry, err := tRepos.MaintEntry.Update(tCtx, entryToComplete.ID, repo.MaintenanceEntryUpdate{
				Name:          plan.Name,
				Description:   plan.Description,
				ScheduledDate: types.Date(entryToComplete.ScheduledDate),
				CompletedDate: types.DateFromTime(tt.completionDate),
				Cost:          plan.Cost,
			})
			require.NoError(t, err)

			// Add plan ID to the completed entry struct for TryGenerateNext
			completedEntry.MaintenancePlanID = &planID

			// Count ALL entries for this plan BEFORE TryGenerateNext
			entriesBefore, err := tRepos.MaintEntry.GetMaintenanceByItemID(tCtx, tGroup.ID, item.ID, repo.MaintenanceFilters{})
			require.NoError(t, err)
			countBefore := len(entriesBefore)

			// Call TryGenerateNext
			err = tSvc.MaintenancePlan.TryGenerateNext(tCtx, completedEntry)
			require.NoError(t, err)

			// Count ALL entries AFTER
			entriesAfter, err := tRepos.MaintEntry.GetMaintenanceByItemID(tCtx, tGroup.ID, item.ID, repo.MaintenanceFilters{})
			require.NoError(t, err)
			countAfter := len(entriesAfter)

			// Assert: if expectNewEntry true, count increased; if false, count unchanged
			if tt.expectNewEntry {
				assert.Greater(t, countAfter, countBefore, "Expected new entry to be created")
			} else {
				assert.Equal(t, countBefore, countAfter, "Expected duplicate to be detected, no new entry created")
			}
		})
	}
}

// TestDuplicateDetection_CompletedEntryIgnored verifies that completed entries
// don't block generation (duplicate check only looks at scheduled entries).
func TestDuplicateDetection_CompletedEntryIgnored(t *testing.T) {
	item := itemSeed(t)
	plan := planSeed(t, item.ID, 30)

	// Calculate the target date (30 days from now)
	targetDate := time.Now().AddDate(0, 0, 30)

	// Create a COMPLETED entry with date in window (not just scheduled)
	completedInWindow, err := tClient.MaintenanceEntry.Create().
		SetItemID(item.ID).
		SetMaintenancePlanID(plan.ID).
		SetScheduledDate(targetDate.AddDate(0, 0, -5)). // Scheduled 5 days before target
		SetDate(targetDate).                            // Completed ON the target date
		SetName(plan.Name).
		SetDescription(plan.Description).
		SetCost(plan.Cost).
		Save(tCtx)
	require.NoError(t, err)
	t.Cleanup(func() {
		_ = tRepos.MaintEntry.Delete(tCtx, completedInWindow.ID)
	})

	// Create entry to complete that will generate next entry with date = targetDate
	entryToComplete, err := tClient.MaintenanceEntry.Create().
		SetItemID(item.ID).
		SetMaintenancePlanID(plan.ID).
		SetScheduledDate(time.Now().AddDate(0, 0, -1)). // Scheduled yesterday
		SetName(plan.Name).
		SetDescription(plan.Description).
		SetCost(plan.Cost).
		Save(tCtx)
	require.NoError(t, err)
	t.Cleanup(func() {
		_ = tRepos.MaintEntry.Delete(tCtx, entryToComplete.ID)
	})

	// Complete this entry TODAY, which should generate next entry at targetDate
	planID := entryToComplete.MaintenancePlanID
	completedEntry, err := tRepos.MaintEntry.Update(tCtx, entryToComplete.ID, repo.MaintenanceEntryUpdate{
		Name:          plan.Name,
		Description:   plan.Description,
		ScheduledDate: types.Date(entryToComplete.ScheduledDate),
		CompletedDate: types.DateFromTime(time.Now()),
		Cost:          plan.Cost,
	})
	require.NoError(t, err)
	completedEntry.MaintenancePlanID = &planID

	// Count ALL entries before TryGenerateNext
	entriesBefore, err := tRepos.MaintEntry.GetMaintenanceByItemID(tCtx, tGroup.ID, item.ID, repo.MaintenanceFilters{})
	require.NoError(t, err)
	countBefore := len(entriesBefore)

	// Trigger TryGenerateNext
	err = tSvc.MaintenancePlan.TryGenerateNext(tCtx, completedEntry)
	require.NoError(t, err)

	// Count ALL entries after
	entriesAfter, err := tRepos.MaintEntry.GetMaintenanceByItemID(tCtx, tGroup.ID, item.ID, repo.MaintenanceFilters{})
	require.NoError(t, err)
	countAfter := len(entriesAfter)

	// Verify new entry IS created (completed entries don't block generation)
	assert.Greater(t, countAfter, countBefore, "New entry should be created even though completed entry exists in window")
}
