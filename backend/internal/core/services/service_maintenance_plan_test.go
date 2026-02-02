package services

import (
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
		name        string
		intervalDays int
		planName     string
		expectError bool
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
				assert.Error(t, err, tt.description)

				// Verify neither plan nor entry was created (atomic rollback)
				plansAfter, err := tRepos.MaintenancePlans.GetByItemID(tCtx, tGroup.ID, item.ID)
				require.NoError(t, err)
				assert.Equal(t, countPlansBefore, len(plansAfter), "Plan count should be unchanged after error")

				entriesAfter, err := tRepos.MaintEntry.GetMaintenanceByItemID(tCtx, tGroup.ID, item.ID, repo.MaintenanceFilters{})
				require.NoError(t, err)
				assert.Equal(t, countEntriesBefore, len(entriesAfter), "Entry count should be unchanged after error")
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
				assert.Equal(t, countPlansBefore+1, len(plansAfter), "Plan should be created")

				entriesAfter, err := tRepos.MaintEntry.GetMaintenanceByItemID(tCtx, tGroup.ID, item.ID, repo.MaintenanceFilters{})
				require.NoError(t, err)
				assert.Equal(t, countEntriesBefore+1, len(entriesAfter), "Entry should be created atomically with plan")

				// Verify entry has correct data
				assert.Equal(t, tt.planName, entriesAfter[0].Name, "Entry should inherit plan name")
				assert.Equal(t, 99.99, entriesAfter[0].Cost, "Entry should inherit plan cost")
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
		assert.Equal(t, 25.50, nextEntry.Cost)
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
	assert.Error(t, err, "Plan should be deleted")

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
