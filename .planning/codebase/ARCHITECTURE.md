# Architecture

**Analysis Date:** 2026-02-01

## Pattern Overview

**Overall:** Layered monolithic architecture with clear separation between HTTP handlers, business logic services, and data access repositories. Multi-tenant design with group-based data isolation and real-time cache invalidation via WebSocket pub/sub event bus.

**Key Characteristics:**
- Strict three-tier layering: Handlers → Services → Repositories → ORM
- Middleware chain for cross-cutting concerns (auth, tenant isolation, error handling)
- Event-driven cache invalidation with in-memory pub/sub EventBus
- Type-safe API client generation from Swagger annotations
- Go backend with chi router, ent ORM; Nuxt 3 SPA frontend

## Layers

**Handler Layer (HTTP):**
- Purpose: Accept HTTP requests, parse parameters, call services, return JSON responses
- Location: `backend/app/api/handlers/v1/`
- Contains: Controller methods decorated with Swagger annotations (`@Summary`, `@Param`, `@Success`)
- Depends on: Services, repositories (for type definitions), validation utilities
- Used by: chi router middleware chain
- Pattern: Each resource (items, locations, tags, users) has a dedicated controller file (`v1_ctrl_*.go`)

**Service Layer (Business Logic):**
- Purpose: Implement business rules, coordinate repositories, manage state transformations
- Location: `backend/internal/core/services/`
- Contains: `AllServices` container with User, Group, Items, BackgroundService; specialized reporting services
- Depends on: Repositories for data access
- Used by: Handlers
- Pattern: Services receive a `Context` containing user ID and group ID; services enforce tenant isolation through context
- File structure: One service file per domain (`service_items.go`, `service_user.go`, etc.)

**Repository Layer (Data Access):**
- Purpose: Abstract database operations, provide query builders, manage ORM interactions
- Location: `backend/internal/data/repo/`
- Contains: `AllRepos` container with repositories for Users, Groups, Items, Tags, Locations, Attachments, etc.
- Depends on: ent ORM client, eventbus for mutation notifications
- Used by: Services
- Pattern: Each repository handles queries, mutations, and filters for a single entity; publishes mutation events to eventbus
- File structure: One repository file per entity (`repo_items.go`, `repo_locations.go`, etc.)

**Database Layer (ORM):**
- Purpose: Type-safe database schema and query execution
- Location: `backend/internal/data/ent/`
- Contains: Auto-generated ent code from schema definitions
- Depends on: SQL drivers (sqlite3 or postgres)
- Used by: Repositories
- Pattern: ent generates Go code from schema files; migrations are version-controlled

**Middleware Layer:**
- Purpose: Cross-cutting HTTP concerns
- Location: `backend/internal/web/mid/`
- Contains: Logger, SecurityHeaders, MaxBodySize, Errors (error formatting)
- Applied in: Main router setup in `main.go` with chi middleware composition
- Pattern: Uses errchain library for composable error handling

**Frontend Layer (Client):**
- Purpose: Single-page application for user interaction
- Location: `frontend/`
- Contains: Pages, components, stores, composables, generated API client
- Depends on: Backend HTTP API, WebSocket connection
- Pattern: Nuxt 3 SPA with file-based routing; Pinia stores for state; TypeScript generated from backend Swagger

## Data Flow

**Item Creation (Request → Response):**

1. Frontend: User submits form in `frontend/pages/item/[id].vue` → calls `useUserApi().items.create()`
2. Frontend: `Requests` class adds `X-Tenant` header and Bearer token
3. Backend: HTTP POST `/api/v1/items` → middleware chain executes
4. Backend: Middleware validates auth token (`mwAuthToken`) → validates tenant (`mwTenant`)
5. Backend: Handler `HandleItemsCreate()` in `v1_ctrl_items.go` parses request body
6. Backend: Handler validates input with `validate` package
7. Backend: Handler calls `ctrl.svc.Items.Create(ctx, itemCreate)`
8. Backend: Service enforces business rules, calls `ctrl.repo.Items.Create(ctx, gid, item)`
9. Backend: Repository calls ent client: `client.Item.Create().Set...().Save(ctx)`
10. Backend: Repository publishes `EventItemMutation` event to eventbus
11. Backend: EventBus queues event for WebSocket broadcast
12. Backend: Handler returns JSON response with created item
13. Frontend: Response interceptor updates Pinia store
14. Frontend: Components subscribing to store re-render with new data

**Real-Time Cache Invalidation (EventBus → WebSocket → Frontend):**

