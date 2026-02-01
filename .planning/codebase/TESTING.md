# Testing Patterns

**Analysis Date:** 2026-02-01

## Test Framework

**Backend (Go):**
- Runner: Go standard library `testing` package
- Assertion Library: `testify/assert` and `testify/require`
- Additional tools: `testify/require` for fatal assertions
- Config: None (standard Go test structure)

**Frontend (TypeScript):**
- Runner: Vitest
- Assertion Library: `vitest` expect API
- Config: `frontend/test/vitest.config.ts`
- Global Setup: `frontend/test/setup.ts`

**Run Commands:**

Backend:
```bash
task go:test              # Run all Go tests
task go:test -- -run TestName  # Run specific test
task go:coverage          # Run tests with race detection and coverage
```

Frontend:
```bash
pnpm test:ci              # Run tests in CI mode
pnpm test:local           # Run tests locally
task ui:watch             # Run vitest in watch mode (Taskfile alias)
```

End-to-End:
```bash
task test:e2e             # Run Playwright e2e tests
task pr                   # Full PR validation (all tests, lint, generation)
```

## Test File Organization

**Backend:**
- Location: Co-located with source files
- Naming: `{source}_test.go` (e.g., `repo_items_test.go`, `service_items_attachments_test.go`)
- Directory pattern: Tests live in same package as implementation
  - `backend/internal/data/repo/*_test.go`
  - `backend/internal/core/services/*_test.go`
  - `backend/pkgs/*/_test.go`

**Frontend:**
- Location: Either co-located or in `frontend/test/` directory
- Naming: `{source}.test.ts` (e.g., `use-api.ts` → `use-api.test.ts` or separate in test/)
- Examples:
  - `frontend/composables/utils.test.ts`
  - `frontend/lib/passwords/index.test.ts`
  - `frontend/lib/api/base/base-api.test.ts`

## Test Structure

**Go TestMain Pattern (Shared Setup):**

Each package with tests defines a `main_test.go` that bootstraps shared resources:

`backend/internal/data/repo/main_test.go`:
```go
var (
  fk   = faker.NewFaker()
  tbus = eventbus.New()

  tClient *ent.Client
  tRepos  *AllRepos
  tUser   UserOut
  tGroup  Group
)

func bootstrap() {
  var (
    err error
    ctx = context.Background()
  )

  tGroup, err = tRepos.Groups.GroupCreate(ctx, "test-group", uuid.Nil)
  if err != nil {
    log.Fatal(err)
  }

  tUser, err = tRepos.Users.Create(ctx, userFactory())
  if err != nil {
    log.Fatal(err)
  }
}

func MainNoExit(m *testing.M) int {
  client, err := ent.Open("sqlite3", "file:ent?mode=memory&cache=shared&_fk=1&_time_format=sqlite")
  if err != nil {
    log.Fatalf("failed opening connection to sqlite: %v", err)
  }

  // Setup event bus in background
  go func() {
    _ = tbus.Run(context.Background())
  }()

  // Create schema
  err = client.Schema.Create(context.Background())
  if err != nil {
    log.Fatalf("failed creating schema resources: %v", err)
  }

  tClient = client
  tRepos = New(tClient, tbus, config.Storage{...})

  defer func() { _ = client.Close() }()
  bootstrap()
  return m.Run()
}

func TestMain(m *testing.M) {
  os.Exit(MainNoExit(m))
}
```

**Go Individual Test Pattern:**

Tests use helper functions and factories, with cleanup via `t.Cleanup()`:

`backend/internal/data/repo/repo_items_test.go`:
```go
func itemFactory() ItemCreate {
  return ItemCreate{
    Name:        fk.Str(10),
    Description: fk.Str(100),
  }
}

func useItems(t *testing.T, len int) []ItemOut {
  t.Helper()

  location, err := tRepos.Locations.Create(context.Background(), tGroup.ID, locationFactory())
  require.NoError(t, err)

  items := make([]ItemOut, len)
  for i := 0; i < len; i++ {
    itm := itemFactory()
    itm.LocationID = location.ID

    item, err := tRepos.Items.Create(context.Background(), tGroup.ID, itm)
    require.NoError(t, err)
    items[i] = item
  }

  t.Cleanup(func() {
    for _, item := range items {
      _ = tRepos.Items.Delete(context.Background(), item.ID)
    }
    _ = tRepos.Locations.delete(context.Background(), location.ID)
  })

  return items
}

func TestItemsRepository_GetOne(t *testing.T) {
  entity := useItems(t, 3)

  for _, item := range entity {
    result, err := tRepos.Items.GetOne(context.Background(), item.ID)
    require.NoError(t, err)
    assert.Equal(t, item.ID, result.ID)
  }
}
```

