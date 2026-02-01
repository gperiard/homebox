# Phase 1: Database Foundation - Research

**Researched:** 2026-02-01
**Domain:** Ent ORM schema design, database migrations (SQLite3 & PostgreSQL)
**Confidence:** HIGH

## Summary

Phase 1 requires creating a new MaintenancePlan entity using Ent ORM and updating the existing MaintenanceEntry schema to add an optional foreign key relationship. The research confirms that this codebase follows established Ent ORM patterns with BaseMixin for UUID primary keys and timestamps, uses Goose v3 for versioned migrations supporting both SQLite3 and PostgreSQL, and follows a clear separation between schema definition (ent/schema/) and migration files (migrations/{sqlite3,postgres}/).

The standard approach for this phase is:
1. Define the MaintenancePlan schema using Ent's declarative API with BaseMixin
2. Update MaintenanceEntry schema to add the optional maintenance_plan_id field
3. Use edge.From().Field() pattern to expose foreign keys for direct querying
4. Add entsql.Annotation with OnDelete(entsql.SetNull) for plan deletion to orphan entries
5. Generate ent code which produces migration scaffolding
6. Create manual Goose migrations for both databases with proper indexes

**Primary recommendation:** Use entsql.OnDelete(entsql.SetNull) on the MaintenanceEntry edge to ensure plan deletion orphans entries rather than cascading delete, preserving maintenance history as specified in the design document.

## Standard Stack

The established libraries/tools for this domain:

### Core
| Library | Version | Purpose | Why Standard |
|---------|---------|---------|--------------|
| entgo.io/ent | Latest (v0.12+) | Type-safe ORM with code generation | Official HomeBox ORM, schema-as-code pattern, multi-database support |
| github.com/pressly/goose/v3 | v3.8.0 | Database migration tool | Embedded in codebase, supports both SQLite3 and PostgreSQL |
| github.com/google/uuid | Latest | UUID generation and types | Used throughout codebase for entity IDs |

### Supporting
| Library | Version | Purpose | When to Use |
|---------|---------|---------|-------------|
| entgo.io/ent/dialect/entsql | Latest | SQL annotations for edges | Always use for foreign key cascade behavior configuration |

### Alternatives Considered
| Instead of | Could Use | Tradeoff |
|------------|-----------|----------|
| Ent ORM | GORM | Ent provides stronger type safety and is already established in codebase |
| Goose | golang-migrate | Goose is already configured with embedded files, migration would add complexity |
| Manual migrations | Ent Atlas | Ent Atlas auto-generates migrations but isn't configured in this project |

**Installation:**
No new dependencies required - all libraries already in go.mod.

## Architecture Patterns

### Recommended Project Structure
```
backend/internal/data/
├── ent/
│   ├── schema/
│   │   ├── maintenance_plan.go     # NEW: MaintenancePlan entity
│   │   ├── maintenance_entry.go    # UPDATED: Add maintenance_plan_id field
│   │   ├── item.go                 # UPDATED: Add maintenance_plans edge
│   │   └── mixins/
│   │       └── base.go             # Provides UUID id, created_at, updated_at
│   └── generate.go                 # Ent code generation directive
└── migrations/
    ├── sqlite3/
    │   └── 20260201000000_maintenance_plans.sql    # NEW
    └── postgres/
        └── 20260201000000_maintenance_plans.sql    # NEW
```

### Pattern 1: Ent Schema Definition with BaseMixin
**What:** Use BaseMixin to automatically include id, created_at, updated_at fields
**When to use:** All persistent entities in this codebase use BaseMixin
**Example:**
```go
// Source: backend/internal/data/ent/schema/maintenance_entry.go (existing pattern)
package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/edge"
	"github.com/google/uuid"
	"github.com/sysadminsmedia/homebox/backend/internal/data/ent/schema/mixins"
)

type MaintenancePlan struct {
	ent.Schema
}

func (MaintenancePlan) Mixin() []ent.Mixin {
	return []ent.Mixin{
		mixins.BaseMixin{}, // Provides id, created_at, updated_at
	}
}

func (MaintenancePlan) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("item_id", uuid.UUID{}),
		field.String("name").
			MaxLen(255).
			NotEmpty(),
		field.String("description").
			MaxLen(2500).
			Optional(),
		field.Int("interval_days").
			Positive(),
		field.Float("cost").
			Default(0.0),
		field.Bool("active").
			Default(true),
	}
}
```