1. Backend: Repository publishes `GroupMutationEvent` to `EventBus.Publish()`
2. EventBus: Queues event on internal channel
3. Backend: WebSocket handler `HandleCacheWS()` has subscribed to event types
4. WebSocket: Broadcasts JSON message to all connected clients in the group (filtered by `X-Tenant` GID)
5. Frontend: `use-server-events.ts` listens on WebSocket at `/api/v1/ws/events`
6. Frontend: Message received → calls callbacks in listeners Map (throttled at 1000ms)
7. Frontend: Callback triggers Pinia store mutation (e.g., `refreshLocations()`)
8. Frontend: Store re-fetches data OR marks cache as stale
9. Frontend: Components re-render

**Authentication Flow (Login → Token → Context):**

1. Frontend: POST `/api/v1/users/login` with username/password
2. Backend: Handler creates auth token in database via `repos.AuthTokens.Create()`
3. Backend: Returns token and session cookies
4. Frontend: Stores token in localStorage, sets cookies
5. Frontend: Subsequent requests add `Authorization: Bearer {token}` header
6. Backend: Middleware `mwAuthToken()` validates token exists in database
7. Backend: Middleware creates `services.Context` with user ID and group ID
8. Backend: Services use context to scope all queries by group

**Multi-Tenant Isolation (X-Tenant → Context → Queries):**

1. Frontend: Reads active collection ID from Pinia store
2. Frontend: Adds `X-Tenant: {groupId}` header to all requests
3. Backend: Middleware `mwTenant()` validates user has access to group
4. Backend: Creates `services.Context` with GID set to tenant header value
5. Backend: All repository queries automatically filtered by `WHERE group_id = ?`
6. Backend: EventBus publishes events with GID; WebSocket filters broadcasts by GID

**State Management (Frontend):**

1. Frontend: Pinia stores (`stores/locations.ts`, `stores/tags.ts`) maintain cache
2. Store: Lazy-loads data on first access: `ensureLocationsFetched()` checks if null
3. Store: Maintains deduplication: checks if item already in cache before inserting
4. Store: Listens to server events via `onServerEvent()` in composables
5. Store: Invalidates cache on mutation events → triggers refresh
6. Components: `computed` getters pull from store; reactive updates flow automatically

## Key Abstractions

**V1Controller:**
- Purpose: Container for all v1 API handlers, holds dependencies (repos, services, config)
- Location: `backend/app/api/handlers/v1/controller.go`
- Pattern: Uses functional options pattern for construction; created with dependency injection in `main.go`
- Exposes: ~18 handler methods, each returning `errchain.HandlerFunc`

**AllServices:**
- Purpose: Container for all business logic services
- Location: `backend/internal/core/services/all.go`
- Pattern: Single instance created at startup; injected into V1Controller
- Contains: User, Group, Items services; BackgroundService for async tasks; CurrencyRegistry

**AllRepos:**
- Purpose: Container for all data access repositories
- Location: `backend/internal/data/repo/repos_all.go`
- Pattern: Single instance created with ent client; injected into services
- Contains: Users, Groups, Items, Tags, Locations, ItemTemplates, Attachments, MaintEntry, Notifiers, AuthTokens
- Each repo holds: ent.Client reference, eventbus reference (for mutation events)

**EventBus (In-Memory Pub/Sub):**
- Purpose: Coordinate data mutations across layers; trigger WebSocket broadcasts
- Location: `backend/internal/core/services/reporting/eventbus/eventbus.go`
- Pattern: Concurrent-safe with RWMutex; buffered channel (100 events) for backpressure
- Subscriptions: WebSocket handler and any service that needs notifications
- Events: `tags.mutation`, `location.mutation`, `item.mutation` (group-scoped)

**Context (services.Context):**
- Purpose: Carry user ID and group ID through request handling
- Location: `backend/internal/core/services/contexts.go`
- Pattern: Created from HTTP request context by middleware; contains GID (group ID) for tenant isolation
- Embedded in: Request → handler → service → repository chain

**ItemQuery / PaginationResult:**
- Purpose: Filter and paginate item results
- Location: `backend/internal/data/repo/repo_items.go`
- Pattern: ItemQuery struct contains search, filters (locations, tags, fields), sorting; QueryByGroup() returns PaginationResult with Items, Total
- Used by: Handler `HandleItemsGetAll()` → Service → Repository

