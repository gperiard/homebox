# Phase 3: Frontend Integration - Context

**Gathered:** 2026-02-01
**Status:** Ready for planning

<domain>
## Phase Boundary

UI for managing maintenance plans on the item page. Users can create/edit plans, view plan list, toggle active status, and see plan-generated entries with visual indicators. WebSocket updates refresh data when changes occur.

</domain>

<decisions>
## Implementation Decisions

### Maintenance table format
- Convert existing maintenance entry list to a compact table format
- Columns: Date, Name/Description, Status, Cost, Plan source (icon if plan-generated)
- Action buttons per row: Complete, Edit, Duplicate, Delete
- Keep existing Scheduled/Completed/Both button pattern for filtering
- Completed entries hidden by default, faded when shown

### Plan card design
- Show interval and next scheduled date as key information
- Inactive plans grayed out visually
- Explicit edit button on card (no click-anywhere-to-edit)
- Delete action separate from edit
- Active/inactive toggle only available through edit modal (simpler card UI)

### Create/edit modal
- Common interval presets prominently displayed: Weekly, Monthly, Quarterly, Every 30 days, Every 90 days, Every 6 months, Yearly
- Collapsible "Advanced" section for custom day interval input
- First scheduled date: Defaults to today + interval, with option to override the first maintenance date
- Cost field is optional

### Entry indicators
- Plan-generated entries show icon/badge that links to the plan
- Manual and plan-generated entries displayed together (no filtering by plan)
- Completed entries hidden by default, faded styling when shown

### List integration
- "Create Plan" button near maintenance table, alongside "Add Maintenance" button
- Unified action area for both manual entries and plans

### Claude's Discretion
- Plans section placement (above or below maintenance table) — determine based on codebase patterns
- What happens when clicking plan link from entry (open modal vs scroll to card)
- Empty state behavior when no plans exist
- Exact icon choice for plan-generated entries

</decisions>

<specifics>
## Specific Ideas

- User wants maintenance entries in a more compact format (table, not cards/list)
- Existing UI has "Scheduled/Completed/Both" buttons — keep this pattern
- Inactive plans should be visually obvious (grayed out)

</specifics>

<deferred>
## Deferred Ideas

None — discussion stayed within phase scope

</deferred>

---

*Phase: 03-frontend-integration*
*Context gathered: 2026-02-01*