### Pattern 2: Edge Relationships with Field Exposure
**What:** Use edge.From().Field() to expose foreign key fields for direct querying
**When to use:** When you need to query by foreign key without loading the relationship
**Example:**
```go
// Source: https://entgo.io/docs/schema-edges/
func (MaintenancePlan) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("item", Item.Type).
			Field("item_id").        // Exposes item_id as queryable field
			Ref("maintenance_plans"). // References "maintenance_plans" edge on Item
			Required(),              // item_id is NOT NULL
	}
}

// On MaintenanceEntry (updated)
func (MaintenanceEntry) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("item", Item.Type).
			Field("item_id").
			Ref("maintenance_entries").
			Required().
			Unique(),
		edge.From("maintenance_plan", MaintenancePlan.Type).
			Field("maintenance_plan_id").
			Ref("entries").
			Unique(),  // One-to-many: each entry belongs to at most one plan
			// Note: NOT Required() - entries can exist without a plan
	}
}
```

### Pattern 3: Cascade Behavior with entsql.Annotation
**What:** Configure database-level foreign key actions using entsql annotations
**When to use:** Always configure OnDelete behavior for foreign keys to match business logic
**Example:**
```go
// Source: https://entgo.io/docs/schema-annotations/
import (
	"entgo.io/ent/dialect/entsql"
)

// On Item schema - cascade delete plans when item deleted
func (Item) Edges() []ent.Edge {
	owned := func(s string, t any) ent.Edge {
		return edge.To(s, t).
			Annotations(entsql.Annotation{
				OnDelete: entsql.Cascade,
			})
	}

	return []ent.Edge{
		// ... existing edges ...
		owned("maintenance_entries", MaintenanceEntry.Type),
		owned("maintenance_plans", MaintenancePlan.Type), // NEW
	}
}

// On MaintenancePlan schema - set null on entries when plan deleted
func (MaintenancePlan) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("item", Item.Type).
			Field("item_id").
			Ref("maintenance_plans").
			Required(),
		edge.To("entries", MaintenanceEntry.Type).
			Annotations(entsql.Annotation{
				OnDelete: entsql.SetNull, // Orphan entries when plan deleted
			}),
	}
}
```

### Pattern 4: Goose Migration Structure
**What:** SQL files with `-- +goose Up` directive, timestamped naming
**When to use:** All schema changes require migrations for both SQLite3 and PostgreSQL
**Example:**
```sql
-- Source: backend/internal/data/migrations/sqlite3/20251123000000_add_oidc_identity.sql
-- +goose Up
-- Add maintenance_plans table
CREATE TABLE maintenance_plans (
    id TEXT PRIMARY KEY,
    item_id TEXT NOT NULL,
    name TEXT NOT NULL,
    description TEXT,
    interval_days INTEGER NOT NULL CHECK(interval_days > 0),
    cost REAL NOT NULL DEFAULT 0.0,
    active INTEGER NOT NULL DEFAULT 1,
    created_at DATETIME NOT NULL,
    updated_at DATETIME NOT NULL,
    FOREIGN KEY (item_id) REFERENCES items(id) ON DELETE CASCADE
);

CREATE INDEX idx_maintenance_plans_item_id ON maintenance_plans(item_id);
```

### Pattern 5: Index Strategy for Foreign Keys
**What:** Create indexes on all foreign key columns for query performance
**When to use:** Always - PostgreSQL and SQLite don't auto-index foreign keys
**Example:**
```sql
-- Source: https://www.percona.com/blog/should-i-create-an-index-on-foreign-keys-in-postgresql/
-- Always index foreign keys for JOIN performance
CREATE INDEX idx_maintenance_plans_item_id ON maintenance_plans(item_id);
CREATE INDEX idx_maintenance_entries_plan_id ON maintenance_entries(maintenance_plan_id);

-- Composite index for scheduled entry lookups
CREATE INDEX idx_maintenance_entries_scheduled_lookup
ON maintenance_entries(item_id, maintenance_plan_id, scheduled_date)
WHERE date IS NULL OR date = ''; -- SQLite partial index syntax
```

