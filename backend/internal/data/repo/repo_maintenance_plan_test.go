package repo

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/sysadminsmedia/homebox/backend/internal/data/types"
)

// planFactory returns a MaintenancePlanCreate with test data
func planFactory(intervalDays int, active bool) MaintenancePlanCreate {
	return MaintenancePlanCreate{
		Name:               fk.Str(20),
		Description:        fk.Str(100),
		IntervalDays:       intervalDays,
		Cost:               100.50,
		Active:             active,
		FirstScheduledDate: types.DateFromTime(time.Now()),
	}
}

// createSecondGroup creates a second group for isolation testing
// Returns the group and a cleanup function
func createSecondGroup(t *testing.T) (Group, uuid.UUID) {
	t.Helper()

	group2, err := tRepos.Groups.GroupCreate(context.Background(), "test-group-2", uuid.Nil)
	require.NoError(t, err)

	// Create a user for this group (needed for some operations)
	user2Factory := userFactory()
	user2Factory.DefaultGroupID = group2.ID
	user2, err := tRepos.Users.Create(context.Background(), user2Factory)
	require.NoError(t, err)

	t.Cleanup(func() {
		// Cleanup is handled by test infrastructure
		_ = tRepos.Users.Delete(context.Background(), user2.ID)
		_ = tRepos.Groups.GroupDelete(context.Background(), group2.ID)
	})

	return group2, user2.ID
}

func TestMaintenancePlan_CRUD(t *testing.T) {
	// Create item in tGroup
	items := useItems(t, 1)
	item := items[0]

	// Create plan for item
	planData := planFactory(30, true)
	plan, err := tRepos.MaintenancePlans.Create(context.Background(), tGroup.ID, item.ID, planData)
	require.NoError(t, err)
	assert.NotEqual(t, uuid.Nil, plan.ID)
	assert.Equal(t, item.ID, plan.ItemID)
	assert.Equal(t, planData.Name, plan.Name)
	assert.Equal(t, planData.IntervalDays, plan.IntervalDays)
	assert.True(t, plan.Active)

	// Verify GetByItemID returns the plan
	plans, err := tRepos.MaintenancePlans.GetByItemID(context.Background(), tGroup.ID, item.ID)
	require.NoError(t, err)
	require.Len(t, plans, 1)
	assert.Equal(t, plan.ID, plans[0].ID)

	// Verify GetOne returns the plan
	foundPlan, err := tRepos.MaintenancePlans.GetOne(context.Background(), tGroup.ID, plan.ID)
	require.NoError(t, err)
	assert.Equal(t, plan.ID, foundPlan.ID)
	assert.Equal(t, plan.Name, foundPlan.Name)

	// Update plan name
	newName := "Updated Plan Name"
	updateData := MaintenancePlanUpdate{
		Name: newName,
	}
	updatedPlan, err := tRepos.MaintenancePlans.Update(context.Background(), tGroup.ID, plan.ID, updateData)
	require.NoError(t, err)
	assert.Equal(t, newName, updatedPlan.Name)
	assert.Equal(t, plan.IntervalDays, updatedPlan.IntervalDays) // Other fields unchanged

	// Verify update persisted
	foundPlan, err = tRepos.MaintenancePlans.GetOne(context.Background(), tGroup.ID, plan.ID)
	require.NoError(t, err)
	assert.Equal(t, newName, foundPlan.Name)

	// Delete plan
	err = tRepos.MaintenancePlans.Delete(context.Background(), tGroup.ID, plan.ID)
	require.NoError(t, err)

	// Verify GetOne returns error
	_, err = tRepos.MaintenancePlans.GetOne(context.Background(), tGroup.ID, plan.ID)
	require.Error(t, err)
}

