<template>
  <div
    class="rounded-lg border p-4 transition-all"
    :class="{
      'opacity-50 grayscale': !plan.active,
    }"
  >
    <!-- Header -->
    <div class="mb-3 flex items-start justify-between gap-4">
      <div class="flex-1">
        <h4 class="font-medium">{{ plan.name }}</h4>
        <p v-if="plan.description" class="text-sm text-muted-foreground">{{ plan.description }}</p>
      </div>
      <Badge :variant="plan.active ? 'default' : 'outline'">
        {{ plan.active ? "Active" : "Inactive" }}
      </Badge>
    </div>

    <!-- Info -->
    <div class="mb-3 flex flex-wrap items-center gap-4 text-sm">
      <!-- Interval -->
      <div class="flex items-center gap-1.5">
        <MdiCalendarRepeat class="h-4 w-4 text-muted-foreground" />
        <span>Every {{ plan.intervalDays }} days</span>
      </div>

      <!-- Next Scheduled Date -->
      <div v-if="nextScheduledDate" class="flex items-center gap-1.5">
        <MdiCalendarClock class="h-4 w-4 text-muted-foreground" />
        <DateTime :date="nextScheduledDate" />
      </div>

      <!-- Cost -->
      <div v-if="plan.cost && parseFloat(plan.cost) > 0" class="flex items-center gap-1.5">
        <MdiCurrencyUsd class="h-4 w-4 text-muted-foreground" />
        <Currency :amount="plan.cost" />
      </div>
    </div>

    <!-- Actions -->
    <div class="flex gap-2">
      <Button size="sm" variant="outline" @click="$emit('edit')">
        <MdiPencil class="mr-1 h-4 w-4" />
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
  import Badge from "@/components/ui/badge/Badge.vue";
  import Button from "@/components/ui/button/Button.vue";
  import DateTime from "~/components/global/DateTime.vue";
  import Currency from "~/components/global/Currency.vue";
  import MdiCalendarRepeat from "~icons/mdi/calendar-repeat";
  import MdiCalendarClock from "~icons/mdi/calendar-clock";
  import MdiCurrencyUsd from "~icons/mdi/currency-usd";
  import MdiPencil from "~icons/mdi/pencil";
  import MdiDelete from "~icons/mdi/delete";

  type Props = {
    plan: MaintenancePlan;
    nextScheduledDate?: Date | string;
  };

  defineProps<Props>();

  defineEmits<{
    edit: [];
    delete: [];
  }>();
</script>
