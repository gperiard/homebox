# External Integrations

**Analysis Date:** 2026-02-01

## APIs & External Services

**Notification Services:**
- Shoutrrr (Multiple providers: Slack, Discord, Telegram, Email, etc.)
  - SDK/Client: `github.com/containrrr/shoutrrr v0.8.0`
  - Auth: URLs configured in notifier settings
  - Usage: `backend/internal/data/repo/repo_notifier.go` (validation), `backend/app/api/handlers/v1/v1_ctrl_notifiers.go`
  - URL Validation: Custom validator tag `shoutrrr` in `backend/internal/sys/validate/validate.go`

**QR Code & Barcode Services:**
- Barcode Spider API (Optional external service)
  - SDK/Client: HTTP API via go-http client
  - Auth: `HBOX_BARCODE_TOKEN_BARCODESPIDER` environment variable
  - Config: `backend/internal/sys/config/conf.go` line 102
  - Usage: Product/item barcode lookup
  - Fallback: Local QR code generation with yeqown/go-qrcode

**OpenID Connect (OIDC):**
- Generic OIDC Provider (Auth0, Keycloak, Azure AD, etc.)
  - SDK/Client: `github.com/coreos/go-oidc/v3 v3.17.0`
  - Auth: Client credentials stored in config
  - Config location: `backend/internal/sys/config/conf.go` lines 83-99 (OIDCConf struct)
  - Implementation: `backend/app/api/providers/oidc.go`
  - Features: Auto-redirect, email verification, group claims, email/name claim mapping
  - State expiry: Configurable (default 10m)

**Authentication (Local):**
- Custom local auth provider
  - Implementation: `backend/app/api/providers/local.go`
  - Password hashing: bcrypt via Go stdlib
  - JWT tokens with custom claims

## Data Storage

**Databases:**
- SQLite3
  - Driver: `github.com/mattn/go-sqlite3 v1.14.33` (cgo-based)
  - Alternative: `modernc.org/sqlite v1.44.3` (pure Go)
  - Connection: `HBOX_DATABASE_SQLITE_PATH` env var
  - Default: `./.data/homebox.db?_pragma=busy_timeout=999&_pragma=journal_mode=WAL&_fk=1&_time_format=sqlite`
  - Client: ent ORM (`entgo.io/ent v0.14.5`)

- PostgreSQL
  - Driver: `github.com/lib/pq v1.11.1`
  - Connection: `HBOX_DATABASE_*` env vars (username, password, host, port, database, ssl_mode, cert files)
  - Client: ent ORM (`entgo.io/ent v0.14.5`)
  - Default SSL mode: `require`

**File Storage:**
- Local filesystem (default)
  - Path: `HBOX_STORAGE_PREFIX_PATH` (default: `.data`)
  - Attachments stored in group-scoped directories