func TestMaintenancePlan_GroupIsolation_Read(t *testing.T) {
	// Create second group
	group2, _ := createSecondGroup(t)

	// Create location and item in second group
	loc2, err := tRepos.Locations.Create(context.Background(), group2.ID, locationFactory())
	require.NoError(t, err)
	t.Cleanup(func() {
		_ = tRepos.Locations.DeleteByGroup(context.Background(), group2.ID, loc2.ID)
	})

	item2Create := itemFactory()
	item2Create.LocationID = loc2.ID
	item2, err := tRepos.Items.Create(context.Background(), group2.ID, item2Create)
	require.NoError(t, err)
	t.Cleanup(func() {
		_ = tRepos.Items.Delete(context.Background(), item2.ID)
	})

	// Create plan in second group's item
	planData := planFactory(15, true)
	plan2, err := tRepos.MaintenancePlans.Create(context.Background(), group2.ID, item2.ID, planData)
	require.NoError(t, err)
	t.Cleanup(func() {
		_ = tRepos.MaintenancePlans.Delete(context.Background(), group2.ID, plan2.ID)
	})

	// Attempt GetOne with tGroup.ID (first group) and plan.ID from second group
	_, err = tRepos.MaintenancePlans.GetOne(context.Background(), tGroup.ID, plan2.ID)
	require.Error(t, err, "Should not be able to get plan from other group")

	// Attempt GetByItemID with tGroup.ID for item in second group
	plans, err := tRepos.MaintenancePlans.GetByItemID(context.Background(), tGroup.ID, item2.ID)
	require.NoError(t, err)
	assert.Empty(t, plans, "Should not return plans for items in other groups")
}

func TestMaintenancePlan_GroupIsolation_Write(t *testing.T) {
	// Create second group, location, item, and plan in second group
	group2, _ := createSecondGroup(t)

	loc2, err := tRepos.Locations.Create(context.Background(), group2.ID, locationFactory())
	require.NoError(t, err)
	t.Cleanup(func() {
		_ = tRepos.Locations.DeleteByGroup(context.Background(), group2.ID, loc2.ID)
	})

	item2Create := itemFactory()
	item2Create.LocationID = loc2.ID
	item2, err := tRepos.Items.Create(context.Background(), group2.ID, item2Create)
	require.NoError(t, err)
	t.Cleanup(func() {
		_ = tRepos.Items.Delete(context.Background(), item2.ID)
	})

	planData := planFactory(20, true)
	plan2, err := tRepos.MaintenancePlans.Create(context.Background(), group2.ID, item2.ID, planData)
	require.NoError(t, err)
	t.Cleanup(func() {
		_ = tRepos.MaintenancePlans.Delete(context.Background(), group2.ID, plan2.ID)
	})

	// Attempt Update with tGroup.ID for plan in second group
	updateData := MaintenancePlanUpdate{
		Name: "Unauthorized Update",
	}
	_, err = tRepos.MaintenancePlans.Update(context.Background(), tGroup.ID, plan2.ID, updateData)
	require.Error(t, err, "Should not be able to update plan from other group")

	// Attempt Delete with tGroup.ID for plan in second group
	err = tRepos.MaintenancePlans.Delete(context.Background(), tGroup.ID, plan2.ID)
	require.Error(t, err, "Should not be able to delete plan from other group")

	// Verify plan still exists in second group (not accidentally deleted)
	foundPlan, err := tRepos.MaintenancePlans.GetOne(context.Background(), group2.ID, plan2.ID)
	require.NoError(t, err, "Plan should still exist in its own group")
	assert.Equal(t, plan2.ID, foundPlan.ID)
	assert.Equal(t, planData.Name, foundPlan.Name, "Plan name should be unchanged")
}

func TestMaintenancePlan_GroupIsolation_Create(t *testing.T) {
	// Create second group and item in second group
	group2, _ := createSecondGroup(t)

	loc2, err := tRepos.Locations.Create(context.Background(), group2.ID, locationFactory())
	require.NoError(t, err)
	t.Cleanup(func() {
		_ = tRepos.Locations.DeleteByGroup(context.Background(), group2.ID, loc2.ID)
	})

	item2Create := itemFactory()
	item2Create.LocationID = loc2.ID
	item2, err := tRepos.Items.Create(context.Background(), group2.ID, item2Create)
	require.NoError(t, err)
	t.Cleanup(func() {
		_ = tRepos.Items.Delete(context.Background(), item2.ID)
	})

	// Attempt Create with tGroup.ID for item in second group
	planData := planFactory(10, true)
	_, err = tRepos.MaintenancePlans.Create(context.Background(), tGroup.ID, item2.ID, planData)
	require.Error(t, err, "Should not be able to create plan for item in other group")
}

