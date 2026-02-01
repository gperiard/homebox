# Coding Conventions

**Analysis Date:** 2026-02-01

## Naming Patterns

**Files:**
- Go: `snake_case.go` (e.g., `service_items.go`, `repo_items.go`, `v1_ctrl_auth.go`)
- TypeScript: `camelCase.ts` or `kebab-case.ts` (e.g., `base-api.ts`, `use-api.ts`, `usePassword.ts`)
- Test files: `{name}_test.go` (Go) and `{name}.test.ts` (TypeScript)

**Functions:**
- Go: CamelCase with exported functions capitalized (e.g., `Create`, `GetOne`, `UpdateByGroup`)
- TypeScript: camelCase for functions and methods (e.g., `parseDate`, `hasKey`, `useUserApi`, `maybeUrl`)
- TypeScript composables: Prefix with `use` (e.g., `useUserApi`, `useCollections`, `useAuthContext`)

**Variables:**
- Go: camelCase for unexported, PascalCase for exported types (e.g., `tRepos`, `tUser`, `tGroup` as test globals; `ItemService`, `ItemCreate` as types)
- TypeScript: camelCase for all variables and constants (e.g., `authCtx`, `prefs`, `headers`, `ZERO_DATE`)

**Types:**
- Go: PascalCase structs and interfaces (e.g., `ItemService`, `UserOut`, `ItemCreate`, `AuthProvider`)
- TypeScript: PascalCase for classes and types (e.g., `BaseAPI`, `UserClient`, `PublicApi`)
- TypeScript type unions: Use | syntax (e.g., `Date | string`)

**Constants:**
- Go: CamelCase exported, UPPER_SNAKE_CASE for string constants when appropriate (e.g., `cookieNameToken`, `ErrNotFound`)
- TypeScript: UPPER_CASE for constants (e.g., `ZERO_DATE`)

## Code Style

**Formatting:**
- TypeScript: Prettier with ESLint
  - Arrow params: avoid parens when single param (`p => ...`)
  - Semicolons: true
  - Tab width: 2 spaces
  - Single quotes: false (use double quotes)
  - Trailing comma: es5
  - Print width: 120 characters
  - Vue indent: script and style tags indented

**Linting:**
- Go: golangci-lint with comprehensive rules
  - Enabled linters: asciicheck, bodyclose, copyloopvar, depguard, dogsled, errcheck, errorlint, exhaustive, gochecknoinits, goconst, gocritic, gocyclo, goprintffuncname, govet, ineffassign, misspell, nakedret, revive, sqlclosecheck, staticcheck, tagalign, testifylint, unconvert, unused, whitespace, zerologlint
  - Config: `.golangci.yml`
  - Generated code (ent) excluded from linting
- TypeScript/Vue: ESLint with prettier plugin
  - Ignores: tailwind ui components and generated code
  - Config: `frontend/eslint.config.mjs`

## Import Organization

**Go:**
1. Standard library imports
2. External third-party imports
3. Internal application imports

Example from `backend/app/api/handlers/v1/controller.go`:
```go
import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/hay-kot/httpkit/errchain"
	"github.com/hay-kot/httpkit/server"
	"github.com/rs/zerolog/log"
	"github.com/sysadminsmedia/homebox/backend/app/api/providers"
	"github.com/sysadminsmedia/homebox/backend/internal/core/services"
	"github.com/sysadminsmedia/homebox/backend/internal/data/repo"
	"github.com/olahol/melody"
)
```

**TypeScript:**
1. Third-party imports
2. Internal application imports with `~/` or `~~/` aliases

Example from `frontend/composables/use-api.ts`:
```typescript
import { PublicApi } from "~~/lib/api/public";
import { UserClient } from "~~/lib/api/user";
import { Requests } from "~~/lib/requests";
```

**Path Aliases:**
- TypeScript: `@` and `~~` resolve to frontend root (defined in `frontend/test/vitest.config.ts`)
- Frontend dev proxy: `/api/*` routes to `http://localhost:7745` (backend API)

## Error Handling

**Patterns:**
- Go: Explicit error returns using `error` interface (sentinel errors or wrapped errors)
  - Sentinel errors defined at package level: `var ErrNotFound = errors.New("not found")`
  - Use `require.NoError(t, err)` in tests for assertions that error should be nil
  - Use `assert.Error(t, err)` when error is expected
  - Example from `service_items.go`:
    ```go
    var (
        ErrNotFound     = errors.New("not found")
        ErrFileNotFound = errors.New("file not found")
    )
    ```

