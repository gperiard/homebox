# Codebase Concerns

**Analysis Date:** 2026-02-01

## Tech Debt

### TODO: Transaction Management in Attachment Updates
- Issue: Attachment metadata updates and related image operations not wrapped in a single transaction
- Files: `backend/internal/data/repo/repo_item_attachments.go:338`
- Impact: Race conditions possible between checking attachment type, updating attachment record, and modifying primary status on related photos. Multiple database calls can partially succeed.
- Fix approach: Wrap attachment update sequence in a database transaction using ent's Tx mechanism

### TODO: Incomplete Product Search Response Validation
- Issue: HTTP response status code not validated before parsing product data
- Files: `backend/app/api/handlers/v1/v1_ctrl_product_search.go:231`
- Impact: Failed API calls (non-200 responses) still attempt JSON parsing, may mask actual errors with misleading error messages
- Fix approach: Check HTTP status code before unmarshaling response body

### TODO: Nested Location Fetching Not Implemented
- Issue: Export sheet generation doesn't recursively fetch nested locations
- Files: `backend/internal/core/services/reporting/io_sheet.go:212`
- Impact: Items with nested locations only show their immediate parent location in exports, not full path hierarchy
- Fix approach: Implement recursive location path resolution for nested location structures

### TODO: Lazy-Loaded Formatter Configuration
- Issue: Currency formatter not reactive to preference changes at runtime
- Files: `frontend/composables/use-formatters.ts:44`
- Impact: Currency format may not update if user changes locale or currency preferences without page reload
- Fix approach: Make locale and currency formatting reactive using Vue computed properties with proper watchers

### Disabled Test: GroupStatistics Calculation
- Issue: Test for group statistics calculation commented out with TODO
- Files: `backend/internal/data/repo/repo_group_test.go:60-72`
- Impact: Statistics functionality (total items, tags, users, locations counts) has no regression test coverage. Bugs in statistics could go undetected.
- Fix approach: Debug and fix the test, ensure production code matches test expectations

### Disabled Test: Attachment Update Logic
- Issue: Test for attachment updates incomplete with TODO
- Files: `backend/internal/data/repo/repo_item_attachments_test.go:61`
- Impact: Attachment update path logic not fully tested, regression risk for file path handling
- Fix approach: Complete test setup and assertions

---

## Security Considerations

### Weak Hash Algorithm for Content Verification
- Risk: MD5 used alongside blake3 for file content hashing
- Files: `backend/internal/data/repo/repo_item_attachments.go:6,758-797`
- Current mitigation: MD5 used only for blob storage metadata (ContentMD5), not for security-critical content verification. Primary content hash uses blake3 (cryptographically sound).
- Recommendations: Consider removing MD5 entirely if not required by blob storage backend; if required, document that it's for deduplication only, not security

### Unsafe Panic Usage in Critical Paths
- Risk: Panic calls used in production code for error conditions instead of returning errors
- Files:
  - `backend/internal/data/repo/repo_labels.go:119` - panics on empty where clause
  - `backend/internal/core/services/service_items.go:280` - panics on nil item ID
  - `backend/internal/core/services/reporting/eventbus/eventbus.go:49,87` - panics on eventbus state errors
  - `backend/internal/sys/validate/validate.go:54` - panics on validation setup errors
- Current mitigation: panic() catches come from ent-generated code and utility packages, partially mitigated by httpkit middleware error handling
- Recommendations: Replace panic() with proper error returns; convert panics at service boundaries to 500 errors with logging

### Context.Background() Usage in Non-Test Code
- Risk: Using context.Background() in production code bypasses context cancellation and timeouts
- Files: `backend/internal/data/repo/repo_item_attachments.go:96` (in ToItemAttachment conversion)
- Impact: Queries on attached thumbnail relationships won't respect parent request deadlines
- Recommendations: Pass context through conversion functions instead of creating background contexts

### Weak Random Number Generation in Test Faker
- Risk: `math/rand` used instead of `crypto/rand` for faker test data
- Files: `backend/pkgs/faker/random.go:24,38,42`
- Impact: Test data is predictable; not suitable for security-sensitive test scenarios
- Recommendations: Use `crypto/rand` for security-related faker methods; math/rand acceptable for standard test data

### Unauthenticated Barcode API Integration
- Risk: Calls to barcodespider.com and other product lookup APIs without API authentication
- Files: `backend/app/api/handlers/v1/v1_ctrl_product_search.go`
- Current mitigation: Rate limited by upstream API
- Recommendations: Add API key authentication if available; implement rate limiting on backend side; log failed requests

---

## Test Coverage Gaps

### API Endpoint Handlers Untested
- What's not tested: 22 handler files in `backend/app/api/handlers/v1/` with 0 test files
- Files: `backend/app/api/handlers/v1/*.go` (no corresponding `*_test.go` files exist)
- Risk: API endpoints (items, locations, groups, attachments, auth, product search) have no unit test coverage. Refactors and bug fixes risk breaking endpoints without detection until integration/E2E tests.
- Priority: **High** - API layer is critical path