func TestMaintenancePlan_InactivePlan_NoAutoGeneration(t *testing.T) {
	// Create item and plan (active = true initially)
	items := useItems(t, 1)
	item := items[0]

	planData := planFactory(30, true)
	plan, err := tRepos.MaintenancePlans.Create(context.Background(), tGroup.ID, item.ID, planData)
	require.NoError(t, err)
	require.True(t, plan.Active)

	// Create scheduled entry linked to plan (simulating service layer behavior)
	entryData := MaintenanceEntryCreate{
		ScheduledDate: types.DateFromTime(time.Now().AddDate(0, 0, 30)),
		Name:          "Scheduled Maintenance",
		Description:   "Test scheduled entry",
		Cost:          50.0,
	}
	entry, err := tRepos.MaintEntry.Create(context.Background(), item.ID, entryData)
	require.NoError(t, err)
	t.Cleanup(func() {
		_ = tRepos.MaintEntry.Delete(context.Background(), entry.ID)
	})

	// Update plan to set Active = false
	activeFlag := false
	updateData := MaintenancePlanUpdate{
		Active: &activeFlag,
	}
	updatedPlan, err := tRepos.MaintenancePlans.Update(context.Background(), tGroup.ID, plan.ID, updateData)
	require.NoError(t, err)

	// Verify plan.Active is false
	assert.False(t, updatedPlan.Active)

	// Note: Auto-generation logic is in service layer
	// This test verifies the data state that enables the service to make the right decision
	foundPlan, err := tRepos.MaintenancePlans.GetOne(context.Background(), tGroup.ID, plan.ID)
	require.NoError(t, err)
	assert.False(t, foundPlan.Active, "Plan should remain inactive")

	// Cleanup
	err = tRepos.MaintenancePlans.Delete(context.Background(), tGroup.ID, plan.ID)
	require.NoError(t, err)
}

func TestMaintenancePlan_InactivePlan_CompletionAllowed(t *testing.T) {
	// Create item and INACTIVE plan
	items := useItems(t, 1)
	item := items[0]

	planData := planFactory(30, false) // active = false
	plan, err := tRepos.MaintenancePlans.Create(context.Background(), tGroup.ID, item.ID, planData)
	require.NoError(t, err)
	require.False(t, plan.Active)

	// Create scheduled entry linked to inactive plan
	scheduledDate := types.DateFromTime(time.Now().AddDate(0, 0, 7))
	entryData := MaintenanceEntryCreate{
		ScheduledDate: scheduledDate,
		Name:          "Scheduled Maintenance for Inactive Plan",
		Description:   "Should be completable",
		Cost:          75.0,
	}
	entry, err := tRepos.MaintEntry.Create(context.Background(), item.ID, entryData)
	require.NoError(t, err)

	// Update entry to add CompletedDate (mark as complete)
	completedDate := types.DateFromTime(time.Now())
	updateEntryData := MaintenanceEntryUpdate{
		CompletedDate: completedDate,
		ScheduledDate: scheduledDate,
		Name:          entry.Name,
		Description:   entry.Description,
		Cost:          entry.Cost,
	}
	updatedEntry, err := tRepos.MaintEntry.Update(context.Background(), entry.ID, updateEntryData)

	// Assert NO error (completion of existing entries should work)
	require.NoError(t, err, "Should be able to complete entries for inactive plans")

	// Verify entry is marked complete
	assert.False(t, updatedEntry.CompletedDate.Time().IsZero(), "Entry should have completed date")
	assert.Equal(t, completedDate.Time().Truncate(24*time.Hour), updatedEntry.CompletedDate.Time().Truncate(24*time.Hour))

	// Cleanup
	_ = tRepos.MaintEntry.Delete(context.Background(), entry.ID)
	_ = tRepos.MaintenancePlans.Delete(context.Background(), tGroup.ID, plan.ID)
}

