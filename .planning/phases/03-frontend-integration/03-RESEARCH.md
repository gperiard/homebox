# Phase 3: Frontend Integration - Research

**Researched:** 2026-02-01
**Domain:** Vue 3 / Nuxt 3 frontend with shadcn-vue components and TanStack Table
**Confidence:** HIGH

## Summary

Phase 3 requires building a Vue 3 UI for maintenance plans on the item page using established codebase patterns. The application uses Nuxt 3 (SPA mode) with shadcn-vue component library, @tanstack/vue-table for data tables, @vuepic/vue-datepicker for date inputs, and unplugin-icons for MDI icons. The existing maintenance entry display uses card-based layouts with BaseCard components, while the user context specifies converting to a table format.

The codebase follows Vue 3 Composition API with `<script setup>`, auto-imported composables, dialog-provider pattern for modals, and WebSocket-based cache invalidation via the EventBus pattern. All API types are generated from backend Swagger specs, ensuring type safety.

**Primary recommendation:** Build plan management UI using existing codebase patterns: BaseCard with collapsable prop for plan list section, TanStack Table columns definition for maintenance entries table, dialog-provider pattern for create/edit modal with interval presets, and onServerEvent composable for WebSocket cache invalidation.

## Standard Stack

The established libraries/tools for this domain:

### Core
| Library | Version | Purpose | Why Standard |
|---------|---------|---------|--------------|
| Nuxt | 4.2.2 | Full-stack framework | Codebase standard, SPA mode with file-based routing |
| Vue | 3.5.20 | Reactive UI framework | Latest stable, Composition API with `<script setup>` |
| shadcn-vue | 2.2.0 | UI component library | Project standard for Card, Button, Dialog, Badge, etc. |
| @tanstack/vue-table | 8.21.3 | Headless table library | Used for item tables, provides sorting/filtering/pagination |
| @vuepic/vue-datepicker | 11.0.3 | Date picker component | Existing maintenance forms use this |
| unplugin-icons | 22.5.0 | Icon system | Auto-imports MDI icons as Vue components |

### Supporting
| Library | Version | Purpose | When to Use |
|---------|---------|---------|-------------|
| Pinia | 3.0.4 | State management | Not needed for this phase - local component state sufficient |
| @vueuse/core | 13.9.0 | Vue utilities | useThrottleFn used in WebSocket, useConfirm for dialogs |
| reka-ui | 2.8.0 | Headless UI primitives | Underlying library for shadcn-vue components |
| Tailwind CSS | 3.4.19 | Utility-first CSS | Styling standard across the application |

### Alternatives Considered
| Instead of | Could Use | Tradeoff |
|------------|-----------|----------|
| BaseCard | shadcn-vue Collapsible | BaseCard is established pattern with collapsable prop - use existing |
| Dialog provider | Direct Dialog component | Provider pattern is codebase standard for type-safe modal management |
| @vuepic/vue-datepicker | shadcn-vue DatePicker | Existing forms use @vuepic - maintain consistency |

**Installation:**
All dependencies already installed. Generated types updated via `task typescript-types` after API changes.

## Architecture Patterns

### Recommended Project Structure
```
frontend/
├── pages/item/[id]/
│   └── index/
│       └── maintenance.vue         # Existing - add plan UI here
├── components/
│   ├── Maintenance/
│   │   ├── ListView.vue            # Existing - convert to table
│   │   ├── EditModal.vue           # Existing - keep for entries
│   │   ├── PlanCard.vue            # NEW - individual plan card
│   │   ├── PlanEditModal.vue       # NEW - create/edit plan modal
│   │   └── TableColumns.ts         # NEW - TanStack Table column defs
│   └── Base/
│       └── Card.vue                # Existing - use for plan section
└── composables/
    └── use-server-events.ts        # Existing - add item.mutation listener
```

### Pattern 1: Nested Route Page Structure
**What:** Nuxt file-based routing with nested pages under item detail
**When to use:** Item maintenance page is already at `/pages/item/[id]/index/maintenance.vue`
**Example:**
```typescript
// pages/item/[id]/index/maintenance.vue
const props = defineProps<{
  item: ItemOut;  // Passed from parent layout
}>();
```
**Context:** The item detail page (`/pages/item/[id]/index.vue`) uses `<NuxtPage :item="item">` to pass props to nested routes. Maintenance page receives item data without additional API calls.