### Anti-Patterns to Avoid
- **Don't modify existing migrations** - Once deployed, create a new migration instead of editing existing files
- **Don't use CASCADE delete on MaintenancePlan->MaintenanceEntry** - Design requires preserving history, use SET NULL instead
- **Don't forget Field() on edges with exposed foreign keys** - Without Field(), foreign key isn't accessible without loading relationship
- **Don't skip indexes on foreign keys** - PostgreSQL/SQLite require manual index creation for FK columns
- **Don't assume migrations auto-generate from ent schema** - This project uses manual Goose migrations, not Ent Atlas

## Don't Hand-Roll

Problems that look simple but have existing solutions:

| Problem | Don't Build | Use Instead | Why |
|---------|-------------|-------------|-----|
| UUID generation | Custom UUID strings | github.com/google/uuid | Already in codebase, proper UUID v4 implementation |
| Migration versioning | Custom version tracking | Goose embedded migrations | Handles up/down, version tracking, embedded FS |
| Timestamp management | Manual time.Now() calls | BaseMixin | Automatic created_at/updated_at with immutability |
| Foreign key field exposure | Manually adding duplicate fields | edge.Field() pattern | Ent generates proper getters/setters, maintains consistency |
| Cascade delete configuration | Application-level deletion logic | entsql.Annotation | Database-level constraints are faster and more reliable |

**Key insight:** Ent's code generation handles boilerplate that would be error-prone to hand-write. Trust the patterns established in the codebase (mixins, edge builders, annotations) rather than creating parallel implementations.

## Common Pitfalls

### Pitfall 1: Forgetting to Add Inverse Edge
**What goes wrong:** Define MaintenancePlan edge on Item but forget "entries" edge on MaintenancePlan
**Why it happens:** Design doc shows one direction, easy to miss the inverse
**How to avoid:**
- Item needs: `edge.To("maintenance_plans", MaintenancePlan.Type)` with CASCADE
- MaintenancePlan needs: `edge.To("entries", MaintenanceEntry.Type)` with SET NULL
- MaintenanceEntry needs: `edge.From("maintenance_plan", MaintenancePlan.Type).Field("maintenance_plan_id").Ref("entries").Unique()`
**Warning signs:** Ent code generation fails with "edge X references edge Y but no back-reference found"

### Pitfall 2: Using Required() on Optional Relationships
**What goes wrong:** Adding Required() to MaintenanceEntry's maintenance_plan edge
**Why it happens:** Copy-paste from required relationships like item_id
**How to avoid:**
- Read design carefully: "Add optional relationship to plan"
- maintenance_plan_id must be nullable to support manual entries
- Only use Required() when NOT NULL constraint is desired
**Warning signs:** Cannot create manual maintenance entries without a plan

### Pitfall 3: Wrong Cascade Delete Direction
**What goes wrong:** Using CASCADE instead of SET NULL on plan->entries relationship
**Why it happens:** CASCADE is more common, seems like the default
**How to avoid:**
- Design explicitly states: "Deletes the plan only... Does NOT delete any maintenance entries"
- Use entsql.SetNull to orphan entries when plan deleted
- Test with: Create plan -> Create entries -> Delete plan -> Verify entries still exist with null plan_id
**Warning signs:** Deleting a plan removes all historical maintenance records

### Pitfall 4: Inconsistent SQLite vs PostgreSQL Migrations
**What goes wrong:** Different column types, constraints, or indexes between databases
**Why it happens:** SQL dialects have different syntax and defaults
**How to avoid:**
- SQLite: Use TEXT for UUID, INTEGER for boolean (1/0), REAL for float, DATETIME for timestamps
- PostgreSQL: Use UUID type, BOOLEAN, DOUBLE PRECISION, TIMESTAMPTZ
- Both need explicit indexes on foreign keys
- Partial index syntax differs: SQLite uses `WHERE date IS NULL`, PostgreSQL uses `WHERE completed_date IS NULL`
**Warning signs:** Tests pass on SQLite but fail on PostgreSQL in CI