- TypeScript: Standard try/catch or direct error handling
  - Response interceptors handle HTTP errors (401 unauthorized, 403 forbidden)
  - Error types wrapped in response objects (e.g., `TResponse<T>` with `{ data, error, status }`)
  - Example from `use-api.ts`:
    ```typescript
    if (r.status === 401) {
      console.error("unauthorized request, invalidating session");
      authCtx.invalidateSession();
    }
    ```

## Logging

**Framework:**
- Go: `zerolog` (structured logging)
- TypeScript: `console` methods (console.log, console.error)

**Patterns:**
- Go: Use `log.Err(err)`, `log.Info()`, `log.Log()` with context
  - Example from `controller.go`:
    ```go
    if err != nil {
        log.Err(err).Msg("failed to initialize OIDC provider at startup")
    } else {
        log.Info().Msg("OIDC provider initialized successfully at startup")
    }
    ```

- TypeScript: Direct console calls, often with request status
  - Example from `use-api.ts`:
    ```typescript
    function logger(r: Response) {
      console.log(`${r.status}   ${r.url}   ${r.statusText}`);
    }
    ```

## Comments

**When to Comment:**
- Interface documentation (required for exported Go types)
- Complex business logic or non-obvious algorithms
- Workarounds or temporary fixes (often prefixed with TODO/FIXME)
- Public API documentation (Swagger annotations in Go handlers)

**JSDoc/TSDoc:**
- Go: Package-level godoc comments required
  - Example: `// Package v1 provides the API handlers for version 1 of the API.`
- TypeScript: Minimal JSDoc, prefer self-documenting code
- Swagger annotations in Go handlers:
  ```go
  // HandleBase godoc
  //
  //	@Summary	Application Info
  //	@Tags		Base
  //	@Produce	json
  //	@Success	200	{object}	APISummary
  //	@Router		/v1/status [GET]
  func (ctrl *V1Controller) HandleBase(ready ReadyFunc, build Build) errchain.HandlerFunc {
  ```

## Function Design

**Size:**
- Go: Prefer small, focused functions; average 20-50 lines
- TypeScript: Composables typically 80-125 lines; utility functions smaller

**Parameters:**
- Go: Use structs for multiple parameters (e.g., `ItemCreate`, `ItemUpdate`)
  - Option pattern common for builders: `func New(repos *repo.AllRepos, opts ...OptionsFunc)`
- TypeScript: Typed parameters with interfaces

**Return Values:**
- Go: Multiple returns common, explicit `(value, error)` pattern
  - Example: `func (svc *ItemService) Create(ctx Context, item repo.ItemCreate) (repo.ItemOut, error)`
- TypeScript: Single return or destructured object
  - Example: `const { data, error } = await api.items.getAll()`

## Module Design

**Exports:**
- Go: Capitalized function/type names for public API
  - Example: `func NewControllerV1(...)`, `type AllServices struct`
- TypeScript: Named exports, composables use default export convention
  - Example: `export function useUserApi(): UserClient`

**Barrel Files:**
- Go: Not used; direct imports
- TypeScript: `index.ts` files used to export from directories
  - Frontend API classes and types exported from index files

**Service Layer Pattern (Go):**
- All services follow injection pattern with struct receivers
- Example from `service_items.go`:
  ```go
  type ItemService struct {
    repo *repo.AllRepos
    filepath string
    autoIncrementAssetID bool
  }

  func (svc *ItemService) Create(ctx Context, item repo.ItemCreate) (repo.ItemOut, error) {
    // business logic
  }
  ```

**Functional Options Pattern (Go):**
- Used throughout for flexible configuration
- Example from `controller.go`:
  ```go
  func WithMaxUploadSize(maxUploadSize int64) func(*V1Controller) {
    return func(ctrl *V1Controller) {
      ctrl.maxUploadSize = maxUploadSize
    }
  }

  func NewControllerV1(..., options ...func(*V1Controller)) *V1Controller {
    ctrl := &V1Controller{...}
    for _, opt := range options {
      opt(ctrl)
    }
    return ctrl
  }
  ```

---

*Convention analysis: 2026-02-01*