### Pattern 2: Dialog Provider Pattern
**What:** Centralized, type-safe modal management with DialogID enum
**When to use:** Any modal/dialog in the application
**Example:**
```typescript
// Source: /workspaces/homebox/frontend/components/ui/dialog-provider/utils.ts
import { useDialog } from "@/components/ui/dialog-provider";
import { DialogID } from "~/components/ui/dialog-provider/utils";

// 1. Add to DialogID enum
export enum DialogID {
  EditMaintenancePlan = "edit-maintenance-plan",
}

// 2. Define params/result types
export type DialogParamsMap = {
  [DialogID.EditMaintenancePlan]:
    | { type: "create"; itemId: string }
    | { type: "update"; plan: MaintenancePlan };
};

export type DialogResultMap = {
  [DialogID.EditMaintenancePlan]?: boolean;
};

// 3. Use in component
const { openDialog } = useDialog();

openDialog(DialogID.EditMaintenancePlan, {
  params: { type: "create", itemId: props.item.id },
  onClose: result => {
    if (result) {
      refreshList();
    }
  },
});
```

### Pattern 3: TanStack Table Column Definitions
**What:** Functional column definitions with i18n and custom cell rendering
**When to use:** Converting card-based lists to table format
**Example:**
```typescript
// Source: /workspaces/homebox/frontend/components/Item/View/table/columns.ts
import type { ColumnDef } from "@tanstack/vue-table";
import { h } from "vue";
import Button from "~/components/ui/button/Button.vue";
import DateTime from "~/components/global/DateTime.vue";

export function makeMaintenanceColumns({
  t,
  onEdit,
  onComplete,
}: {
  t: (key: string) => string;
  onEdit: (entry: MaintenanceEntry) => void;
  onComplete: (entry: MaintenanceEntry) => void;
}): ColumnDef<MaintenanceEntry>[] {
  return [
    {
      id: "date",
      accessorKey: "scheduledDate",
      header: () => t("maintenance.date"),
      cell: ({ row }) =>
        h(DateTime, {
          date: row.getValue("scheduledDate") as Date,
          datetimeType: "date"
        }),
    },
    {
      id: "name",
      accessorKey: "name",
      cell: ({ row }) => h("span", { class: "font-medium" }, row.getValue("name")),
    },
    {
      id: "actions",
      cell: ({ row }) =>
        h(Button, {
          size: "sm",
          onClick: () => onEdit(row.original)
        }, "Edit"),
    },
  ];
}
```

### Pattern 4: WebSocket Cache Invalidation
**What:** Real-time UI updates via EventBus WebSocket connection
**When to use:** Refresh data when mutations occur on other devices/tabs
**Example:**
```typescript
// Source: /workspaces/homebox/frontend/composables/use-server-events.ts
import { onServerEvent, ServerEvent } from "~/composables/use-server-events";

// In component setup
const { refresh: refreshPlans } = useAsyncData(
  () => `item-${itemId}-plans`,
  async () => {
    const { data } = await api.items.plans.getAll(itemId);
    return data;
  }
);

onServerEvent(ServerEvent.ItemMutation, () => {
  console.debug("Item mutation event - refreshing plans");
  refreshPlans();
});
```
**Context:** Backend publishes `EventItemMutation` for plan changes (decision from Phase 02-01). WebSocket throttles events to 1000ms to prevent spam.

### Pattern 5: BaseCard Collapsable Sections
**What:** Reusable card component with built-in collapse functionality
**When to use:** Grouping related content with optional show/hide
**Example:**
```vue
<!-- Source: /workspaces/homebox/frontend/pages/item/[id]/index.vue -->
<BaseCard collapsable>
  <template #title> Maintenance Plans </template>
  <template #title-actions>
    <Button @click="openCreatePlanDialog">
      <MdiPlus /> Create Plan
    </Button>
  </template>
  <!-- Card content -->
</BaseCard>
```