### Pitfall 5: Forgetting to Run Code Generation
**What goes wrong:** Schema changes made but ent code not regenerated
**Why it happens:** Manual workflow step, easy to forget
**How to avoid:**
- Always run `task db:generate` after schema changes
- Then run `task generate` to regenerate Swagger and TypeScript types
- Or use `task go:run` which depends on generate task
- Check git diff to verify generated files changed
**Warning signs:** Compiler errors about missing methods or types

### Pitfall 6: Migration Timestamp Conflicts
**What goes wrong:** Multiple developers create migrations with same or conflicting timestamps
**Why it happens:** Timestamp format is manual, easy to collide
**How to avoid:**
- Use format: YYYYMMDDHHmmss (e.g., 20260201143000)
- Check existing migrations before choosing timestamp
- For this phase, use a single timestamp for both SQLite3 and PostgreSQL versions
**Warning signs:** Goose fails with "duplicate version" or migrations run out of order

### Pitfall 7: Not Testing Both Databases
**What goes wrong:** Schema works on SQLite but breaks on PostgreSQL or vice versa
**Why it happens:** SQLite is more permissive, PostgreSQL enforces stricter typing
**How to avoid:**
- Test with `task go:run` (SQLite) during development
- Test with `task go:run:postgresql` before committing
- CI runs tests on both databases
**Warning signs:** CI failures on PostgreSQL tests after SQLite tests pass

## Code Examples

Verified patterns from official sources and existing codebase:

### Complete MaintenancePlan Schema
```go
// Source: docs/plans/2026-01-30-maintenance-plans-design.md + ent best practices
package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"github.com/google/uuid"
	"github.com/sysadminsmedia/homebox/backend/internal/data/ent/schema/mixins"
)

type MaintenancePlan struct {
	ent.Schema
}

func (MaintenancePlan) Mixin() []ent.Mixin {
	return []ent.Mixin{
		mixins.BaseMixin{}, // id, created_at, updated_at
	}
}

func (MaintenancePlan) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("item_id", uuid.UUID{}),
		field.String("name").
			MaxLen(255).
			NotEmpty(),
		field.String("description").
			MaxLen(2500).
			Optional(),
		field.Int("interval_days").
			Positive(),
		field.Float("cost").
			Default(0.0),
		field.Bool("active").
			Default(true),
	}
}

func (MaintenancePlan) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("item", Item.Type).
			Field("item_id").
			Ref("maintenance_plans").
			Required(),
		edge.To("entries", MaintenanceEntry.Type).
			Annotations(entsql.Annotation{
				OnDelete: entsql.SetNull, // CRITICAL: Orphan entries, don't delete
			}),
	}
}
```

### Updated MaintenanceEntry Schema
```go
// Source: backend/internal/data/ent/schema/maintenance_entry.go (updated)
package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"github.com/google/uuid"
	"github.com/sysadminsmedia/homebox/backend/internal/data/ent/schema/mixins"
)

type MaintenanceEntry struct {
	ent.Schema
}

func (MaintenanceEntry) Mixin() []ent.Mixin {
	return []ent.Mixin{
		mixins.BaseMixin{},
	}
}

func (MaintenanceEntry) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("item_id", uuid.UUID{}),
		field.UUID("maintenance_plan_id", uuid.UUID{}).Optional(), // NEW: nullable FK
		field.Time("date").
			Optional(),
		field.Time("scheduled_date").
			Optional(),
		field.String("name").
			MaxLen(255).
			NotEmpty(),
		field.String("description").
			MaxLen(2500).
			Optional(),
		field.Float("cost").
			Default(0.0),
	}
}

func (MaintenanceEntry) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("item", Item.Type).
			Field("item_id").
			Ref("maintenance_entries").
			Required().
			Unique(),
		edge.From("maintenance_plan", MaintenancePlan.Type). // NEW: optional plan relationship
			Field("maintenance_plan_id").
			Ref("entries").
			Unique(), // Each entry belongs to at most one plan
	}
}
```

