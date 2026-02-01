# Technology Stack

**Analysis Date:** 2026-02-01

## Languages

**Primary:**
- Go 1.25 - Backend API server with chi router and ent ORM
- TypeScript 5.9.2 - Frontend with Vue 3 and Nuxt 4
- Vue 3.5.20 - Frontend UI framework

**Secondary:**
- SQL (SQLite3, PostgreSQL) - Database DDL via Goose migrations
- YAML - Configuration files
- HTML/CSS - Generated web pages and PWA manifests

## Runtime

**Environment:**
- Go 1.25 - Backend runtime
- Node.js (via pnpm) - Frontend build and dev tools

**Package Manager:**
- pnpm 9.1.4 - Frontend dependency management
- Go modules - Backend dependency management
- Lockfile: `pnpm-lock.yaml` (frontend), `go.sum` (backend)

## Frameworks

**Core:**
- Nuxt 4.2.2 - Frontend SPA framework (SSR disabled)
- Chi v5.2.4 - Go HTTP router and middleware
- ent v0.14.5 - Go ORM with code generation

**Testing:**
- vitest 3.2.4 - Frontend unit/integration tests
- Playwright 1.58.0 - E2E testing framework
- testify 1.11.1 - Go test assertions
- Go built-in testing - Backend unit tests

**Build/Dev:**
- Vite 7.3.1 - Frontend bundler
- Task (Taskfile.yml) - Project build automation
- swaggo/swag 1.16.6 - Go API documentation generation
- Goose v3.26.0 - Go database migration tool

## Key Dependencies

**Critical:**
- ent v0.14.5 - Type-safe database layer with schema-driven code generation
- go-chi/chi/v5 v5.2.4 - HTTP routing with middleware support
- coreos/go-oidc/v3 v3.17.0 - OIDC authentication provider
- pinia 3.0.4 - Frontend state management
- vueuse/core 13.9.0 - Vue 3 composables library

**Infrastructure:**
- lib/pq v1.11.1 - PostgreSQL driver
- mattn/go-sqlite3 v1.14.33 - SQLite3 driver
- modernc.org/sqlite v1.44.3 - Pure-Go SQLite implementation
- gorilla/websocket v1.5.3 - WebSocket support (via melody)
- olahol/melody v1.4.0 - Go WebSocket framework
- zerolog 1.34.0 - Structured logging
- containrrr/shoutrrr v0.8.0 - Notification service abstraction (Slack, Discord, Email, etc.)

**Storage:**
- gocloud.dev v0.44.0 - Abstraction for cloud storage with in-memory, AWS S3, Azure, GCP support
- gocloud.dev/pubsub/kafkapubsub, natspubsub, rabbitpubsub, awssnssqs, azuresb, gcppubsub - Cloud pubsub backends

**Media Processing:**
- evanoberholster/imagemeta v0.3.1 - Image metadata extraction
- gen2brain/avif v0.4.4 - AVIF image codec
- gen2brain/heic v0.4.9 - HEIC/HEIF image codec
- gen2brain/webp v0.5.5 - WebP image codec
- gen2brain/jpegxl v0.4.5 - JPEG XL codec
- zxing/library v0.21.3 - QR/barcode reading and generation (frontend)

**Authentication & Security:**
- golang-jwt/jwt/v5 v5.2.3 - JWT token handling
- crypto/bcrypt (standard library) - Password hashing (used via Go stdlib)
- coreos/go-oidc/v3 v3.17.0 - OIDC provider integration

**Utilities:**
- google/uuid v1.6.0 - UUID generation
- go-playground/validator/v10 v10.30.1 - Data validation
- ardanlabs/conf/v3 v3.10.0 - Configuration parsing from env/files
- gocarina/gocsv v0.0.0-20240520201108-78e41c74b4b1 - CSV import/export
- skip2/go-qrcode v0.0.0-20200617195104-da1b6568686e - QR code generation (backend)
- yeqown/go-qrcode/v2 v2.2.5 - Alternative QR code library
- swaggo/http-swagger/v2 v2.0.2 - Swagger UI for API docs