### Pattern 6: Interval Preset Selection UI
**What:** Common intervals as clickable buttons + advanced custom input
**When to use:** User-friendly scheduling without manual day calculations
**Example:**
```vue
<template>
  <div class="space-y-4">
    <!-- Preset buttons -->
    <div class="grid grid-cols-3 gap-2">
      <Button
        v-for="preset in intervalPresets"
        :key="preset.label"
        variant="outline"
        :class="{ 'border-primary': selectedPreset === preset.days }"
        @click="selectPreset(preset.days)"
      >
        {{ preset.label }}
      </Button>
    </div>

    <!-- Advanced custom input -->
    <Collapsible v-model:open="showAdvanced">
      <CollapsibleTrigger>
        <Button variant="ghost">Advanced</Button>
      </CollapsibleTrigger>
      <CollapsibleContent>
        <FormTextField
          v-model="customDays"
          type="number"
          label="Custom interval (days)"
        />
      </CollapsibleContent>
    </Collapsible>
  </div>
</template>

<script setup lang="ts">
const intervalPresets = [
  { label: "Weekly", days: 7 },
  { label: "Monthly", days: 30 },
  { label: "Quarterly", days: 90 },
  { label: "Every 30 days", days: 30 },
  { label: "Every 90 days", days: 90 },
  { label: "Every 6 months", days: 182 },
  { label: "Yearly", days: 365 },
];
</script>
```
**Context:** User decision requires interval presets prominently displayed with collapsible advanced section for custom day input.

### Anti-Patterns to Avoid
- **Don't create new API composables** - API client is auto-generated from Swagger, use `useUserApi()`
- **Don't use SSR data fetching** - App is SPA mode, use `useAsyncData` client-side only
- **Don't bypass dialog provider** - Always use DialogID enum for type-safe modal management
- **Don't manually refresh on events** - Use `onServerEvent` composable for WebSocket updates

## Don't Hand-Roll

Problems that look simple but have existing solutions:

| Problem | Don't Build | Use Instead | Why |
|---------|-------------|-------------|-----|
| Date picker UI | Custom date input | @vuepic/vue-datepicker | Already integrated, handles formatting, dark mode, accessibility |
| Table sorting/filtering | Manual sort logic | @tanstack/vue-table | Headless library handles state, multi-column sort, pagination |
| Modal state management | Boolean flags + v-if | Dialog provider pattern | Type-safe params, prevents multiple modals, manages focus |
| Icon components | SVG imports | unplugin-icons | Auto-imports as components, tree-shakeable, consistent sizing |
| WebSocket connection | Native WebSocket API | onServerEvent composable | Handles reconnection, throttling, tenant switching, cleanup |
| Date calculations | Custom date math | date-fns library | Already in package.json (4.1.0), handles edge cases, time zones |
| API calls | fetch/axios | useUserApi composable | Auto-generated from Swagger, type-safe, handles auth tokens |

**Key insight:** The codebase has mature patterns for all common UI needs. Building custom solutions creates maintenance burden and inconsistency. Always check existing components and composables first.

## Common Pitfalls

### Pitfall 1: Missing Dialog Registration Callback
**What goes wrong:** Dialog opens but params are undefined, modal shows stale data
**Why it happens:** Dialog provider requires `registerOpenDialogCallback` in `onMounted` to receive params
**How to avoid:**
```typescript
// Correct pattern
onMounted(() => {
  const cleanup = registerOpenDialogCallback(DialogID.EditMaintenancePlan, params => {
    if (params.type === "create") {
      planForm.value = getDefaultPlan(params.itemId);
    } else {
      planForm.value = { ...params.plan };
    }
  });

  onUnmounted(cleanup);
});
```
**Warning signs:** Dialog opens but form is empty, or shows data from previous open

### Pitfall 2: WebSocket Event Listener Memory Leaks
**What goes wrong:** Event listeners accumulate on component remount, causing duplicate refreshes
**Why it happens:** `onServerEvent` adds listeners in `onMounted`, but Vue component lifecycle may remount
**How to avoid:** The composable handles cleanup automatically via `onUnmounted` - trust the pattern
```typescript
// Correct - cleanup is automatic
onServerEvent(ServerEvent.ItemMutation, () => {
  refreshPlans();
});

// Don't manually manage WebSocket connection
// The composable handles reconnection, throttling, and cleanup
```
**Warning signs:** Network tab shows multiple WebSocket connections, refresh happens multiple times per event