### Updated Item Schema (edges only)
```go
// Source: backend/internal/data/ent/schema/item.go (partial update)
func (Item) Edges() []ent.Edge {
	owned := func(s string, t any) ent.Edge {
		return edge.To(s, t).
			Annotations(entsql.Annotation{
				OnDelete: entsql.Cascade,
			})
	}

	return []ent.Edge{
		// ... existing edges ...
		owned("maintenance_entries", MaintenanceEntry.Type),
		owned("maintenance_plans", MaintenancePlan.Type), // NEW: cascade delete plans
	}
}
```

### SQLite3 Migration
```sql
-- Source: Design doc + SQLite best practices
-- File: backend/internal/data/migrations/sqlite3/20260201000000_maintenance_plans.sql
-- +goose Up
-- Add maintenance_plans table
CREATE TABLE maintenance_plans (
    id TEXT PRIMARY KEY,
    item_id TEXT NOT NULL,
    name TEXT NOT NULL,
    description TEXT,
    interval_days INTEGER NOT NULL CHECK(interval_days > 0),
    cost REAL NOT NULL DEFAULT 0.0,
    active INTEGER NOT NULL DEFAULT 1,
    created_at DATETIME NOT NULL,
    updated_at DATETIME NOT NULL,
    FOREIGN KEY (item_id) REFERENCES items(id) ON DELETE CASCADE
);

-- Index for efficient lookup of plans by item
CREATE INDEX idx_maintenance_plans_item_id ON maintenance_plans(item_id);

-- Add maintenance_plan_id to maintenance_entries
ALTER TABLE maintenance_entries
ADD COLUMN maintenance_plan_id TEXT REFERENCES maintenance_plans(id) ON DELETE SET NULL;

-- Index for performance
CREATE INDEX idx_maintenance_entries_plan_id ON maintenance_entries(maintenance_plan_id);

-- Composite index for scheduled entry lookups (duplicate prevention)
CREATE INDEX idx_maintenance_entries_scheduled_lookup
ON maintenance_entries(item_id, maintenance_plan_id, scheduled_date)
WHERE date IS NULL OR date = '';
```

### PostgreSQL Migration
```sql
-- Source: Design doc + PostgreSQL best practices
-- File: backend/internal/data/migrations/postgres/20260201000000_maintenance_plans.sql
-- +goose Up
-- Add maintenance_plans table
CREATE TABLE maintenance_plans (
    id UUID PRIMARY KEY,
    item_id UUID NOT NULL,
    name VARCHAR(255) NOT NULL,
    description VARCHAR(2500),
    interval_days INTEGER NOT NULL CHECK(interval_days > 0),
    cost DOUBLE PRECISION NOT NULL DEFAULT 0.0,
    active BOOLEAN NOT NULL DEFAULT true,
    created_at TIMESTAMPTZ NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL,
    FOREIGN KEY (item_id) REFERENCES items(id) ON DELETE CASCADE
);

-- Index for efficient lookup of plans by item
CREATE INDEX idx_maintenance_plans_item_id ON maintenance_plans(item_id);

-- Add maintenance_plan_id to maintenance_entries
ALTER TABLE maintenance_entries
ADD COLUMN maintenance_plan_id UUID REFERENCES maintenance_plans(id) ON DELETE SET NULL;

-- Index for performance
CREATE INDEX idx_maintenance_entries_plan_id ON maintenance_entries(maintenance_plan_id);

-- Partial index for scheduled entry lookups (duplicate prevention)
CREATE INDEX idx_maintenance_entries_scheduled_lookup
ON maintenance_entries(item_id, maintenance_plan_id, scheduled_date)
WHERE completed_date IS NULL;
```

### Code Generation Workflow
```bash
# Source: Taskfile.yml
# After creating/updating schema files:

# 1. Generate ent code
task db:generate

# 2. Verify compilation (will fail if schema errors exist)
cd backend && go build ./...

# 3. Create migration files manually (ent doesn't auto-generate in this project)
# Use timestamp format: YYYYMMDDHHmmss
touch backend/internal/data/migrations/sqlite3/20260201000000_maintenance_plans.sql
touch backend/internal/data/migrations/postgres/20260201000000_maintenance_plans.sql

# 4. Test with SQLite
task go:run

# 5. Test with PostgreSQL
task go:run:postgresql
```

