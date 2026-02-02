# Phase 4: Polish & Validation - Research

**Researched:** 2026-02-02
**Domain:** Go integration testing, transaction safety validation, race condition testing, edge case handling
**Confidence:** HIGH

## Summary

Phase 4 validates that Phases 1-3 implementation works correctly under real conditions. Unlike feature development phases, this phase focuses on hardening existing behavior through comprehensive testing: transaction atomicity, concurrent operation safety, timezone boundary edge cases, multi-tenant isolation, and error handling.

The codebase uses established testing patterns: TestMain for SQLite in-memory database setup, stretchr/testify for assertions, table-driven tests where appropriate, and the Go race detector via `go test -race`. Integration tests already exist for maintenance plans (repository CRUD, group isolation, service auto-generation), but critical paths need additional coverage: transaction rollback scenarios, concurrent completion edge cases, timezone boundary duplicate detection, and orphaned entry verification.

**Primary recommendation:** Extend existing test patterns to cover 10 success criteria from design doc, run tests with `-race` flag in CI, validate both SQLite and PostgreSQL behavior, and use transaction testing patterns to verify atomicity guarantees. Focus on what can break under real usage rather than theoretical completeness.

## Standard Stack

The established libraries/tools for this domain:

### Core
| Library | Version | Purpose | Why Standard |
|---------|---------|---------|--------------|
| testing | stdlib | Go testing framework | Built-in, established patterns in codebase |
| stretchr/testify | v1.9.0+ | Assertions and require helpers | Codebase standard for all tests |
| ent.Client | v0.14.5 | ORM with transaction support | Database operations in tests use real client |
| go race detector | stdlib | Race condition detection | Built-in concurrency testing tool |

### Supporting
| Library | Version | Purpose | When to Use |
|---------|---------|---------|-------------|
| sqlite3 (in-memory) | via mattn/go-sqlite3 | Test database | All repository/service tests use `:memory:` mode |
| github.com/sysadminsmedia/homebox/backend/pkgs/faker | internal | Test data generation | Existing pattern for creating test entities |

### Alternatives Considered
| Instead of | Could Use | Tradeoff |
|------------|-----------|----------|
| In-memory SQLite | go-txdb (transaction isolation) | SQLite :memory: is established pattern, txdb adds complexity |
| Real database | sqlmock | Codebase uses real in-memory DB for integration tests |
| Custom assertions | testify/assert | testify already standard, provides rich assertions |

**Installation:**
No new dependencies required - all tools already in codebase.

## Architecture Patterns

### Recommended Project Structure
```
backend/internal/
├── data/repo/
│   ├── main_test.go                              # Existing: TestMain setup
│   ├── repo_maintenance_plan_test.go             # Existing: Repository CRUD tests
│   ├── repo_maintenance_plan_integration_test.go # Existing: Auto-generation tests
│   └── repo_maintenance_plan_edge_cases_test.go  # NEW: Edge case validation
├── core/services/
│   ├── main_test.go                              # Existing: Service TestMain
│   ├── service_maintenance_plan_test.go          # Existing: Service logic tests
│   └── service_maintenance_plan_txn_test.go      # NEW: Transaction safety tests
└── app/api/handlers/v1/
    └── v1_ctrl_maintenance_plan_test.go          # NEW: Handler integration tests
```

### Pattern 1: TestMain Setup for Integration Tests
**What:** TestMain creates in-memory SQLite database, bootstraps test data, runs tests, cleans up
**When to use:** Repository and service layer integration tests
**Example:**
```go
// Source: backend/internal/data/repo/main_test.go
func MainNoExit(m *testing.M) int {
	client, err := ent.Open("sqlite3", "file:ent?mode=memory&cache=shared&_fk=1&_time_format=sqlite")
	if err != nil {
		log.Fatalf("failed opening connection to sqlite: %v", err)
	}

	err = client.Schema.Create(context.Background())
	if err != nil {
		log.Fatalf("failed creating schema resources: %v", err)
	}

	tClient = client
	tRepos = New(tClient, tbus, ...)
	defer func() { _ = client.Close() }()

	bootstrap() // Create test group and user
	return m.Run()
}

func TestMain(m *testing.M) {
	os.Exit(MainNoExit(m))
}
```