**LocationOutCount / TagOut (API DTOs):**
- Purpose: Represent entities in HTTP responses
- Location: Auto-generated but post-processed from ent schemas
- Pattern: Separate "Out" types for API responses (with counts, nested relations); distinct from internal repo types
- Generation: `task generate` runs `swagger-typescript-api` → backend/app/tools/typegen post-processes → `frontend/lib/api/types/`

## Entry Points

**Backend HTTP Server:**
- Location: `backend/app/api/main.go` → `run()` function
- Triggers: Program startup; listens on `HBOX_WEB_HOST:HBOX_WEB_PORT` (default localhost:7745)
- Responsibilities:
  1. Load config from environment variables
  2. Initialize database connection (sqlite3 or postgres)
  3. Run database migrations via goose
  4. Create ent client, repositories, services, eventbus
  5. Create chi router with middleware chain
  6. Mount API routes via `app.mountRoutes()`
  7. Start HTTP server with graceful shutdown
  8. Register recurring background tasks

**API Routes:**
- Location: `backend/app/api/routes.go`
- Pattern: Public routes (login, register, status) without auth; protected routes with `mwAuthToken` + `mwTenant` middleware
- Endpoints: `/api/v1/users/*`, `/api/v1/items/*`, `/api/v1/locations/*`, `/api/v1/tags/*`, `/api/v1/groups/*`, `/api/v1/ws/events`

**Frontend Entry Point:**
- Location: `frontend/app.vue` → `frontend/pages/`
- Triggers: Browser loads app; Nuxt hydrates and mounts app
- Responsibilities:
  1. Setup layout (default.vue wraps all pages)
  2. Initialize Pinia stores
  3. Set up composables (useAuthContext, useServerEvents, etc.)
  4. Route to current page based on path
  5. Connect WebSocket for real-time updates

**Frontend Pages (File-Based Routing):**
- `frontend/pages/index.vue`: Home/dashboard
- `frontend/pages/items.vue`: Item list with search/filter
- `frontend/pages/item/[id].vue`: Single item detail editor
- `frontend/pages/locations.vue`: Location hierarchy
- `frontend/pages/location/[id].vue`: Location detail
- `frontend/pages/collection/index.vue`: Collection/group management
- Pattern: Route params extracted via `useRoute()` or `useRouteParams()` composable

**WebSocket Endpoint:**
- Location: `backend/app/api/handlers/v1/controller.go` → `HandleCacheWS()`
- Triggers: Frontend connects to `/api/v1/ws/events` with Bearer token in header
- Responsibilities:
  1. Validate auth token (extracted from header)
  2. Extract and store user's group ID in session
  3. Subscribe to eventbus mutation events
  4. Broadcast events only to clients in matching group
  5. Send periodic pings to keep connection alive
  6. Handle disconnects and reconnects

## Error Handling

**Strategy:** Structured error wrapping with validation-specific errors; middleware converts to HTTP status codes

**Patterns:**
- `validate.IsUnauthorizedError()` → 401
- `validate.IsFieldError()` → 422 Unprocessable Entity with field-level error details
- `validate.IsRequestError()` → custom status (e.g., 403 Forbidden)
- `ent.IsNotFound()` → 404 Not Found
- Unhandled errors → 500 Internal Server Error with error ID for logging
- Error middleware logs with request ID and stack trace

**Frontend Error Handling:**
- Response interceptor checks for 401 → invalidates session → redirects to login
- Response interceptor checks for 403 → shows forbidden toast
- API response has `{ error?, data?, status }` structure
- Components check `if (result.error)` before accessing `result.data`

## Cross-Cutting Concerns

**Logging:**
- Backend: zerolog with request ID tracing; all errors logged with stack trace
- Frontend: browser console with debug messages for API calls and events

**Validation:**
- Backend: `internal/sys/validate/` package provides field-level validation + error structures
- Frontend: Basic form validation in components; relies on backend validation for business rules

**Authentication:**
- Stateful tokens: stored in database, validated on each request
- Support for local password auth and OIDC provider
- Session cookies for browser login: `hb.auth.token`, `hb.auth.remember`, `hb.auth.session`
- Attachment tokens: separate from auth tokens, used for image serving via `X-Homebox-Attachment-Token` header

**Multi-Tenancy:**
- Group-based: all operations scoped by group ID
- Header enforcement: `X-Tenant` required for most endpoints (except public endpoints and user setup)
- Middleware validates user has access to requested group
- Database queries automatically filtered by group_id in WHERE clause
- WebSocket broadcasts filtered by group_id

