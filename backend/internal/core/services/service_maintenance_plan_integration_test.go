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

// TestMaintenancePlan_FullLifecycle exercises the complete happy path:
// create plan -> complete entry -> auto-generate next -> deactivate -> no more generation
func TestMaintenancePlan_FullLifecycle(t *testing.T) {
	// Step 1: Create item
	item := itemSeed(t)

	// Step 2: Create plan via service (which creates first entry)
	scheduledDate := time.Now().AddDate(0, 0, 90) // 90 days from now
	plan, err := tSvc.MaintenancePlan.CreateWithFirstEntry(tCtx, item.ID, repo.MaintenancePlanCreate{
		Name:               "Change Air Filter",
		Description:        "Replace HVAC air filter",
		IntervalDays:       90,
		Cost:               15.00,
		Active:             true,
		FirstScheduledDate: types.DateFromTime(scheduledDate),
	})
	require.NoError(t, err)
	t.Cleanup(func() {
		_ = tRepos.MaintenancePlans.Delete(tCtx, tGroup.ID, plan.ID)
	})

	// Step 3: Verify plan exists
	foundPlan, err := tRepos.MaintenancePlans.GetOne(tCtx, tGroup.ID, plan.ID)
	require.NoError(t, err)
	assert.Equal(t, "Change Air Filter", foundPlan.Name)
	assert.Equal(t, 90, foundPlan.IntervalDays)
	assert.InDelta(t, 15.00, foundPlan.Cost, 0.001)
	assert.True(t, foundPlan.Active)

	// Step 4: Verify first entry exists
	entries, err := tRepos.MaintEntry.GetMaintenanceByItemID(tCtx, tGroup.ID, item.ID, repo.MaintenanceFilters{})
	require.NoError(t, err)
	require.Len(t, entries, 1, "Should have first entry from CreateWithFirstEntry")

	firstEntry := entries[0]
	assert.Equal(t, "Change Air Filter", firstEntry.Name)
	assert.InDelta(t, 15.00, firstEntry.Cost, 0.001)
	assert.NotNil(t, firstEntry.MaintenancePlanID)
	assert.Equal(t, plan.ID, *firstEntry.MaintenancePlanID)

	// Step 5: Mark entry as complete
	completionDate := time.Now()
	completedEntry, err := tRepos.MaintEntry.Update(tCtx, firstEntry.ID, repo.MaintenanceEntryUpdate{
		CompletedDate: types.DateFromTime(completionDate),
		ScheduledDate: firstEntry.ScheduledDate,
		Name:          firstEntry.Name,
		Description:   firstEntry.Description,
		Cost:          firstEntry.Cost,
	})
	require.NoError(t, err)

	// Step 6: Call TryGenerateNext to trigger auto-generation
	err = tSvc.MaintenancePlan.TryGenerateNext(tCtx, completedEntry)
	require.NoError(t, err)

	// Step 7: Verify NEW scheduled entry exists
	entriesAfterComplete, err := tRepos.MaintEntry.GetMaintenanceByItemID(tCtx, tGroup.ID, item.ID, repo.MaintenanceFilters{})
	require.NoError(t, err)
	require.Len(t, entriesAfterComplete, 2, "Should have completed entry + new scheduled entry")

	// Find the new scheduled entry
	var nextEntry repo.MaintenanceEntryWithDetails
	for _, e := range entriesAfterComplete {
		if e.CompletedDate.Time().IsZero() {
			nextEntry = e
			break
		}
	}
	require.NotEqual(t, uuid.Nil, nextEntry.ID, "Should have found next scheduled entry")

	// Verify next entry has correct data
	expectedNextDate := completionDate.AddDate(0, 0, 90)
	assert.WithinDuration(t, expectedNextDate, nextEntry.ScheduledDate.Time(), 24*time.Hour)
	assert.InDelta(t, 15.00, nextEntry.Cost, 0.001, "Cost should be inherited from plan")
	assert.Equal(t, plan.ID, *nextEntry.MaintenancePlanID)

	// Step 8: Deactivate plan
	activeFlag := false
	_, err = tRepos.MaintenancePlans.Update(tCtx, tGroup.ID, plan.ID, repo.MaintenancePlanUpdate{
		Active: &activeFlag,
	})
	require.NoError(t, err)

	// Step 9: Complete the next entry
	completedNextEntry, err := tRepos.MaintEntry.Update(tCtx, nextEntry.ID, repo.MaintenanceEntryUpdate{
		CompletedDate: types.DateFromTime(time.Now()),
		ScheduledDate: nextEntry.ScheduledDate,
		Name:          nextEntry.Name,
		Description:   nextEntry.Description,
		Cost:          nextEntry.Cost,
	})
	require.NoError(t, err)

	// Step 10: Call TryGenerateNext
	err = tSvc.MaintenancePlan.TryGenerateNext(tCtx, completedNextEntry)
	require.NoError(t, err)

	// Step 11: Verify NO new entry created (plan inactive)
	entriesFinal, err := tRepos.MaintEntry.GetMaintenanceByItemID(tCtx, tGroup.ID, item.ID, repo.MaintenanceFilters{})
	require.NoError(t, err)
	assert.Len(t, entriesFinal, 2, "Should still have 2 entries (no new generation for inactive plan)")

	// Verify both entries are completed
	completedCount := 0
	for _, e := range entriesFinal {
		if !e.CompletedDate.Time().IsZero() {
			completedCount++
		}
	}
	assert.Equal(t, 2, completedCount, "Both entries should be completed")
}