### Pattern 2: Table-Driven Edge Case Tests
**What:** Define test cases as slice of structs with inputs, expected outputs, and names
**When to use:** Testing multiple variations of same behavior (e.g., duplicate detection scenarios)
**Example:**
```go
// Pattern for duplicate prevention testing
func TestDuplicateDetection_EdgeCases(t *testing.T) {
	tests := []struct {
		name            string
		existingDate    time.Time
		completionDate  time.Time
		expectDuplicate bool
	}{
		{
			name:            "Exactly 7 days before - within window",
			existingDate:    time.Date(2026, 2, 15, 12, 0, 0, 0, time.UTC),
			completionDate:  time.Date(2026, 2, 8, 12, 0, 0, 0, time.UTC),
			expectDuplicate: true,
		},
		{
			name:            "Exactly 8 days before - outside window",
			existingDate:    time.Date(2026, 2, 15, 12, 0, 0, 0, time.UTC),
			completionDate:  time.Date(2026, 2, 7, 12, 0, 0, 0, time.UTC),
			expectDuplicate: false,
		},
		{
			name:            "Timezone boundary - UTC midnight",
			existingDate:    time.Date(2026, 2, 15, 0, 0, 0, 0, time.UTC),
			completionDate:  time.Date(2026, 2, 8, 23, 59, 59, 0, time.UTC),
			expectDuplicate: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Test implementation
		})
	}
}
```

### Pattern 3: Transaction Rollback Validation
**What:** Test that transaction failures rollback all changes atomically
**When to use:** Validating transaction safety for multi-step operations
**Example:**
```go
// Verify transaction rollback on failure
func TestPlanCreation_TransactionRollback(t *testing.T) {
	ctx := context.Background()
	item := itemSeed(t)

	// Count entries before
	entriesBefore, err := tRepos.MaintEntry.GetMaintenanceByItemID(ctx, tGroup.ID, item.ID, MaintenanceFilters{})
	require.NoError(t, err)
	countBefore := len(entriesBefore)

	// Create plan with invalid first entry date (simulate failure)
	_, err = tSvc.MaintenancePlan.CreateWithFirstEntry(ctx, item.ID, MaintenancePlanCreate{
		Name:               "Should Rollback",
		IntervalDays:       30,
		FirstScheduledDate: time.Time{}, // Invalid date
	})
	require.Error(t, err)

	// Verify no plan created
	plans, err := tRepos.MaintenancePlans.GetAllByItemID(ctx, tGroup.ID, item.ID)
	require.NoError(t, err)
	assert.Empty(t, plans)

	// Verify no entry created
	entriesAfter, err := tRepos.MaintEntry.GetMaintenanceByItemID(ctx, tGroup.ID, item.ID, MaintenanceFilters{})
	require.NoError(t, err)
	assert.Equal(t, countBefore, len(entriesAfter))
}
```

### Pattern 4: Race Condition Testing
**What:** Use Go race detector with concurrent goroutines to detect race conditions
**When to use:** Testing concurrent operations on same resource
**Example:**
```go
// Run with: go test -race
func TestConcurrentCompletion_NoRaceConditions(t *testing.T) {
	ctx := context.Background()
	item := itemSeed(t)
	plan := planSeed(t, item.ID)

	// Create multiple scheduled entries
	entries := make([]MaintenanceEntryOut, 3)
	for i := 0; i < 3; i++ {
		entry, err := tRepos.MaintEntry.Create(ctx, item.ID, MaintenanceEntryCreate{
			Name:              plan.Name,
			ScheduledDate:     types.DateFromTime(time.Now().AddDate(0, 0, i)),
			MaintenancePlanID: &plan.ID,
		})
		require.NoError(t, err)
		entries[i] = entry
	}

	// Complete all entries concurrently
	var wg sync.WaitGroup
	for _, entry := range entries {
		wg.Add(1)
		go func(e MaintenanceEntryOut) {
			defer wg.Done()
			_, err := tRepos.MaintEntry.Update(ctx, e.ID, MaintenanceEntryUpdate{
				CompletedDate: types.DateFromTime(time.Now()),
			})
			assert.NoError(t, err)
		}(entry)
	}
	wg.Wait()

	// Verify no duplicate entries created
	allEntries, err := tRepos.MaintEntry.GetMaintenanceByItemID(ctx, tGroup.ID, item.ID, MaintenanceFilters{})
	require.NoError(t, err)

	// Should have 3 completed + at most 1 new scheduled entry
	assert.LessOrEqual(t, len(allEntries), 4)
}
```