### Pitfall 3: TanStack Table Column Type Mismatches
**What goes wrong:** TypeScript errors, table doesn't render, or row data is undefined
**Why it happens:** Generic type `TData` must match actual data array type, accessor keys must exist on type
**How to avoid:**
```typescript
// Correct - typed to actual data structure
export function makeColumns(): ColumnDef<MaintenanceEntry>[] {
  return [
    {
      id: "name",
      accessorKey: "name",  // "name" exists on MaintenanceEntry
      cell: ({ row }) => row.getValue("name")  // Type-safe
    }
  ];
}

// Use with table
const table = useVueTable<MaintenanceEntry>({
  data: maintenanceData.value,
  columns: makeColumns(),
});
```
**Warning signs:** TypeScript errors about accessorKey, cell rendering fails, row.original is wrong type

### Pitfall 4: Reactive Date Picker Values
**What goes wrong:** Date picker doesn't update when parent data changes, or emits old values
**Why it happens:** @vuepic/vue-datepicker requires `v-model` binding to computed with getter/setter
**How to avoid:**
```typescript
// Correct pattern from DatePicker.vue
const selected = computed<Date | null>({
  get() {
    if (typeof props.modelValue === "string") {
      return props.modelValue ? datelib.parse(props.modelValue) : null;
    }
    return props.modelValue;
  },
  set(value: Date | null) {
    const zeroed = value ? datelib.zeroTime(value) : null;
    emit("update:modelValue", zeroed);
  },
});
```
**Warning signs:** Date picker shows wrong date, selecting date doesn't emit update, date has time component

### Pitfall 5: Missing Type Regeneration After API Changes
**What goes wrong:** TypeScript types don't match backend API, new fields are undefined
**Why it happens:** Types are generated from Swagger spec, not auto-synced
**How to avoid:** Always run `task generate` or `task typescript-types` after backend changes
**Warning signs:** TypeScript errors on new fields, undefined runtime values, old field names persist

### Pitfall 6: Badge/Icon Positioning in Table Cells
**What goes wrong:** Icons overflow cell, badges misaligned, clickable area unclear
**Why it happens:** Table cells have default padding/alignment, need explicit flex layout
**How to avoid:**
```typescript
// Correct cell rendering with badge
cell: ({ row }) => {
  const hasPlan = row.original.maintenancePlanId;
  return h(
    "div",
    { class: "flex items-center gap-2" },
    [
      h("span", row.getValue("name")),
      hasPlan && h(Badge, { variant: "outline" }, "📋")
    ]
  );
}
```
**Warning signs:** Icons vertically misaligned, badges wrap to new line, touch targets overlap

## Code Examples

Verified patterns from official sources:

### Maintenance Table with Plan Indicators
```typescript
// Source: Existing codebase patterns + TanStack Table docs
// https://tanstack.com/table/v8/docs/framework/vue/vue-table
import type { ColumnDef } from "@tanstack/vue-table";
import { h } from "vue";
import DateTime from "~/components/global/DateTime.vue";
import Currency from "~/components/global/Currency.vue";
import { Badge } from "@/components/ui/badge";
import MdiCalendarRepeat from "~icons/mdi/calendar-repeat";
import Button from "~/components/ui/button/Button.vue";

export function makeMaintenanceColumns({
  t,
  onEdit,
  onComplete,
  onDelete,
  onDuplicate,
  onPlanClick,
}: {
  t: (key: string) => string;
  onEdit: (entry: MaintenanceEntry) => void;
  onComplete: (entry: MaintenanceEntry) => void;
  onDelete: (entry: MaintenanceEntry) => void;
  onDuplicate: (entry: MaintenanceEntry) => void;
  onPlanClick: (planId: string) => void;
}): ColumnDef<MaintenanceEntry>[] {
  return [
    {
      id: "date",
      accessorKey: "scheduledDate",
      header: () => t("maintenance.date"),
      cell: ({ row }) => {
        const completed = row.original.completedDate;
        const scheduled = row.original.scheduledDate;
        const date = completed || scheduled;

        return h(
          "div",
          { class: completed ? "opacity-50" : "" },
          h(DateTime, { date, datetimeType: "date", format: "human" })
        );
      },
    },
    {
      id: "name",
      accessorKey: "name",
      header: () => t("maintenance.name"),
      cell: ({ row }) => {
        const planId = row.original.maintenancePlanId;
        const completed = row.original.completedDate;

        return h(
          "div",
          { class: ["flex items-center gap-2", completed && "opacity-50"] },
          [
            h("span", { class: "font-medium" }, row.getValue("name")),
            planId && h(
              "button",
              {
                onClick: () => onPlanClick(planId),
                class: "hover:opacity-70 transition-opacity",
                title: "View plan"
              },
              h(Badge, { variant: "outline", class: "gap-1" }, [
                h(MdiCalendarRepeat, { class: "h-3 w-3" }),
                "Plan"
              ])
            ),
          ]
        );
      },
    },
    {
      id: "status",
      accessorKey: "completedDate",
      header: () => t("maintenance.status"),
      cell: ({ row }) => {
        const completed = row.original.completedDate;
        return h(
          Badge,
          { variant: completed ? "default" : "outline" },
          completed ? "Completed" : "Scheduled"
        );
      },
    },
    {
      id: "cost",
      accessorKey: "cost",
      header: () => t("maintenance.cost"),
      cell: ({ row }) => {
        const completed = row.original.completedDate;
        return h(
          "div",
          { class: completed ? "opacity-50" : "" },
          h(Currency, { amount: Number(row.getValue("cost")) })
        );
      },
    },
    {
      id: "actions",
      cell: ({ row }) => {
        const completed = row.original.completedDate;
        return h(
          "div",
          { class: "flex gap-1" },
          [
            !completed && h(
              Button,
              { size: "sm", variant: "outline", onClick: () => onComplete(row.original) },
              "Complete"
            ),
            h(
              Button,
              { size: "sm", variant: "outline", onClick: () => onEdit(row.original) },
              "Edit"
            ),
            h(
              Button,
              { size: "sm", variant: "outline", onClick: () => onDuplicate(row.original) },
              "Duplicate"
            ),
            h(
              Button,
              { size: "sm", variant: "destructive", onClick: () => onDelete(row.original) },
              "Delete"
            ),
          ]
        );
      },
    },
  ];
}
```

### Plan Card Component
```vue
<!-- components/Maintenance/PlanCard.vue -->
<template>
  <div
    class="flex flex-col gap-2 rounded-lg border p-4"
    :class="{ 'opacity-50 grayscale': !plan.active }"
  >
    <div class="flex items-start justify-between">
      <div class="flex-1">
        <h4 class="font-medium">{{ plan.name }}</h4>
        <p v-if="plan.description" class="mt-1 text-sm text-muted-foreground">
          {{ plan.description }}
        </p>
      </div>
      <Badge :variant="plan.active ? 'default' : 'outline'">
        {{ plan.active ? 'Active' : 'Inactive' }}
      </Badge>
    </div>

    <div class="flex flex-wrap gap-4 text-sm">
      <div class="flex items-center gap-1">
        <MdiCalendarRepeat class="h-4 w-4" />
        <span>Every {{ plan.intervalDays }} days</span>
      </div>
      <div v-if="nextScheduledDate" class="flex items-center gap-1">
        <MdiCalendarClock class="h-4 w-4" />
        <span>Next: <DateTime :date="nextScheduledDate" format="human" datetime-type="date" /></span>
      </div>
      <div v-if="plan.cost" class="flex items-center gap-1">
        <MdiCurrencyUsd class="h-4 w-4" />
        <Currency :amount="Number(plan.cost)" />
      </div>
    </div>

    <div class="flex gap-2">
      <Button size="sm" variant="outline" @click="$emit('edit')">
        <MdiEdit class="mr-1 h-4 w-4" />
        Edit
      </Button>
      <Button size="sm" variant="destructive" @click="$emit('delete')">
        <MdiDelete class="mr-1 h-4 w-4" />
        Delete
      </Button>
    </div>
  </div>
</template>

<script setup lang="ts">
import type { MaintenancePlan } from "~/lib/api/types/data-contracts";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import DateTime from "~/components/global/DateTime.vue";
import Currency from "~/components/global/Currency.vue";
import MdiCalendarRepeat from "~icons/mdi/calendar-repeat";
import MdiCalendarClock from "~icons/mdi/calendar-clock";
import MdiCurrencyUsd from "~icons/mdi/currency-usd";
import MdiEdit from "~icons/mdi/edit";
import MdiDelete from "~icons/mdi/delete";

const props = defineProps<{
  plan: MaintenancePlan;
  nextScheduledDate?: Date | string;
}>();

defineEmits<{
  (e: "edit"): void;
  (e: "delete"): void;
}>();
</script>
```