// TestMaintenancePlan_FullLifecycle_WithDeletion tests orphan entry behavior
func TestMaintenancePlan_FullLifecycle_WithDeletion(t *testing.T) {
	// Create item, plan, and multiple entries
	item := itemSeed(t)

	plan, err := tSvc.MaintenancePlan.CreateWithFirstEntry(tCtx, item.ID, repo.MaintenancePlanCreate{
		Name:               "Oil Change",
		Description:        "Change engine oil",
		IntervalDays:       90,
		Cost:               45.00,
		Active:             true,
		FirstScheduledDate: types.DateFromTime(time.Now().Add(-30 * 24 * time.Hour)),
	})
	require.NoError(t, err)

	// Get first entry and complete it
	entries, err := tRepos.MaintEntry.GetMaintenanceByItemID(tCtx, tGroup.ID, item.ID, repo.MaintenanceFilters{})
	require.NoError(t, err)
	require.Len(t, entries, 1)

	firstEntry := entries[0]
	completedEntry, err := tRepos.MaintEntry.Update(tCtx, firstEntry.ID, repo.MaintenanceEntryUpdate{
		CompletedDate: types.DateFromTime(time.Now().Add(-7 * 24 * time.Hour)),
		ScheduledDate: firstEntry.ScheduledDate,
		Name:          firstEntry.Name,
		Description:   firstEntry.Description,
		Cost:          firstEntry.Cost,
	})
	require.NoError(t, err)

	// Generate next entry
	err = tSvc.MaintenancePlan.TryGenerateNext(tCtx, completedEntry)
	require.NoError(t, err)

	// Verify we now have 2 entries
	entriesBeforeDelete, err := tRepos.MaintEntry.GetMaintenanceByItemID(tCtx, tGroup.ID, item.ID, repo.MaintenanceFilters{})
	require.NoError(t, err)
	require.Len(t, entriesBeforeDelete, 2)

	// Delete the plan
	err = tRepos.MaintenancePlans.Delete(tCtx, tGroup.ID, plan.ID)
	require.NoError(t, err)

	// Verify all entries still exist (orphaned)
	entriesAfterDelete, err := tRepos.MaintEntry.GetMaintenanceByItemID(tCtx, tGroup.ID, item.ID, repo.MaintenanceFilters{})
	require.NoError(t, err)
	assert.Len(t, entriesAfterDelete, 2, "Entries should be preserved after plan deletion")

	// Verify entries have nil MaintenancePlanID (orphaned via SetNull cascade)
	for _, e := range entriesAfterDelete {
		assert.Nil(t, e.MaintenancePlanID, "Entry should be orphaned (maintenance_plan_id = null)")
	}

	// Verify orphaned entries can still be completed
	for _, e := range entriesAfterDelete {
		if e.CompletedDate.Time().IsZero() {
			// Complete the orphaned scheduled entry
			_, err := tRepos.MaintEntry.Update(tCtx, e.ID, repo.MaintenanceEntryUpdate{
				CompletedDate: types.DateFromTime(time.Now()),
				ScheduledDate: e.ScheduledDate,
				Name:          e.Name,
				Description:   e.Description,
				Cost:          e.Cost,
			})
			require.NoError(t, err, "Should be able to complete orphaned entry")
		}
	}

	// Cleanup
	for _, e := range entriesAfterDelete {
		_ = tRepos.MaintEntry.Delete(tCtx, e.ID)
	}
}