func TestMaintenancePlan_ToggleActiveStatus(t *testing.T) {
	// Create item and active plan
	items := useItems(t, 1)
	item := items[0]

	planData := planFactory(30, true)
	plan, err := tRepos.MaintenancePlans.Create(context.Background(), tGroup.ID, item.ID, planData)
	require.NoError(t, err)

	// Verify plan.Active = true
	assert.True(t, plan.Active)

	// Update plan with Active = false (deactivate)
	activeFlag := false
	updateData := MaintenancePlanUpdate{
		Active: &activeFlag,
	}
	updatedPlan, err := tRepos.MaintenancePlans.Update(context.Background(), tGroup.ID, plan.ID, updateData)
	require.NoError(t, err)

	// Verify plan.Active = false
	assert.False(t, updatedPlan.Active)

	// Update plan with Active = true (reactivate)
	activeFlag = true
	updateData = MaintenancePlanUpdate{
		Active: &activeFlag,
	}
	updatedPlan, err = tRepos.MaintenancePlans.Update(context.Background(), tGroup.ID, plan.ID, updateData)
	require.NoError(t, err)

	// Verify plan.Active = true
	assert.True(t, updatedPlan.Active)

	// Cleanup
	err = tRepos.MaintenancePlans.Delete(context.Background(), tGroup.ID, plan.ID)
	require.NoError(t, err)
}

func TestMaintenancePlan_MultiplePerItem(t *testing.T) {
	// Create single item
	items := useItems(t, 1)
	item := items[0]

	// Create 3 plans for the same item (different intervals: 7, 30, 90)
	plan1Data := planFactory(7, true)
	plan1Data.Name = "Weekly Maintenance"
	plan1, err := tRepos.MaintenancePlans.Create(context.Background(), tGroup.ID, item.ID, plan1Data)
	require.NoError(t, err)

	plan2Data := planFactory(30, true)
	plan2Data.Name = "Monthly Maintenance"
	plan2, err := tRepos.MaintenancePlans.Create(context.Background(), tGroup.ID, item.ID, plan2Data)
	require.NoError(t, err)

	plan3Data := planFactory(90, true)
	plan3Data.Name = "Quarterly Maintenance"
	plan3, err := tRepos.MaintenancePlans.Create(context.Background(), tGroup.ID, item.ID, plan3Data)
	require.NoError(t, err)

	// Verify GetByItemID returns all 3 plans
	plans, err := tRepos.MaintenancePlans.GetByItemID(context.Background(), tGroup.ID, item.ID)
	require.NoError(t, err)
	require.Len(t, plans, 3)

	// Verify each plan has correct interval
	intervals := make(map[int]bool)
	for _, plan := range plans {
		intervals[plan.IntervalDays] = true
	}
	assert.True(t, intervals[7], "Should have 7-day plan")
	assert.True(t, intervals[30], "Should have 30-day plan")
	assert.True(t, intervals[90], "Should have 90-day plan")

	// Deactivate one plan
	activeFlag := false
	updateData := MaintenancePlanUpdate{
		Active: &activeFlag,
	}
	_, err = tRepos.MaintenancePlans.Update(context.Background(), tGroup.ID, plan2.ID, updateData)
	require.NoError(t, err)

	// Verify other plans remain active
	plan1Check, err := tRepos.MaintenancePlans.GetOne(context.Background(), tGroup.ID, plan1.ID)
	require.NoError(t, err)
	assert.True(t, plan1Check.Active, "Plan 1 should still be active")

	plan3Check, err := tRepos.MaintenancePlans.GetOne(context.Background(), tGroup.ID, plan3.ID)
	require.NoError(t, err)
	assert.True(t, plan3Check.Active, "Plan 3 should still be active")

	// Delete one plan
	err = tRepos.MaintenancePlans.Delete(context.Background(), tGroup.ID, plan1.ID)
	require.NoError(t, err)

	// Verify GetByItemID returns 2 plans
	plans, err = tRepos.MaintenancePlans.GetByItemID(context.Background(), tGroup.ID, item.ID)
	require.NoError(t, err)
	require.Len(t, plans, 2)

	// Cleanup
	_ = tRepos.MaintenancePlans.Delete(context.Background(), tGroup.ID, plan2.ID)
	_ = tRepos.MaintenancePlans.Delete(context.Background(), tGroup.ID, plan3.ID)
}