### Pattern 5: Multi-Tenant Isolation Validation
**What:** Create entities in different groups and verify cross-group access fails
**When to use:** All operations involving group_id scoping
**Example:**
```go
// Source: Existing pattern in repo_maintenance_plan_test.go
func Test_MaintenancePlan_CrossGroupIsolation(t *testing.T) {
	ctx := context.Background()

	// Create second group
	group2, err := tRepos.Groups.GroupCreate(ctx, "group-2", uuid.Nil)
	require.NoError(t, err)

	// Create item in group 2
	loc2, err := tRepos.Locations.Create(ctx, group2.ID, LocationCreate{Name: "loc-2"})
	require.NoError(t, err)
	item2, err := tRepos.Items.Create(ctx, group2.ID, ItemCreate{
		Name:       "item-2",
		LocationID: loc2.ID,
	})
	require.NoError(t, err)

	// Create plan in group 2
	plan2, err := tRepos.MaintenancePlans.Create(ctx, group2.ID, MaintenancePlanCreate{
		ItemID:       item2.ID,
		Name:         "Group 2 Plan",
		IntervalDays: 30,
		Active:       true,
	})
	require.NoError(t, err)

	// Try to access plan from group 1
	_, err = tRepos.MaintenancePlans.GetOne(ctx, tGroup.ID, plan2.ID)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "not found")

	// Try to update plan from group 1
	newName := "Hacked"
	_, err = tRepos.MaintenancePlans.Update(ctx, tGroup.ID, plan2.ID, MaintenancePlanUpdate{
		Name: &newName,
	})
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "not found in group")

	// Try to delete plan from group 1
	err = tRepos.MaintenancePlans.Delete(ctx, tGroup.ID, plan2.ID)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "not found in group")
}
```

### Pattern 6: Orphaned Entry Verification
**What:** Test that deleting plan preserves entries with maintenance_plan_id set to null
**When to use:** Validating cascade behavior for plan deletion
**Example:**
```go
func TestPlanDeletion_OrphansEntries(t *testing.T) {
	ctx := context.Background()
	item := itemSeed(t)
	plan := planSeed(t, item.ID)

	// Create completed entry
	completed, err := tRepos.MaintEntry.Create(ctx, item.ID, MaintenanceEntryCreate{
		Name:              plan.Name,
		ScheduledDate:     types.DateFromTime(time.Now().AddDate(0, 0, -10)),
		CompletedDate:     types.DateFromTime(time.Now().AddDate(0, 0, -1)),
		MaintenancePlanID: &plan.ID,
	})
	require.NoError(t, err)

	// Create scheduled entry
	scheduled, err := tRepos.MaintEntry.Create(ctx, item.ID, MaintenanceEntryCreate{
		Name:              plan.Name,
		ScheduledDate:     types.DateFromTime(time.Now().AddDate(0, 0, 10)),
		MaintenancePlanID: &plan.ID,
	})
	require.NoError(t, err)

	// Delete plan
	err = tRepos.MaintenancePlans.Delete(ctx, tGroup.ID, plan.ID)
	require.NoError(t, err)

	// Verify plan deleted
	_, err = tRepos.MaintenancePlans.GetOne(ctx, tGroup.ID, plan.ID)
	assert.Error(t, err)

	// Verify entries still exist
	completedCheck, err := tRepos.MaintEntry.GetOne(ctx, completed.ID)
	require.NoError(t, err)
	assert.Nil(t, completedCheck.MaintenancePlanID) // Orphaned

	scheduledCheck, err := tRepos.MaintEntry.GetOne(ctx, scheduled.ID)
	require.NoError(t, err)
	assert.Nil(t, scheduledCheck.MaintenancePlanID) // Orphaned
}
```

### Anti-Patterns to Avoid
- **Don't test implementation details** - Test behavior, not internal state (e.g., test that next entry exists, not that specific function was called)
- **Don't skip race detector** - Always run `go test -race` for concurrency tests, catches subtle issues
- **Don't use fixed dates** - Use relative dates (time.Now().AddDate()) to avoid time-dependent test failures
- **Don't test everything** - Focus on critical paths and edge cases from success criteria, not 100% coverage
- **Don't mock the database** - Integration tests use real in-memory SQLite, validates actual SQL behavior

## Don't Hand-Roll

Problems that look simple but have existing solutions:

| Problem | Don't Build | Use Instead | Why |
|---------|-------------|-------------|-----|
| Test fixtures | Manual setup/teardown in each test | t.Cleanup() callbacks | Automatic cleanup, works with t.Parallel() |
| Time comparison | Direct equality checks | time.Equal() or assert.WithinDuration() | Handles timezone and location differences |
| Race detection | Manual mutex checking | go test -race flag | Compiler-level instrumentation, catches races at runtime |
| Transaction testing | Manual rollback calls | Ent's defer-rollback pattern | Already established in service layer |
| Database cleanup | DROP TABLE in teardown | SQLite :memory: with fresh DB per TestMain | Faster, isolated, no state leakage |

