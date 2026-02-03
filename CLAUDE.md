# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

HomeBox is a home inventory and organization system with a Go backend (using chi router and ent ORM) and Nuxt 3 frontend (SPA mode). It features multi-tenant architecture with group-based data isolation, real-time cache invalidation via WebSocket, and supports both SQLite3 and PostgreSQL.

## Common Development Commands

This project uses [Task](https://taskfile.dev) for build automation. All commands should be run from the project root unless otherwise specified.

### Setup
```bash
task setup              # Install all development dependencies (Go tools + pnpm packages)
```

### Backend (Go)
```bash
task go:run             # Run backend API server (auto-generates code first)
task go:run:postgresql  # Run backend with PostgreSQL instead of SQLite
task go:test            # Run all Go tests
task go:test -- -run TestName  # Run specific test
task go:coverage        # Run tests with race detection and coverage report
task go:lint            # Run golangci-lint
task go:tidy            # Run go mod tidy
task go:all             # Run tidy, lint, and test
task go:build           # Build backend binary to ./build/backend
```

### Frontend (Nuxt 3)
```bash
task ui:dev             # Run frontend dev server
task ui:check           # Run TypeScript type checking
task ui:fix             # Run prettier and eslint with auto-fix
task ui:watch           # Run vitest in watch mode

# Or use pnpm directly from frontend/ directory:
cd frontend
pnpm dev                # Dev server
pnpm build              # Production build (generates static site)
pnpm typecheck          # Type checking
pnpm lint:fix           # Lint and format
pnpm test:watch         # Vitest watch mode
```

### Code Generation
```bash
task db:generate        # Generate ent ORM code from schema definitions
task swag               # Generate Swagger/OpenAPI docs from Go annotations
task typescript-types   # Generate TypeScript types from Swagger spec
task generate           # Run all code generation (db, swagger, and TS types)
```

### Testing
```bash
task test:e2e           # Run Playwright end-to-end tests
task pr                 # Run full PR validation (generate, test, lint, e2e)
```

## Architecture Overview

### Backend Structure

```
backend/
├── app/api/           # HTTP server entry point, routes, handlers, middleware
│   ├── handlers/v1/   # RESTful endpoint handlers
│   ├── providers/     # Auth providers (OIDC, local)
│   └── static/        # Swagger docs + embedded frontend build
├── internal/
│   ├── core/services/ # Business logic layer
│   ├── data/
│   │   ├── ent/schema/    # Database schema definitions (ent framework)
│   │   ├── repo/          # Repository layer (data access)
│   │   └── migrations/    # Goose SQL migrations
│   └── web/mid/       # Middleware
└── pkgs/              # Reusable utility packages
```

**Key Patterns:**
- **Layered Architecture**: Handler → Service → Repository → Ent ORM
- **Dependency Injection**: Services use functional options pattern
- **Multi-tenancy**: Group-based with `X-Tenant` header validation via middleware
- **Error Handling**: `errchain` middleware for consistent HTTP error responses
- **Authentication**: JWT bearer tokens with role-based access control (User, Owner, Admin, Attachments)

### Frontend Structure

```
frontend/
├── pages/             # File-based routing
├── components/        # UI components (shadcn-nuxt + custom)
├── stores/            # Pinia state stores (locations, tags)
├── lib/api/           # Generated TypeScript API client
│   ├── classes/       # API endpoint classes
│   └── types/         # Generated from Swagger + post-processed
├── composables/       # Reusable Vue composables
└── locales/          # i18n translations
```

**Key Patterns:**
- **SPA Mode**: No SSR, fully client-side rendered
- **Type-Safe API**: Generated TypeScript types from backend Swagger spec
- **Real-time Updates**: WebSocket at `/api/v1/ws/events` for cache invalidation
- **State Management**: Pinia stores with lazy-loading and cache deduplication
- **Dev Proxy**: `/api/*` proxied to `http://localhost:7745` in development

### Code Generation Workflow

This is critical to understand when making API changes:

1. **Update Go handlers** with Swagger annotations (`@Summary`, `@Param`, `@Success`, etc.)
2. **Run `task swag`** to regenerate Swagger spec from Go code
3. **Run `task typescript-types`** to:
   - Generate TypeScript types from Swagger using `swagger-typescript-api`
   - Post-process types with `backend/app/tools/typegen/main.go` to clean up names and add date parsing
4. **Frontend automatically** gets type-safe API client

Or simply run `task generate` to do all of the above.

### Database Layer

- **ORM**: [ent](https://entgo.io/) - type-safe code generation from schema
- **Migrations**: [Goose v3](https://github.com/pressly/goose) with embedded SQL files
- **Schema location**: `backend/internal/data/ent/schema/`
- **Migration files**: `backend/internal/data/migrations/{sqlite3,postgres}/`

**To modify database schema:**
1. Edit schema files in `backend/internal/data/ent/schema/`
2. Run `task db:generate` to regenerate ent code
3. Create migration SQL files in both `sqlite3/` and `postgres/` directories
4. Migrations run automatically on app startup

### Authentication & Multi-Tenancy

**Authentication:**
- Local username/password or OIDC
- JWT bearer tokens in `Authorization: Bearer <token>` header
- Session cookies: `hb.auth.token`, `hb.auth.remember`, `hb.auth.session`
- Middleware chain: Authentication → Tenant → Role-based access control

**Multi-Tenancy:**
- Groups are the primary unit of multi-tenancy
- Frontend sends `X-Tenant: <group-id>` header
- Backend `mwTenant` middleware validates user has access to group
- All database queries automatically scoped by group ID in repository layer

### Real-Time Cache Invalidation

**Backend EventBus** (`internal/core/services/reporting/eventbus/`):
- In-memory pub/sub with events: `tags.mutation`, `location.mutation`, `item.mutation`
- Services publish events on data changes
- WebSocket handler subscribes and broadcasts to connected clients

**Frontend WebSocket** (`composables/use-server-events.ts`):
- Connects to `/api/v1/ws/events` (authenticated, tenant-aware)
- Pinia stores listen for cache invalidation events
- Auto-reconnects with 3-second backoff

## Important Technical Details

### Environment Variables

Key environment variables (see `backend/internal/sys/config/` for full list):
- `HBOX_DATABASE_DRIVER`: `sqlite3` or `postgres`
- `HBOX_DATABASE_SQLITE_PATH`: Path to SQLite database file
- `HBOX_LOG_LEVEL`: `debug`, `info`, `warn`, `error`
- `HBOX_OPTIONS_ALLOW_REGISTRATION`: Enable/disable user registration
- For PostgreSQL: `HBOX_DATABASE_{USERNAME,PASSWORD,DATABASE,HOST,PORT,SSL_MODE}`

### API Structure

All API endpoints are under `/api/v1/`:
- **Public**: `/status`, `/users/register`, `/users/login`
- **Authenticated**: Require `Authorization: Bearer <token>` header
- **Tenant-scoped**: Most endpoints require `X-Tenant: <group-id>` header
- **WebSocket**: `/ws/events` for real-time cache invalidation

### Frontend API Client Usage

```typescript
import { useUserApi } from "~/composables/use-api";

const api = useUserApi();
const { data, error } = await api.items.getAll();
```

- All API methods return `TResponse<T>` with `{ data, error, status, response }`
- Types are auto-generated from backend Swagger spec
- Date fields are parsed from ISO strings to `Date` objects in responses

### Testing Strategy

- **Backend**: Standard Go tests in `*_test.go` files, use `go test ./...`
- **Frontend**: Vitest for unit/integration tests in `test/` directory
- **E2E**: Playwright tests in `frontend/test/`, run against live server
- **CI Flow**: `task pr` runs all validation checks

### Development Workflow

1. **Backend changes**: Edit Go code → `task go:run` (auto-generates code)
2. **Frontend changes**: Edit Vue/TS code → `pnpm dev` (hot reload)
3. **API changes**: Update handler → `task generate` → Frontend gets new types
4. **Schema changes**: Edit ent schema → `task db:generate` → Create migrations
5. **Before PR**: Run `task pr` to validate everything

### Common Gotchas

- **Always run `task generate`** after changing API handlers to sync frontend types
- **Both SQLite and PostgreSQL migrations** must be created for schema changes
- **Attachment tokens** are separate from auth tokens (used for serving protected images)
- **Date fields** in API responses are `Date | string` unions (post-processed from generated types)
- **Frontend build** is copied to `backend/app/api/static/` for embedding in single binary
- **pnpm** is required (not npm/yarn) - specific version in package.json `packageManager` field

### Docker

- **Dockerfile**: Standard build with embedded frontend
- **Dockerfile.rootless**: Runs as non-root user (UID 65532)
- **Dockerfile.hardened**: Additional security hardening
- Default port: `7745` (configurable via `HBOX_WEB_PORT`)

### Documentation

- **API Docs**: Available at `/swagger/` when running backend
- **User Docs**: VitePress site in `docs/` directory, run with `pnpm docs:dev`
- **Contributing**: See CONTRIBUTING.md for contribution guidelines