### Plan Edit Modal with Interval Presets
```vue
<!-- components/Maintenance/PlanEditModal.vue -->
<template>
  <Dialog :dialog-id="DialogID.EditMaintenancePlan">
    <DialogContent class="max-w-2xl">
      <DialogHeader>
        <DialogTitle>
          {{ planForm.id ? $t("maintenance.plan.edit_title") : $t("maintenance.plan.new_title") }}
        </DialogTitle>
      </DialogHeader>

      <form class="space-y-4" @submit.prevent="handleSubmit">
        <FormTextField v-model="planForm.name" :label="$t('maintenance.plan.name')" required />
        <FormTextArea v-model="planForm.description" :label="$t('maintenance.plan.description')" />

        <!-- Interval Presets -->
        <div class="space-y-2">
          <Label>{{ $t("maintenance.plan.interval") }}</Label>
          <div class="grid grid-cols-3 gap-2">
            <Button
              v-for="preset in intervalPresets"
              :key="preset.days"
              type="button"
              variant="outline"
              :class="{ 'border-primary bg-primary/10': planForm.intervalDays === preset.days }"
              @click="selectPreset(preset.days)"
            >
              {{ preset.label }}
            </Button>
          </div>

          <!-- Advanced custom interval -->
          <Collapsible v-model:open="showAdvanced">
            <CollapsibleTrigger as-child>
              <Button type="button" variant="ghost" class="w-full justify-start">
                <MdiChevronRight class="mr-2 transition-transform" :class="{ 'rotate-90': showAdvanced }" />
                {{ $t("maintenance.plan.advanced") }}
              </Button>
            </CollapsibleTrigger>
            <CollapsibleContent class="pt-2">
              <FormTextField
                v-model="customDays"
                type="number"
                min="1"
                :label="$t('maintenance.plan.custom_days')"
                @update:model-value="handleCustomDays"
              />
            </CollapsibleContent>
          </Collapsible>
        </div>

        <!-- First scheduled date -->
        <div class="space-y-2">
          <Label>{{ $t("maintenance.plan.first_date") }}</Label>
          <p class="text-sm text-muted-foreground">
            {{ $t("maintenance.plan.first_date_help") }}
          </p>
          <DatePicker
            v-model="planForm.firstScheduledDate"
            :label="$t('maintenance.plan.override_date')"
          />
        </div>

        <FormTextField
          v-model="planForm.cost"
          type="number"
          step="0.01"
          min="0"
          :label="$t('maintenance.plan.cost')"
        />

        <div class="flex items-center gap-2">
          <Switch v-model="planForm.active" />
          <Label>{{ $t("maintenance.plan.active") }}</Label>
        </div>

        <DialogFooter>
          <Button type="submit">
            {{ planForm.id ? $t("maintenance.plan.update") : $t("maintenance.plan.create") }}
          </Button>
        </DialogFooter>
      </form>
    </DialogContent>
  </Dialog>
</template>

<script setup lang="ts">
import { useI18n } from "vue-i18n";
import { DialogID } from "@/components/ui/dialog-provider/utils";
import { toast } from "@/components/ui/sonner";
import { Dialog, DialogContent, DialogFooter, DialogHeader, DialogTitle } from "@/components/ui/dialog";
import { useDialog } from "@/components/ui/dialog-provider";
import { Collapsible, CollapsibleContent, CollapsibleTrigger } from "@/components/ui/collapsible";
import { Label } from "@/components/ui/label";
import { Switch } from "@/components/ui/switch";
import { Button } from "@/components/ui/button";
import FormTextField from "~/components/Form/TextField.vue";
import FormTextArea from "~/components/Form/TextArea.vue";
import DatePicker from "~/components/Form/DatePicker.vue";
import MdiChevronRight from "~icons/mdi/chevron-right";

const { t } = useI18n();
const api = useUserApi();
const { closeDialog, registerOpenDialogCallback } = useDialog();

const intervalPresets = [
  { label: t("maintenance.plan.weekly"), days: 7 },
  { label: t("maintenance.plan.monthly"), days: 30 },
  { label: t("maintenance.plan.quarterly"), days: 90 },
  { label: t("maintenance.plan.every_30"), days: 30 },
  { label: t("maintenance.plan.every_90"), days: 90 },
  { label: t("maintenance.plan.every_6mo"), days: 182 },
  { label: t("maintenance.plan.yearly"), days: 365 },
];

const planForm = reactive({
  id: null as string | null,
  name: "",
  description: "",
  intervalDays: 30,
  firstScheduledDate: null as Date | null,
  cost: "",
  active: true,
  itemId: null as string | null,
});

const showAdvanced = ref(false);
const customDays = ref("");

function selectPreset(days: number) {
  planForm.intervalDays = days;
  customDays.value = "";
}

function handleCustomDays(value: string) {
  const days = parseInt(value, 10);
  if (!isNaN(days) && days > 0) {
    planForm.intervalDays = days;
  }
}

async function handleSubmit() {
  if (!planForm.itemId) return;

  const payload = {
    name: planForm.name,
    description: planForm.description,
    intervalDays: planForm.intervalDays,
    firstScheduledDate: planForm.firstScheduledDate ||
      new Date(Date.now() + planForm.intervalDays * 86400000).toISOString(),
    cost: planForm.cost || "0",
    active: planForm.active,
  };

  if (planForm.id) {
    const { error } = await api.items.plans.update(planForm.itemId, planForm.id, payload);
    if (error) {
      toast.error(t("maintenance.plan.toast.failed_update"));
      return;
    }
    toast.success(t("maintenance.plan.toast.updated"));
  } else {
    const { error } = await api.items.plans.create(planForm.itemId, payload);
    if (error) {
      toast.error(t("maintenance.plan.toast.failed_create"));
      return;
    }
    toast.success(t("maintenance.plan.toast.created"));
  }

  closeDialog(DialogID.EditMaintenancePlan, true);
}

onMounted(() => {
  const cleanup = registerOpenDialogCallback(DialogID.EditMaintenancePlan, params => {
    if (params.type === "create") {
      planForm.id = null;
      planForm.name = "";
      planForm.description = "";
      planForm.intervalDays = 30;
      planForm.firstScheduledDate = null;
      planForm.cost = "";
      planForm.active = true;
      planForm.itemId = params.itemId;
      customDays.value = "";
      showAdvanced.value = false;
    } else {
      planForm.id = params.plan.id;
      planForm.name = params.plan.name;
      planForm.description = params.plan.description;
      planForm.intervalDays = params.plan.intervalDays;
      planForm.firstScheduledDate = null; // Only show override option
      planForm.cost = params.plan.cost;
      planForm.active = params.plan.active;
      planForm.itemId = params.plan.itemId;

      // Check if custom interval (not a preset)
      const isPreset = intervalPresets.some(p => p.days === params.plan.intervalDays);
      if (!isPreset) {
        customDays.value = String(params.plan.intervalDays);
        showAdvanced.value = true;
      }
    }
  });

  onUnmounted(cleanup);
});
</script>
```