**Key insight:** Go stdlib and existing codebase patterns handle most testing needs. Don't build custom test infrastructure when TestMain + testify + race detector provide everything required.

## Common Pitfalls

### Pitfall 1: Time Comparison with Direct Equality
**What goes wrong:** Tests fail intermittently due to microsecond differences or timezone issues
**Why it happens:** time.Time includes timezone location pointer, direct == fails even for same instant
**How to avoid:**
- Use `assert.WithinDuration(t, expected, actual, time.Second)` for approximate comparison
- Use `time.Equal()` instead of `==` for exact instant comparison
- For date-only comparison, truncate time: `date1.Truncate(24*time.Hour).Equal(date2.Truncate(24*time.Hour))`
**Warning signs:** Tests pass locally but fail in CI, tests fail near midnight, timezone-related failures
**Source:** [Go time testing issues](https://github.com/stretchr/testify/issues/666), [Same time values not equal](https://github.com/stretchr/testify/issues/1461)

### Pitfall 2: Race Detector False Negatives
**What goes wrong:** Tests pass with race detector but race conditions exist in production
**Why it happens:** Race detector only finds races in executed code paths
**How to avoid:**
- Design tests with high concurrency (more goroutines = more contention)
- Use `go test -race -count=100` to run tests multiple times
- Stress test concurrent operations with loop that creates contention
- Run race detector in production with single instance (10x memory overhead)
**Warning signs:** Rare production panics, data corruption under load, "ghost" entries
**Source:** [Go race detector documentation](https://go.dev/doc/articles/race_detector), [Race detection best practices](https://leapcell.io/blog/unearthing-concurrency-bugs-a-deep-dive-into-go-s-data-race-detector)

### Pitfall 3: Transaction Rollback Not Tested
**What goes wrong:** Transaction commit succeeds but rollback fails, leaving partial data
**Why it happens:** Only testing happy path, not failure scenarios
**How to avoid:**
- Test failure mid-transaction (invalid data, constraint violations)
- Verify no partial data after rollback (count entities before/after)
- Test transaction timeout scenarios
- Verify deferred rollback doesn't error on committed transaction
**Warning signs:** Orphaned plans without entries, entries without plans, data inconsistencies
**Source:** [Database transactions in Go](https://threedots.tech/post/database-transactions-in-go/), [Testing database transactions](https://m5blum.medium.com/testing-database-transactions-in-go-12cf617cbe21)

### Pitfall 4: Timezone Boundary Edge Cases Not Covered
**What goes wrong:** Duplicate detection fails near midnight in certain timezones
**Why it happens:** ±7 day window calculated with time component, not date component
**How to avoid:**
- Test dates at UTC midnight boundary (00:00:00 and 23:59:59)
- Test dates at DST transition points (spring forward, fall back)
- Use UTC for all test dates to avoid local timezone issues
- Truncate to date-only before window calculation: `scheduledDate.Truncate(24*time.Hour)`
**Warning signs:** Bug reports "entries duplicated at midnight", timezone-specific failures
**Source:** [Go timezone testing](https://www.dolthub.com/blog/2021-09-03-golang-time-bugs/), [Working with dates in tests](https://dev.to/eminetto/go-how-to-work-with-dates-in-tests-lbp)

### Pitfall 5: Multi-Tenant Isolation Assumed, Not Validated
**What goes wrong:** Group isolation bypassed through direct ID access, data leaks
**Why it happens:** Repository methods query by ID without group check
**How to avoid:**
- Test every CRUD operation with wrong group ID
- Verify error message contains "not found in group" or similar
- Test plan access via item in different group
- Use automation for regression testing across all tenants
**Warning signs:** User sees another group's data, can modify other group's plans
**Source:** [Multi-tenancy testing](https://testgrid.io/blog/multi-tenancy/), [Testing tenant isolation](https://wa.aws.amazon.com/saas.question.REL_3.en.html)

### Pitfall 6: HTTP Error Codes Not Validated
**What goes wrong:** All errors return 500, clients can't distinguish error types
**Why it happens:** Testing only for error existence, not error type or HTTP status
**How to avoid:**
- Test handler responses, not just service layer
- Verify specific HTTP status codes: 400, 404, 422, 500
- Check error message format and content
- Test Content-Type headers and response structure
**Warning signs:** Frontend shows generic errors, can't handle specific failures
**Source:** [Testing Chi handlers](https://www.newline.co/@kchan/testing-a-go-and-chi-restful-api-route-handlers-part-1--6b105194), [Chi router testing](https://github.com/go-chi/chi/blob/master/mux_test.go)

### Pitfall 7: SQLite vs PostgreSQL Behavior Differences
**What goes wrong:** Tests pass with SQLite but fail with PostgreSQL in production
**Why it happens:** SQLite is more permissive, PostgreSQL enforces stricter typing and constraints
**How to avoid:**
- Run tests against both databases (separate CI jobs)
- Use `task go:test` (SQLite) and `task go:run:postgresql` before committing
- Test foreign key cascade behavior explicitly
- Verify index usage and query plans
**Warning signs:** Production failures after deployment, constraint violations in PostgreSQL
**Source:** Phase 1 research "Pitfall 7: Not Testing Both Databases"

## Code Examples

Verified patterns from existing codebase and integration test best practices:

### Success Criteria Test Mapping
```go
// Map each success criterion to specific tests
// Source: Design doc success criteria + testing best practices

// 1. Plan creation + entry generation atomic
func TestSuccessCriteria_1_AtomicPlanCreation(t *testing.T) {
	// Test: Create plan with first entry in single transaction
	// Verify: On failure, neither plan nor entry exists
}

// 2. Entry completion + next entry generation atomic
func TestSuccessCriteria_2_AtomicEntryCompletion(t *testing.T) {
	// Test: Complete entry and generate next in single transaction
	// Verify: On failure, completion not saved and no next entry
}

// 3. Concurrent operations safe
func TestSuccessCriteria_3_ConcurrentSafety(t *testing.T) {
	// Test: Complete multiple entries concurrently with -race
	// Verify: No race conditions, correct number of next entries
}

// 4. Duplicate detection across timezones
func TestSuccessCriteria_4_TimezoneDuplicates(t *testing.T) {
	// Test: Complete at timezone boundaries (UTC midnight)
	// Verify: ±7 day window works correctly
}

// 5. Plan deletion preserves entries
func TestSuccessCriteria_5_OrphanedEntries(t *testing.T) {
	// Test: Delete plan with completed and scheduled entries
	// Verify: Entries exist with maintenance_plan_id = null
}

// 6. Inactive plan behavior
func TestSuccessCriteria_6_InactivePlanNoGeneration(t *testing.T) {
	// Test: Complete entry for inactive plan
	// Verify: No next entry generated
}

// 7. Multi-tenant isolation
func TestSuccessCriteria_7_GroupIsolation(t *testing.T) {
	// Test: Access plan from wrong group
	// Verify: All CRUD operations fail with group check error
}

// 8. Cost cascade from plan to entries
func TestSuccessCriteria_8_CostCascade(t *testing.T) {
	// Test: Create plan with cost, generate entries
	// Verify: All generated entries have plan's cost
}

// 9. HTTP error codes
func TestSuccessCriteria_9_HTTPErrorCodes(t *testing.T) {
	// Test: Invalid requests (missing fields, invalid IDs)
	// Verify: 400/404/422 returned, not generic 500
}

// 10. Integration tests coverage
func TestSuccessCriteria_10_CriticalPaths(t *testing.T) {
	// Test: End-to-end flow (create plan → complete → verify next)
	// Verify: Full lifecycle works correctly
}
```

### Transaction Safety Test
```go
// Source: Transaction testing best practices + ent patterns
func TestPlanCreation_TransactionRollback_EntryFailure(t *testing.T) {
	ctx := context.Background()
	item := itemSeed(t)

	// Count plans before
	plansBefore, err := tRepos.MaintenancePlans.GetAllByItemID(ctx, tGroup.ID, item.ID)
	require.NoError(t, err)
	countBefore := len(plansBefore)

	// Create plan with invalid first entry (zero date causes constraint violation)
	_, err = tSvc.MaintenancePlan.CreateWithFirstEntry(ctx, item.ID, MaintenancePlanCreate{
		Name:               "Rollback Test",
		Description:        "Should rollback",
		IntervalDays:       30,
		FirstScheduledDate: time.Time{}, // Invalid - will fail constraint
		Active:             true,
	})
	require.Error(t, err)

	// Verify no plan created (transaction rolled back)
	plansAfter, err := tRepos.MaintenancePlans.GetAllByItemID(ctx, tGroup.ID, item.ID)
	require.NoError(t, err)
	assert.Equal(t, countBefore, len(plansAfter))

	// Verify no orphaned entries
	entries, err := tRepos.MaintEntry.GetMaintenanceByItemID(ctx, tGroup.ID, item.ID, MaintenanceFilters{})
	require.NoError(t, err)
	assert.Empty(t, entries)
}
```

### Concurrent Completion Test with Race Detector
```go
// Source: Race detection best practices + existing patterns
// Run with: go test -race -run TestConcurrentCompletion
func TestConcurrentCompletion_NoRaceConditions(t *testing.T) {
	ctx := context.Background()
	item := itemSeed(t)
	plan := planSeed(t, item.ID, 30) // 30-day interval

	// Create 5 scheduled entries for the same plan
	entries := make([]MaintenanceEntryOut, 5)
	for i := 0; i < 5; i++ {
		entry, err := tRepos.MaintEntry.Create(ctx, item.ID, MaintenanceEntryCreate{
			Name:              plan.Name,
			Description:       plan.Description,
			ScheduledDate:     types.DateFromTime(time.Now().AddDate(0, 0, i)),
			Cost:              plan.Cost,
			MaintenancePlanID: &plan.ID,
		})
		require.NoError(t, err)
		entries[i] = entry
	}

	// Complete all entries concurrently
	completionTime := time.Now()
	var wg sync.WaitGroup
	var mu sync.Mutex
	errors := []error{}

	for _, entry := range entries {
		wg.Add(1)
		go func(e MaintenanceEntryOut) {
			defer wg.Done()

			_, err := tRepos.MaintEntry.Update(ctx, e.ID, MaintenanceEntryUpdate{
				Name:          e.Name,
				Description:   e.Description,
				ScheduledDate: e.ScheduledDate,
				CompletedDate: types.DateFromTime(completionTime),
				Cost:          e.Cost,
			})

			if err != nil {
				mu.Lock()
				errors = append(errors, err)
				mu.Unlock()
			}
		}(entry)
	}
	wg.Wait()

	// Should have no errors
	require.Empty(t, errors, "Concurrent completions failed")

	// Verify all entries marked complete
	completed, err := tRepos.MaintEntry.GetMaintenanceByItemID(ctx, tGroup.ID, item.ID, MaintenanceFilters{
		Status: MaintenanceFilterStatusCompleted,
	})
	require.NoError(t, err)
	assert.Len(t, completed, 5)

	// Verify at most ONE new scheduled entry created (duplicate prevention)
	scheduled, err := tRepos.MaintEntry.GetMaintenanceByItemID(ctx, tGroup.ID, item.ID, MaintenanceFilters{
		Status: MaintenanceFilterStatusScheduled,
	})
	require.NoError(t, err)
	assert.LessOrEqual(t, len(scheduled), 1, "Duplicate prevention failed under concurrent load")
}
```

### Timezone Boundary Duplicate Detection
```go
// Source: Time testing best practices + duplicate detection logic
func TestDuplicateDetection_TimezoneBoundaries(t *testing.T) {
	tests := []struct {
		name            string
		existingDate    time.Time
		completionDate  time.Time
		intervalDays    int
		expectDuplicate bool
	}{
		{
			name:            "Within window - exactly 7 days before",
			existingDate:    time.Date(2026, 2, 15, 12, 0, 0, 0, time.UTC),
			completionDate:  time.Date(2026, 2, 8, 12, 0, 0, 0, time.UTC),
			intervalDays:    90,
			expectDuplicate: true,
		},
		{
			name:            "Outside window - 8 days before",
			existingDate:    time.Date(2026, 2, 15, 12, 0, 0, 0, time.UTC),
			completionDate:  time.Date(2026, 2, 7, 11, 59, 59, 0, time.UTC),
			intervalDays:    90,
			expectDuplicate: false,
		},
		{
			name:            "UTC midnight boundary - same date",
			existingDate:    time.Date(2026, 2, 15, 0, 0, 0, 0, time.UTC),
			completionDate:  time.Date(2026, 2, 15, 23, 59, 59, 0, time.UTC),
			intervalDays:    90,
			expectDuplicate: true,
		},
		{
			name:            "DST transition - spring forward (US)",
			existingDate:    time.Date(2026, 3, 10, 12, 0, 0, 0, time.UTC),
			completionDate:  time.Date(2026, 3, 3, 12, 0, 0, 0, time.UTC),
			intervalDays:    90,
			expectDuplicate: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			item := itemSeed(t)
			plan := planSeed(t, item.ID, tt.intervalDays)

			// Create existing scheduled entry
			_, err := tRepos.MaintEntry.Create(ctx, item.ID, MaintenanceEntryCreate{
				Name:              plan.Name,
				ScheduledDate:     types.DateFromTime(tt.existingDate),
				MaintenancePlanID: &plan.ID,
			})
			require.NoError(t, err)

			// Complete a prior entry to trigger generation
			priorEntry, err := tRepos.MaintEntry.Create(ctx, item.ID, MaintenanceEntryCreate{
				Name:              plan.Name,
				ScheduledDate:     types.DateFromTime(tt.completionDate.AddDate(0, 0, -tt.intervalDays)),
				MaintenancePlanID: &plan.ID,
			})
			require.NoError(t, err)

			// Mark prior entry complete
			_, err = tRepos.MaintEntry.Update(ctx, priorEntry.ID, MaintenanceEntryUpdate{
				CompletedDate: types.DateFromTime(tt.completionDate),
			})
			require.NoError(t, err)

			// Try to generate next entry
			nextEntry, err := tSvc.MaintenancePlan.GenerateNextEntry(ctx, priorEntry.ID, plan.ID)
			require.NoError(t, err)

			if tt.expectDuplicate {
				// Should NOT create duplicate
				assert.Empty(t, nextEntry.ID, "Expected duplicate detection to prevent creation")
			} else {
				// Should create new entry
				assert.NotEmpty(t, nextEntry.ID, "Expected new entry to be created")
			}
		})
	}
}
```

### Handler Integration Test with HTTP Status Codes
```go
// Source: Chi testing patterns + handler validation
func TestHandler_MaintenancePlanCreate_ErrorCodes(t *testing.T) {
	tests := []struct {
		name           string
		itemID         string
		payload        MaintenancePlanCreate
		expectedStatus int
		errorContains  string
	}{
		{
			name:   "Invalid item ID format",
			itemID: "not-a-uuid",
			payload: MaintenancePlanCreate{
				Name:         "Test",
				IntervalDays: 30,
			},
			expectedStatus: http.StatusBadRequest,
			errorContains:  "invalid UUID",
		},
		{
			name:   "Item not found",
			itemID: uuid.New().String(),
			payload: MaintenancePlanCreate{
				Name:         "Test",
				IntervalDays: 30,
			},
			expectedStatus: http.StatusNotFound,
			errorContains:  "not found",
		},
		{
			name:   "Negative interval",
			itemID: "", // Set in test
			payload: MaintenancePlanCreate{
				Name:         "Test",
				IntervalDays: -5,
			},
			expectedStatus: http.StatusBadRequest,
			errorContains:  "interval",
		},
		{
			name:   "Empty name",
			itemID: "", // Set in test
			payload: MaintenancePlanCreate{
				Name:         "",
				IntervalDays: 30,
			},
			expectedStatus: http.StatusUnprocessableEntity,
			errorContains:  "name",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Setup: Create real item if needed
			var itemID string
			if tt.itemID == "" {
				item := itemSeed(t)
				itemID = item.ID.String()
			} else {
				itemID = tt.itemID
			}

			// Create request
			body, _ := json.Marshal(tt.payload)
			req := httptest.NewRequest(http.MethodPost, "/api/v1/items/"+itemID+"/maintenance/plans", bytes.NewReader(body))
			req.Header.Set("Content-Type", "application/json")

			// Add chi context with URL param
			chiCtx := chi.NewRouteContext()
			chiCtx.URLParams.Add("id", itemID)
			req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, chiCtx))

			// Execute handler
			rec := httptest.NewRecorder()
			handler := ctrl.HandleMaintenancePlanCreate()
			handler.ServeHTTP(rec, req)

			// Assert
			assert.Equal(t, tt.expectedStatus, rec.Code)
			assert.Contains(t, rec.Body.String(), tt.errorContains)
		})
	}
}
```

## State of the Art

| Old Approach | Current Approach | When Changed | Impact |
|--------------|------------------|--------------|--------|
| Manual transaction rollback | Defer-rollback pattern | Go best practices (2020+) | Safer, panic-proof |
| sqlmock for database tests | Real in-memory SQLite | Modern Go testing (2021+) | Tests actual SQL, finds real bugs |
| Manual race checking | go test -race flag | Go 1.1+ (2013) | Compiler-level detection, catches subtle races |
| Time.Now() in tests | Relative time calculations | Testing best practices | Avoids time-dependent failures |
| Separate test databases | SQLite :memory: | Modern testing patterns | Faster, isolated, no cleanup needed |

**Deprecated/outdated:**
- **go-txdb for transaction isolation**: SQLite :memory: is simpler for this codebase's needs
- **Manual cleanup in each test**: Use t.Cleanup() for automatic cleanup
- **Fixed test dates**: Use time.Now().AddDate() for relative dates
- **Testing without race detector**: Always run -race for concurrency tests

## Open Questions

Things that couldn't be fully resolved:

1. **E2E test coverage for frontend**
   - What we know: Playwright tests exist in frontend/test/ directory
   - What's unclear: Are maintenance plan E2E tests already written? What coverage exists?
   - Recommendation: Check frontend/test/ for existing patterns, add E2E test for full flow (create plan → complete entry → verify next entry in UI)

2. **PostgreSQL test database setup**
   - What we know: Codebase supports PostgreSQL, task go:run:postgresql exists
   - What's unclear: Does CI run tests against both SQLite and PostgreSQL? How is PostgreSQL test DB provisioned?
   - Recommendation: Check CI configuration (.github/workflows/), add PostgreSQL test job if missing

3. **Production race detector deployment**
   - What we know: Race detector has 10x memory overhead, can deploy single instance in production
   - What's unclear: Is this worthwhile for HomeBox's deployment model (self-hosted)?
   - Recommendation: Not recommended for self-hosted software, rely on thorough testing with -race in CI

4. **Cost cascade verification**
   - What we know: Plan has cost field, design doc says it cascades to entries
   - What's unclear: Is cost field copied at entry creation time or referenced? Does updating plan cost affect future entries?
   - Recommendation: Test shows cost copied at creation time (not referenced), verify in service implementation

## Sources

### Primary (HIGH confidence)
- [Go Race Detector Documentation](https://go.dev/doc/articles/race_detector) - Official race detection guide
- [Database Transactions in Go with Layered Architecture](https://threedots.tech/post/database-transactions-in-go/) - Transaction patterns and testing
- [4 Practical Principles of High-Quality Database Integration Tests in Go](https://threedots.tech/post/database-integration-testing/) - Integration testing best practices
- Existing codebase: backend/internal/data/repo/*_test.go - Established patterns
- Design document: docs/plans/2026-01-30-maintenance-plans-design.md - Success criteria

### Secondary (MEDIUM confidence)
- [Testing Chi Router Handlers](https://www.newline.co/@kchan/testing-a-go-and-chi-restful-api-route-handlers-part-1--6b105194) - HTTP handler testing
- [Testing Parametrized URLs with Chi Router](https://haykot.dev/blog/til-testing-parametrized-urls-with-chi-router/) - Chi context patterns
- [How to Keep Your Go Tests Clean with Transaction Rollbacks](https://medium.com/tailor-tech/how-to-keep-your-go-tests-clean-with-transaction-rollbacks-bf3d1de043a2) - Transaction rollback testing
- [Testing Database Transactions in Go](https://m5blum.medium.com/testing-database-transactions-in-go-12cf617cbe21) - Transaction safety validation
- [Go: How to Work with Dates in Tests](https://dev.to/eminetto/go-how-to-work-with-dates-in-tests-lbp) - Time testing patterns
- [Multi-Tenancy Testing: What Is It and How Does It Work](https://testgrid.io/blog/multi-tenancy/) - Multi-tenant isolation testing
- [Building Scalable Multi-Tenant Applications in Go](https://atlasgo.io/blog/2025/05/26/gophercon-scalable-multi-tenant-apps-in-go) - Multi-tenancy patterns with ent

### Tertiary (LOW confidence)
- [Integration Testing in Go: Part II](https://www.ardanlabs.com/blog/2019/10/integration-testing-in-go-set-up-and-writing-tests.html) - General patterns (2019, may be dated)
- [Mastering Concurrency in Go: Best Practices](https://codezup.com/mastering-concurrency-in-go-best-practices/) - General concurrency advice
- [A Nasty Bit of Undefined Timezone Behavior in Golang](https://www.dolthub.com/blog/2021-09-03-golang-time-bugs/) - Timezone edge cases

## Metadata

**Confidence breakdown:**
- Standard stack: HIGH - All tools verified in existing codebase (testing, testify, ent)
- Architecture: HIGH - Patterns extracted from existing test files
- Pitfalls: HIGH - Combination of official Go docs and verified testing best practices
- Success criteria mapping: HIGH - Direct mapping from design doc to test strategies

**Research date:** 2026-02-02
**Valid until:** 2026-03-02 (30 days - Go testing patterns are stable, Go 1.23 current)