**TypeScript Vitest Pattern:**

Tests use `describe` blocks with `test` cases and vitest `expect`:

`frontend/lib/passwords/index.test.ts`:
```typescript
import { describe, expect, test } from "vitest";
import { scorePassword } from ".";

describe("scorePassword tests", () => {
  test("flagged words should return negative number", () => {
    const flaggedWords = ["password", "homebox", "admin", "qwerty", "login"];

    for (const word of flaggedWords) {
      expect(scorePassword(word)).toBe(0);
    }
  });

  test("should return 0 for empty string", () => {
    expect(scorePassword("")).toBe(0);
  });

  test("should return 0 for strings less than 6", () => {
    expect(scorePassword("12345")).toBe(0);
  });

  test("should return positive number for long string", () => {
    const result = expect(scorePassword("123456"));
    result.toBeGreaterThan(0);
    result.toBeLessThan(31);
  });
});
```

## Assertion Patterns

**Go Assertions:**
- `require.NoError(t, err)` - Fatal assertion, stops test on error
- `assert.NoError(t, err)` - Non-fatal assertion, continues test
- `assert.Equal(t, expected, actual)` - Equality check
- `assert.NotNil(t, value)` - Nil check
- `assert.Len(t, slice, expectedLength)` - Length check
- `assert.Error(t, err)` - Assert error is not nil (useful when error is expected)
- `assert.Nil(t, value)` - Assert nil value

Example from `service_items_attachments_test.go`:
```go
func TestItemService_AddAttachment(t *testing.T) {
  temp := os.TempDir()

  svc := &ItemService{
    repo:     tRepos,
    filepath: temp,
  }

  loc, err := tRepos.Locations.Create(context.Background(), tGroup.ID, repo.LocationCreate{
    Description: "test",
    Name:        "test",
  })
  require.NoError(t, err)
  assert.NotNil(t, loc)

  // ... test code ...

  afterAttachment, err := svc.AttachmentAdd(tCtx, itm.ID, "testfile.txt", "attachment", false, reader)
  require.NoError(t, err)
  assert.NotNil(t, afterAttachment)

  // Check that the file exists
  storedPath := afterAttachment.Attachments[0].Path

  // path should now be relative: {group}/{documents}
  assert.Equal(t, path.Join(tGroup.ID.String(), "documents"), path.Dir(storedPath))

  // Check that the file contents are correct
  bts, err := os.ReadFile(path.Join(os.TempDir(), storedPath))
  require.NoError(t, err)
  assert.Equal(t, contents, string(bts))
}
```

**TypeScript Assertions:**
- `expect(value).toBe(expected)` - Strict equality
- `expect(value).toBeInstanceOf(Type)` - Instance type check
- `expect(value).toBeGreaterThan(n)` - Numeric comparison
- `expect(value).toBeLessThan(n)` - Numeric comparison
- `expect(arr).toHaveLength(n)` - Array length check

Example from `base-api.test.ts`:
```typescript
describe("parseDate should work as expected", () => {
  test("parseDate should set defaults", () => {
    const obj = { createdAt: "2021-01-01", updatedAt: "2021-01-01" };
    const result = parseDate(obj);
    expect(result.createdAt).toBeInstanceOf(Date);
    expect(result.updatedAt).toBeInstanceOf(Date);
  });

  test("parseDate should set passed in types", () => {
    const obj = { key1: "2021-01-01", key2: "2021-01-01" };
    const result = parseDate(obj, ["key1", "key2"]);
    expect(result.key1).toBeInstanceOf(Date);
    expect(result.key2).toBeInstanceOf(Date);
  });
});
```

## Mocking

**Go:**
- Framework: No external mocking framework; uses interfaces and dependency injection
- Pattern: Mock types implement required interfaces
- Example: Repositories are mocked by passing test implementations to services
- Approach: Services accept `*repo.AllRepos` interface which can be swapped for test doubles
- Test doubles created by using same `tRepos` instance initialized in `main_test.go`

**TypeScript:**
- Framework: Vitest has built-in mocking (no external library needed)
- Pattern: Limited mocking in codebase; mostly testing actual implementations
- Test data: Use real utility functions and simple test objects
- No detected usage of `vi.mock()` or `vi.spyOn()` in current tests