### Middleware and Authentication Untested
- What's not tested: HTTP middleware chain (auth tokens, tenant validation, role checking, error handling)
- Files: `backend/app/api/middleware.go` (362 lines, no test file)
- Risk: Authentication bypass or authorization bugs could go undetected. Middleware behavior during edge cases (expired tokens, missing headers) untested.
- Priority: **High** - Security-critical code

### Data Repository Methods Partially Tested
- What's not tested: Attachment operations beyond basic CRUD, complex query operations
- Files: `backend/internal/data/repo/repo_item_attachments_test.go` (has TODOs, incomplete setup)
- Risk: File path handling, thumbnail generation, and storage integration bugs not caught by tests
- Priority: **High** - File handling is risky

### Frontend Test Coverage
- What's not tested: 643 Vue components in `frontend/` with only 85 test files
- Files: Uneven distribution, many UI components untested
- Risk: UI regressions not caught by automated tests
- Priority: **Medium** - E2E tests provide some coverage

---

## Performance Bottlenecks

### File Upload Processing Performance
- Problem: Full file buffering to memory for thumbnail generation and hashing
- Files: `backend/internal/data/repo/repo_item_attachments.go:768-780`
- Cause: `io.Copy` to buffer, then streaming hashing (blake3, md5) in MultiWriter, then separate thumbnail processing. For large files (100MB limit), this requires 100MB+ memory allocation.
- Improvement path:
  - Stream thumbnail generation in parallel with buffering
  - Consider disk-based temporary files for very large uploads
  - Implement progressive thumbnail generation for video files

### Recursive Queries in Location Paths
- Problem: `PathForLoc()` called for each item during export, potentially N+1 queries
- Files: `backend/internal/core/services/reporting/io_sheet.go:215`
- Cause: No batch query optimization for retrieving location hierarchies
- Improvement path: Batch load location paths, implement path caching for export operations

### Database Query N+1 in Attachment Conversion
- Problem: `QueryThumbnail().FirstX()` called for every attachment during deserialization
- Files: `backend/internal/data/repo/repo_item_attachments.go:96`
- Cause: Thumbnail relation loaded one-by-one instead of batch loaded
- Improvement path: Use ent's eager loading or batch queries when returning lists of attachments

---

## Fragile Areas

### Attachment Storage and Path Handling
- Files: `backend/internal/data/repo/repo_item_attachments.go` (886 lines, complex path logic)
- Why fragile:
  - Multiple path representations (relative, absolute, blob storage URLs, filesystem paths)
  - Platform-specific path separator handling (Windows backslash vs Unix forward slash)
  - Context-dependent path interpretation (file system vs blob storage)
  - Recent migration from absolute to relative paths (20250826000000_make_attachment_paths_relative.sql) suggests previous bugs
- Safe modification:
  - Add comprehensive path normalization tests across all supported storage backends
  - Use dedicated path utility functions consistently
  - Test with Windows-style paths even on Unix systems
- Test coverage: Missing tests in `repo_item_attachments_test.go`

### Item Duplication Logic
- Files: `backend/internal/data/repo/repo_items.go:1-500`
- Why fragile:
  - Complex option struct with many boolean flags (copyMaintenance, copyAttachments, copyCustomFields)
  - Parent-child relationship syncing with optional location inheritance
  - Multiple related entities (attachments, fields, tags, maintenance entries) must be duplicated consistently
- Safe modification:
  - Add transaction tests for full duplication operations
  - Test matrix for all DuplicateOptions combinations
- Test coverage: Limited

### ORM Code Generation and Migrations
- Files: `backend/internal/data/ent/schema/`, migration files
- Why fragile:
  - Recent migrations rename and restructure core tables (20251128120200_recreate_item_templates.sql, 20251228214900_rename_labels_to_tags.sql)
  - Go-based migrations (sync_children.go) need runtime compatibility checking
  - Both SQLite and PostgreSQL migration files must stay in sync
- Safe modification:
  - Always create paired migrations in both sqlite3/ and postgres/ directories
  - Test migrations on both empty databases and existing data
  - Add migration rollback tests
- Test coverage: No migration rollback tests visible

### Event Bus and WebSocket Cache Invalidation
- Files: `backend/internal/core/services/reporting/eventbus/eventbus.go`
- Why fragile:
  - In-memory pub/sub with panic() on usage errors (not recoverable)
  - No persistence, events lost if subscribers disconnect
  - Potential race conditions in event publication/subscription
- Safe modification:
  - Add comprehensive logging for event bus state
  - Consider persistent event queue for critical cache invalidation
  - Test concurrent subscription/publication
- Test coverage: No dedicated eventbus tests visible

---

## Missing Critical Features

### Rate Limiting
- Problem: No per-user or per-IP rate limiting on API endpoints
- Blocks: Cannot prevent brute force attacks on login, API abuse
- Impact: Production deployments vulnerable to credential stuffing and DoS

### Audit Logging
- Problem: No comprehensive audit trail for sensitive operations (user creation, permission changes, data exports)
- Blocks: Cannot track who changed what and when for compliance
- Impact: Security investigations and compliance audits have no data trail