- Cloud storage via gocloud.dev
  - Library: `gocloud.dev v0.44.0`
  - Supported backends:
    - AWS S3
    - Azure Blob Storage
    - Google Cloud Storage
  - Configuration: Storage URI scheme (s3://, azblob://, gs://)
  - Thumbnails: Configurable via pubsub system (see below)

**Caching:**
- In-memory event bus (built-in)
  - Implementation: `backend/internal/core/services/reporting/eventbus/eventbus.go`
  - No external cache service required
  - Events: `tags.mutation`, `location.mutation`, `item.mutation`

**Pub/Sub (Message Queues):**
- In-memory (default)
  - Connection string: `mem://{{ .Topic }}` (default)
  - Used for thumbnail generation tasks

- Cloud pub/sub backends (via gocloud.dev)
  - Library: `gocloud.dev` with backend drivers
  - Supported:
    - AWS SNS/SQS: `gocloud.dev/pubsub/awssnssqs`
    - Azure Service Bus: `gocloud.dev/pubsub/azuresb`
    - GCP Pub/Sub: `gocloud.dev/pubsub/gcppubsub`
    - Apache Kafka: `gocloud.dev/pubsub/kafkapubsub`
    - NATS: `gocloud.dev/pubsub/natspubsub`
    - RabbitMQ: `gocloud.dev/pubsub/rabbitpubsub`
  - Configuration: `HBOX_DATABASE_PUBSUB_CONN_STRING` env var
  - Usage: Thumbnail generation job queue

## Authentication & Identity

**Auth Provider:**
- Dual support: Custom local auth or OIDC
  - Local implementation: `backend/app/api/providers/local.go` - Username/password with JWT
  - OIDC implementation: `backend/app/api/providers/oidc.go` - Generic OIDC provider (configurable issuer)
  - Configuration: `backend/internal/sys/config/conf.go` (OIDCConf struct, AuthConfig struct)
  - Tokens: JWT bearer tokens in `Authorization: Bearer <token>` header
  - Session cookies: `hb.auth.token`, `hb.auth.remember`, `hb.auth.session`

**Token Management:**
- JWT tokens: `github.com/golang-jwt/jwt/v5 v5.2.3`
- Attachment tokens: Separate from auth tokens (for serving protected images)
- Rate limiting: Configurable (default 5 attempts per 1 minute with backoff)

## Monitoring & Observability

**Error Tracking:**
- Not detected - Application handles errors internally

**Logs:**
- Structured logging via zerolog
  - Library: `github.com/rs/zerolog v1.34.0`
  - Configuration: `HBOX_LOG_LEVEL` env var
  - Levels: `debug`, `info`, `warn`, `error`

**Telemetry:**
- System metrics collection
  - Library: `github.com/shirou/gopsutil/v4 v4.25.12`
  - Used for memory/CPU monitoring

## CI/CD & Deployment

**Hosting:**
- Container-based
  - Dockerfile: Standard build (embeds frontend + backend)
  - Dockerfile.rootless: Non-root user (UID 65532)
  - Dockerfile.hardened: Additional security hardening
  - Default port: `7745`

**CI Pipeline:**
- GitHub Actions (see `.github/workflows/`)
- GitLab CI (see `.gitlab-ci.yml`)
- Task automation: `Taskfile.yml` for local development

## Environment Configuration

**Required env vars:**
- `HBOX_DATABASE_DRIVER` - Database type (sqlite3/postgres)
- `HBOX_WEB_PORT` - HTTP server port
- `HBOX_LOG_LEVEL` - Logging level
- For OIDC: `HBOX_OIDC_ENABLED`, `HBOX_OIDC_ISSUER_URL`, `HBOX_OIDC_CLIENT_ID`, `HBOX_OIDC_CLIENT_SECRET`
- For PostgreSQL: `HBOX_DATABASE_USERNAME`, `HBOX_DATABASE_PASSWORD`, `HBOX_DATABASE_HOST`, `HBOX_DATABASE_PORT`, `HBOX_DATABASE_DATABASE`
- For mail: `HBOX_MAILER_HOST`, `HBOX_MAILER_PORT`, `HBOX_MAILER_USERNAME`, `HBOX_MAILER_PASSWORD`, `HBOX_MAILER_FROM`

**Secrets location:**
- Environment variables only - No .env file checked in
- Deployed secrets via container orchestration (Kubernetes, Docker Compose, etc.)

## Webhooks & Callbacks

**Incoming:**
- WebSocket endpoint: `/api/v1/ws/events` - Real-time cache invalidation
  - Implementation: `backend/app/api/handlers/v1/controller.go` (melody WebSocket)
  - Purpose: Push-based updates for item/location/tag mutations
  - Frontend listener: `frontend/composables/use-server-events.ts`
  - Events: `location.mutation`, `item.mutation`, `tag.mutation`

- REST API endpoints: `/api/v1/*` - All standard CRUD operations
  - Documented via Swagger/OpenAPI at `/swagger/`
  - Generated from Go annotations using swaggo/swag

**Outgoing:**
- Notifier webhooks via Shoutrrr library
  - Configurable notification URLs (Slack, Discord, etc. webhooks)
  - Trigger: User-configured notifications for item/location/tag events

## API Documentation

**Swagger/OpenAPI:**
- Location: `backend/app/api/static/docs/docs.go`
- Generation: `task swag` runs swaggo/swag on Go handler annotations
- Publishing: Embedded in backend binary, served at `/swagger/`
- TypeScript Generation: `task typescript-types` generates frontend types from Swagger spec

**API Client:**
- Frontend auto-generated from Swagger
  - Generated to: `frontend/lib/api/classes/` and `frontend/lib/api/types/`
  - Post-processing: `backend/app/tools/typegen/main.go` cleans up types and adds date parsing
  - Usage: `frontend/composables/use-api.ts` and imported clients

## Developer Integrations

**Image Processing:**
- Metadata extraction: `github.com/evanoberholster/imagemeta v0.3.1`
- Format support: AVIF, HEIC, JPEG XL, WebP via code generators
- Thumbnail generation: Configurable via pub/sub system
  - Config: `HBOX_THUMBNAIL_WIDTH`, `HBOX_THUMBNAIL_HEIGHT` (default 500x500)

**Code Generation:**
- Database ORM: ent schema → code generation
  - Command: `task db:generate`
  - Location: `backend/internal/data/ent/schema/`

- API types: Go handlers → Swagger → TypeScript types
  - Command: `task generate` (runs swag + typescript-types)
  - Result: Type-safe frontend API client

**Label/Barcode Generation:**
- QR code: Backend yeqown/go-qrcode, Frontend zxing/library
- Label maker service: Optional external service
  - Config: `HBOX_LABELMAKER_LABEL_SERVICE_URL` and timeout
  - Fonts: Configurable regular and bold font paths

---

*Integration audit: 2026-02-01*