**Frontend UI:**
- shadcn-nuxt 2.2.0 - Headless UI components powered by Radix UI
- tailwindcss 3.4.19 - Utility-first CSS framework
- @tailwindcss/forms v0.5.11 - Form styling
- @tailwindcss/typography v0.5.19 - Prose typography
- @tailwindcss/aspect-ratio v0.4.2 - Aspect ratio utilities
- lucide-vue-next v0.542.0 - SVG icon library
- reka-ui v2.8.0 - Radix UI Vue components
- vue-sonner v2.0.9 - Toast notifications
- @vuepic/vue-datepicker v11.0.3 - Date picker component
- @tanstack/vue-table v8.21.3 - Headless table library
- vaul-vue v0.4.1 - Drawer/modal component

**Frontend Utilities:**
- date-fns 4.1.0 - Date manipulation and formatting
- fuzzysort 3.1.0 - Fuzzy search/filtering
- dompurify 3.3.1 - HTML sanitization
- @vueuse/router v13.9.0 - Router composition utilities
- @vueuse/nuxt v13.9.0 - VueUse integration for Nuxt
- class-variance-authority v0.7.1 - Component variant management
- clsx v2.1.1 - Class name utilities
- tailwind-merge v3.4.0 - Tailwind class merging
- semver v7.7.3 - Semantic versioning
- markdown-it v14.1.0 - Markdown parsing
- @mdit/plugin-img-size v0.22.5 - Markdown image size plugin

**Frontend Build/Dev:**
- unplugin-icons v22.5.0 - Icon auto-importing
- @vite-pwa/nuxt v1.1.0 - PWA support with Workbox
- @nuxtjs/color-mode v3.5.2 - Dark mode support
- @nuxtjs/tailwindcss v6.14.0 - Tailwind integration
- @pinia/nuxt v0.11.3 - Pinia store integration
- vue-i18n v11.2.8 - Internationalization
- h3 v1.15.5 - HTTP utilities
- http-proxy v1.18.1 - HTTP proxy for dev server

## Configuration

**Environment:**
- `HBOX_DATABASE_DRIVER` - `sqlite3` or `postgres`
- `HBOX_DATABASE_SQLITE_PATH` - SQLite file path with WAL and pragmas
- `HBOX_DATABASE_PUBSUB_CONN_STRING` - Cloud pubsub connection URI (default: in-memory)
- `HBOX_WEB_PORT` - HTTP server port (default: 7745)
- `HBOX_LOG_LEVEL` - `debug`, `info`, `warn`, `error`
- `HBOX_MODE` - `development` or `production`
- OIDC: `HBOX_OIDC_ENABLED`, `HBOX_OIDC_ISSUER_URL`, `HBOX_OIDC_CLIENT_ID`, `HBOX_OIDC_CLIENT_SECRET`
- Mail: `HBOX_MAILER_HOST`, `HBOX_MAILER_PORT`, `HBOX_MAILER_USERNAME`, `HBOX_MAILER_PASSWORD`, `HBOX_MAILER_FROM`
- PostgreSQL: `HBOX_DATABASE_USERNAME`, `HBOX_DATABASE_PASSWORD`, `HBOX_DATABASE_HOST`, `HBOX_DATABASE_PORT`, `HBOX_DATABASE_DATABASE`

**Build:**
- Nuxt config: `frontend/nuxt.config.ts`
- TypeScript: `frontend/tsconfig.json`
- Tailwind: Default shadcn-nuxt config with custom theme
- ESLint: `frontend/.eslintrc` (Nuxt ESLint v1.13.0)
- Go config parsing: `backend/internal/sys/config/conf.go` (ardanlabs/conf)

## Platform Requirements

**Development:**
- Go 1.25+
- Node.js with pnpm 9.1.4
- SQLite3 development files (for go-sqlite3)
- PostgreSQL client libraries (for lib/pq, if using PostgreSQL)

**Production:**
- Container: Docker with standard or rootless/hardened variants
- Database: SQLite3 (file-based, no server) or PostgreSQL server
- Storage: Local filesystem or cloud storage (S3, Azure Blob, GCP Storage)
- Networking: HTTP/HTTPS with WebSocket support

---

*Stack analysis: 2026-02-01*