## State of the Art

| Old Approach | Current Approach | When Changed | Impact |
|--------------|------------------|--------------|--------|
| Ent Atlas auto-migrations | Manual Goose migrations | Project inception | More control, dual-database support |
| Application-level cascade delete | Database-level entsql.Annotation | Ent v0.10+ (2022) | Better performance, referential integrity |
| edge.To() only | edge.To() + edge.From() with Field() | Ent v0.8+ (2021) | Direct FK access without relationship loading |
| Version-less migrations | sql/versioned-migration feature | Ent v0.11+ (2023) | Better migration tracking (though unused here) |

**Deprecated/outdated:**
- **Ent Atlas auto-migrations**: This project uses Goose instead for better control and dual-database support
- **edge.Field without explicit type**: Modern ent requires `field.UUID("item_id", uuid.UUID{})` with explicit type parameter

## Open Questions

Things that couldn't be fully resolved:

1. **Migration timestamp coordination**
   - What we know: Format is YYYYMMDDHHmmss, both databases need same timestamp
   - What's unclear: Process for multi-developer coordination on same phase
   - Recommendation: Use single timestamp for this phase (20260201000000), document in planning docs

2. **Ent versioned-migration feature usage**
   - What we know: generate.go includes `--feature sql/versioned-migration` flag
   - What's unclear: Whether this produces migration files or just enables schema versioning
   - Recommendation: Ignore this feature, continue with manual Goose migrations as established pattern

3. **Index naming conventions**
   - What we know: Existing indexes use pattern `idx_<table>_<column>` and `<table>_<relationship>_<column>`
   - What's unclear: Composite index naming when multiple columns involved
   - Recommendation: Use `idx_maintenance_entries_scheduled_lookup` for clarity

## Sources

### Primary (HIGH confidence)
- [Ent ORM Edges Documentation](https://entgo.io/docs/schema-edges/) - Edge patterns, To/From builders, Unique/Required modifiers
- [Ent ORM Schema Annotations](https://entgo.io/docs/schema-annotations/) - entsql.Annotation for cascade delete
- [Ent Fields Documentation](https://ent.dev/docs/ent-schema/fields) - UUID field patterns
- backend/internal/data/ent/schema/*.go - Existing schema patterns in codebase
- docs/plans/2026-01-30-maintenance-plans-design.md - Authoritative design specification
- Taskfile.yml - Code generation and testing workflow

### Secondary (MEDIUM confidence)
- [PostgreSQL Foreign Key Indexing Best Practices](https://www.percona.com/blog/should-i-create-an-index-on-foreign-keys-in-postgresql/) - Index necessity
- [Foreign Key Indexing and Performance in PostgreSQL](https://www.geeksforgeeks.org/postgresql/foreign-key-indexing-and-performance-in-postgresql/) - Performance impact
- [Goose: A Database Migration Tool for Go](https://leapcell.io/blog/goose-a-database-migration-tool-for-go) - Migration best practices
- [Database Migrations in Go: A Beginner's Guide to Goose and PostgreSQL](https://hemanth101.medium.com/database-migrations-in-go-a-beginners-guide-to-goose-and-postgresql-0663de57aa7d) - Goose patterns
- [Goose Migration Best Practices](https://dzone.com/articles/goose-as-crucial-tool-for-your-service) - Never modify existing migrations

### Tertiary (LOW confidence)
- WebSearch results on ORM pitfalls - General patterns, not ent-specific
- WebSearch results on cascade delete - Cross-ORM concepts

## Metadata

**Confidence breakdown:**
- Standard stack: HIGH - All libraries verified in existing codebase (go.mod, imports)
- Architecture: HIGH - Patterns verified in existing schema files and official docs
- Pitfalls: MEDIUM - Combination of official docs and inferred from design requirements
- Migrations: HIGH - Format verified from existing migration files

**Research date:** 2026-02-01
**Valid until:** 2026-03-01 (30 days - Ent and Goose are stable, infrequent breaking changes)