// TestMaintenancePlan_ErrorScenarios covers error handling paths
func TestMaintenancePlan_ErrorScenarios(t *testing.T) {
	tests := []struct {
		name        string
		setup       func(t *testing.T) (uuid.UUID, repo.MaintenancePlanCreate)
		expectError bool
	}{
		{
			name: "Invalid item ID - not found",
			setup: func(t *testing.T) (uuid.UUID, repo.MaintenancePlanCreate) {
				return uuid.New(), repo.MaintenancePlanCreate{
					Name:               "Test",
					IntervalDays:       30,
					Active:             true,
					FirstScheduledDate: types.DateFromTime(time.Now().AddDate(0, 0, 30)),
				}
			},
			expectError: true,
		},
		{
			name: "Zero interval",
			setup: func(t *testing.T) (uuid.UUID, repo.MaintenancePlanCreate) {
				item := itemSeed(t)
				return item.ID, repo.MaintenancePlanCreate{
					Name:               "Test",
					IntervalDays:       0, // Invalid
					Active:             true,
					FirstScheduledDate: types.DateFromTime(time.Now().AddDate(0, 0, 30)),
				}
			},
			expectError: true,
		},
		{
			name: "Empty name",
			setup: func(t *testing.T) (uuid.UUID, repo.MaintenancePlanCreate) {
				item := itemSeed(t)
				return item.ID, repo.MaintenancePlanCreate{
					Name:               "", // Invalid
					IntervalDays:       30,
					Active:             true,
					FirstScheduledDate: types.DateFromTime(time.Now().AddDate(0, 0, 30)),
				}
			},
			expectError: true,
		},
		{
			name: "Valid plan creation",
			setup: func(t *testing.T) (uuid.UUID, repo.MaintenancePlanCreate) {
				item := itemSeed(t)
				return item.ID, repo.MaintenancePlanCreate{
					Name:               "Valid Plan",
					IntervalDays:       30,
					Active:             true,
					FirstScheduledDate: types.DateFromTime(time.Now().AddDate(0, 0, 30)),
				}
			},
			expectError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			itemID, planData := tt.setup(t)

			plan, err := tSvc.MaintenancePlan.CreateWithFirstEntry(tCtx, itemID, planData)

			if tt.expectError {
				assert.Error(t, err)
			} else {
				require.NoError(t, err)
				assert.NotEqual(t, uuid.Nil, plan.ID)
				t.Cleanup(func() {
					_ = tRepos.MaintenancePlans.Delete(tCtx, tGroup.ID, plan.ID)
				})
			}
		})
	}
}

// TestMaintenancePlan_UpdateErrors covers update error handling
func TestMaintenancePlan_UpdateErrors(t *testing.T) {
	t.Run("update non-existent plan", func(t *testing.T) {
		_, err := tRepos.MaintenancePlans.Update(tCtx, tGroup.ID, uuid.New(), repo.MaintenancePlanUpdate{
			Name: "Updated Name",
		})
		require.Error(t, err, "Should error when updating non-existent plan")
	})

	t.Run("update with valid data", func(t *testing.T) {
		item := itemSeed(t)
		plan := planSeed(t, item.ID, 30)

		newName := "Updated Plan Name"
		updatedPlan, err := tRepos.MaintenancePlans.Update(tCtx, tGroup.ID, plan.ID, repo.MaintenancePlanUpdate{
			Name: newName,
		})
		require.NoError(t, err)
		assert.Equal(t, newName, updatedPlan.Name)
	})
}