## State of the Art

| Old Approach | Current Approach | When Changed | Impact |
|--------------|------------------|--------------|--------|
| Options API | Composition API with `<script setup>` | Vue 3 stable (2021) | More concise, better TypeScript, tree-shakeable |
| Manual icon imports | unplugin-icons auto-import | Project setup | Icons imported as components, no manual registration |
| Component prop drilling | Composables + provide/inject | Vue 3 ecosystem | Dialog provider pattern eliminates prop chains |
| Manual WebSocket management | onServerEvent composable | Codebase pattern | Auto-reconnect, throttling, cleanup handled |
| Custom table components | @tanstack/vue-table | TanStack Table v8 | Headless approach, flexible, well-maintained |
| Date parsing libraries | date-fns v4 | date-fns 4.1.0 in package.json | Modern API, better tree-shaking, ESM support |

**Deprecated/outdated:**
- **Options API**: Use Composition API with `<script setup>` for all new components
- **Manual type generation**: Types auto-generated from Swagger, don't write API types by hand
- **Class-based components**: Not used in Vue 3, stick to functional components
- **Vuex**: Replaced by Pinia for state management (though not needed for this phase)

## Open Questions

Things that couldn't be fully resolved:

1. **API Client Structure for Maintenance Plans**
   - What we know: Items API has nested `maintenance` property for entries, pattern is `api.items.maintenance.create()`
   - What's unclear: Are plan endpoints at `api.items.plans.*` or nested differently? Backend Phase 2 added endpoints but TypeScript types need verification
   - Recommendation: Check generated API client after `task typescript-types`, likely `ItemsApi` class will have `plans` property added