**What to Mock:**
- Go: External dependencies (HTTP calls, databases) - but integration tests often use real ent database in-memory
- TypeScript: External HTTP calls (interceptors in composables handle this)

**What NOT to Mock:**
- Go: Business logic functions; test with real implementations
- TypeScript: Pure utility functions; test with actual implementation

## Fixtures and Factories

**Go Fixtures:**

Faker package for test data generation: `github.com/sysadminsmedia/homebox/backend/pkgs/faker`

Example from test files:
```go
var fk = faker.NewFaker()  // Global faker in main_test.go

// Factory functions named with "Factory" suffix
func itemFactory() ItemCreate {
  return ItemCreate{
    Name:        fk.Str(10),
    Description: fk.Str(100),
  }
}

func locationFactory() LocationCreate {
  return LocationCreate{
    Name:        fk.Str(10),
    Description: fk.Str(100),
  }
}

// Helper functions named "use{ResourceName}" for setup with cleanup
func useItems(t *testing.T, len int) []ItemOut {
  t.Helper()
  // ... create items ...
  t.Cleanup(func() {
    // cleanup code
  })
  return items
}
```

Location: Scattered throughout test files (`backend/internal/data/repo/repo_items_test.go`, etc.)

**TypeScript Fixtures:**

Minimal; most tests use simple inline test objects:

Example from `base-api.test.ts`:
```typescript
test("parseDate should set defaults", () => {
  const obj = { createdAt: "2021-01-01", updatedAt: "2021-01-01" };
  const result = parseDate(obj);
  // ...
});
```

Location: Test objects defined inline within test functions

## Coverage

**Go:**
- Requirements: Not explicitly enforced in codebase
- View Coverage: `task go:coverage` runs tests with coverage report

**TypeScript:**
- Requirements: Not detected in vitest config
- View Coverage: Would need to add `--coverage` flag to vitest

**Current Coverage Status:**
- 29 Go test files with 115+ test functions
- 4 TypeScript test files with basic utility/composable tests
- E2E tests via Playwright (task test:e2e)

## Test Types

**Go Unit Tests:**
- Scope: Individual functions and methods
- Approach: Test using real dependencies (ent in-memory SQLite)
- Example: `TestItemsRepository_GetOne` tests repository read operation
- Location: `backend/internal/data/repo/` and `backend/internal/core/services/`

**Go Integration Tests:**
- Scope: Multiple layers (repo + service)
- Approach: Full setup via `main_test.go` with real database
- Example: `TestItemService_AddAttachment` tests service with real filesystem and repo
- Named with `_integration_test.go` suffix when separate (e.g., `repo_wipe_integration_test.go`)

**TypeScript Unit Tests:**
- Scope: Pure utility functions and composables
- Approach: Direct testing with vitest
- Examples: `scorePassword`, `maybeUrl`, `parseDate` tests
- Location: `frontend/composables/`, `frontend/lib/`

**E2E Tests:**
- Framework: Playwright
- Config: `frontend/test/playwright.config.ts`
- Run: `task test:e2e`
- Location: `frontend/test/e2e/`

## Common Patterns

**Go Async Testing:**
- Pattern: Use `context.Background()` passed through to database operations
- Goroutines: Started in `main_test.go` for event bus (`go func() { _ = tbus.Run(...) }()`)
- Example from `main_test.go`:
  ```go
  go func() {
    _ = tbus.Run(context.Background())
  }()
  ```

**Go Error Testing:**
- Pattern: Use `require.NoError()` for unexpected errors, `assert.Error()` when error expected
- Example from `service_items_attachments_test.go`:
  ```go
  func TestItemService_AddAttachment_InvalidStorage(t *testing.T) {
    // ...
    _, err = svc.AttachmentAdd(tCtx, itm.ID, "testfile.txt", "attachment", false, reader)

    // This should return an error now (after the fix)
    assert.Error(t, err, "AttachmentAdd should return an error when storage is invalid")
  }
  ```

**TypeScript Async Testing:**
- Pattern: Use `async/await` in test functions
- No detected use of `waitFor()` or promise-based assertions in current tests

**Test Isolation:**
- Go: Cleanup via `t.Cleanup()` ensures isolation
- TypeScript: Simple test objects; no stateful mocking

---

*Testing analysis: 2026-02-01*