### Database Connection Pooling Configuration
- Problem: No visible connection pool size limits or timeout configuration
- Blocks: Cannot prevent connection exhaustion attacks
- Impact: Resource limits not tunable per deployment needs

### File Upload Virus Scanning
- Problem: No antivirus or malware scanning for uploaded files
- Blocks: Cannot detect malicious files
- Impact: Malicious files could be stored and served to users

### Encryption for Attachments at Rest
- Problem: Files stored unencrypted in blob storage
- Blocks: Cannot meet compliance requirements for encrypted data at rest
- Impact: Sensitive home inventory data exposed if storage backend is compromised

---

## Known Bugs and Limitations

### Import Test Data Verification Issue
- Symptoms: GroupStatistics test fails when run individually but data works in production
- Files: `backend/internal/data/repo/repo_group_test.go:60`
- Trigger: Running `task go:test -- -run TestGroup_GroupStatistics`
- Workaround: Run full test suite, or manually verify statistics through API
- Root cause: Unknown (test setup issue vs. test data issue vs. production code issue)

### Thumbnail Generation Boundary Condition
- Symptoms: Possible thumbnail generation failures for very small images
- Files: `backend/internal/data/repo/repo_item_attachments.go:820-830`
- Trigger: Image with dimensions < configured maximum
- Workaround: None documented
- Root cause: calculateThumbnailDimensions returns original dimensions for small images, but no validation that upstream code handles unchanged dimensions

### Product Search Pagination Inconsistency
- Symptoms: Barcode search results pagination may not work as expected with multiple products
- Files: `backend/app/api/handlers/v1/v1_ctrl_product_search.go`
- Trigger: Searching for barcodes with results across multiple sources
- Workaround: None visible
- Risk: User gets unexpected result count or missing results

---

## Dependency at Risk

### deprecated go-jwt-middleware Usage Pattern
- Risk: JWT handling pattern uses older approaches; JWT library versions should be reviewed
- Files: `backend/app/api/providers/` (OIDC and auth token handling)
- Impact: Security vulnerabilities in JWT validation could go unpatched if using outdated patterns
- Migration plan: Audit JWT validation against current best practices; consider upgrading coreos/go-oidc if new major versions available

### Image Processing Library Dependencies
- Risk: Multiple image format libraries (avif, heic, jpegxl, webp) add surface area for image bombs and processing DoS
- Files: `backend/internal/data/repo/repo_item_attachments.go:17-21`
- Impact: Malicious image files could cause CPU exhaustion or memory exhaustion during thumbnail generation
- Mitigation: Configured 100MB file size limit, but no image format-specific validation
- Recommendation: Add image dimension limits (max 10000x10000 pixels), timeout on thumbnail generation

### gocloud.dev Blob Storage Abstraction
- Risk: Supports multiple backends (file, S3, GCS, Azure) with different consistency models
- Files: `backend/internal/data/repo/repo_item_attachments.go:34-49`
- Impact: Write-after-read consistency assumptions vary by backend; eventual consistency not explicitly handled
- Recommendation: Document consistency guarantees per storage backend; add retry logic for listing operations

---

## Scaling Limits

### In-Memory Event Bus Capacity
- Current capacity: Unbounded event queue, fixed number of subscribers per event type
- Limit: Memory exhaustion if subscribers fall behind or event production rate exceeds consumption
- Scaling path: Implement persistent event queue (Redis, Kafka), implement backpressure/subscriber timeouts

### Single SQLite3 Database Bottleneck
- Current capacity: SQLite3 supports single writer at a time
- Limit: Write operations block each other; concurrent API requests serialize on database writes
- Scaling path: Migrate to PostgreSQL for production, add read replicas for read-heavy workloads

### Thumbnail Generation Memory Usage
- Current capacity: Full file buffered to memory (up to 100MB per request)
- Limit: Server memory exhaustion with concurrent large file uploads
- Scaling path: Implement disk-based temporary files, stream processing, or separate thumbnail generation service

### Frontend SPA Bundle Size Growth
- Current capacity: All 643 Vue components bundled into single SPA
- Limit: Slow initial load times as features are added
- Scaling path: Implement route-based code splitting, lazy load heavy components

---

## Code Quality Issues

### Inconsistent Error Handling Patterns
- Issue: Mix of returning errors, panicking, and silent failures in same codebase
- Files: Throughout `backend/internal/`
- Impact: Difficult to audit error paths; inconsistent error propagation
- Approach: Standardize on error returns at all layers, convert panics to errors

### Inconsistent Test Patterns
- Issue: Some packages have comprehensive tests, others have zero tests
- Files: API handlers (0% tested), repositories (50% tested), services (variable)
- Impact: Test coverage impossible to verify across codebase; test patterns not standardized
- Approach: Establish minimum test coverage requirements per package type

### Documentation Gaps in Complex Logic
- Issue: Complex attachment path handling, migration logic, and thumbnail generation lack detailed comments
- Files: `backend/internal/data/repo/repo_item_attachments.go`, migration files
- Impact: High barrier to entry for contributors, more defects likely
- Approach: Add detailed step-by-step comments explaining complex algorithms

---

*Concerns audit: 2026-02-01*