2. **Next Scheduled Date Calculation**
   - What we know: Backend auto-generates entries, stores next scheduled date in plan or entry
   - What's unclear: Does `MaintenancePlan` type include `nextScheduledDate` field or must frontend calculate from last entry?
   - Recommendation: Check Phase 2 backend implementation and generated types - if field exists, use it; otherwise calculate client-side from plan interval + latest entry date

3. **Plan Link Behavior from Entry Badge**
   - What we know: User context marked as "Claude's discretion"
   - What's unclear: Should clicking plan badge open edit modal or scroll to plan card in list?
   - Recommendation: Scroll to plan card (better UX for viewing context), use `scrollIntoView({ behavior: 'smooth' })` with card ref

4. **Empty State for Plans Section**
   - What we know: User context marked as "Claude's discretion"
   - What's unclear: Show empty state message or hide section entirely when no plans?
   - Recommendation: Show empty state with "Create your first plan" message (consistent with maintenance entries pattern at line 259-277 of ListView.vue)

## Sources

### Primary (HIGH confidence)
- Codebase analysis: `/workspaces/homebox/frontend/` - Component patterns, API client structure, dialog provider
- [shadcn-vue Table Documentation](https://www.shadcn-vue.com/docs/components/table) - Table component API
- [shadcn-vue Data Table Guide](https://www.shadcn-vue.com/docs/components/data-table) - TanStack integration
- [TanStack Vue Table Docs](https://tanstack.com/table/v8/docs/framework/vue/vue-table) - Official Vue adapter documentation
- [Vue 3 Official Composables Guide](https://vuejs.org/guide/reusability/composables.html) - Best practices

### Secondary (MEDIUM confidence)
- [Vue School: Build a Vue.js Data Table with Shadcn and TanStack](https://vueschool.io/lessons/build-a-vue-js-data-table-component-with-shadcn-and-tanstack) - Practical tutorial
- [shadcn-vue Collapsible](https://www.shadcn-vue.com/docs/components/collapsible) - Component usage
- [Real-Time with Nuxt 3: WebSocket Integration](https://krutiepatel.com/blog/30-real-time-with-nuxt-3-a-guide-to-websocket-integration) - WebSocket patterns
- [Promise handling for complex modals in Vue 3](https://blog.logrocket.com/promise-handling-complex-modals-vue-3/) - Modal patterns

### Tertiary (LOW confidence)
- [Good practices for Vue Composables](https://dev.to/jacobandrewsky/good-practices-and-design-patterns-for-vue-composables-24lk) - General patterns, not codebase-specific
- [Vue 3 Modal Best Practices](https://dev.to/garmideroman/the-simplest-way-to-deal-with-modal-dialogs-in-vue-3-59hl) - Generic modal advice
- [Vue Badge Components](https://www.shadcn-vue.com/docs/components/badge) - Basic badge usage

## Metadata

**Confidence breakdown:**
- Standard stack: HIGH - All libraries verified in package.json and codebase usage
- Architecture: HIGH - Patterns extracted from existing codebase files
- Pitfalls: HIGH - Specific to codebase patterns (dialog provider, WebSocket, TanStack types)
- API structure: MEDIUM - Plan endpoints added in Phase 2 but TypeScript client not yet verified

**Research date:** 2026-02-01
**Valid until:** 30 days (stable stack, well-established patterns)
