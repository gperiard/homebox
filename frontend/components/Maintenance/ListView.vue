<script setup lang="ts">
  import { useI18n } from "vue-i18n";
  import type { MaintenanceEntry, MaintenancePlan } from "~~/lib/api/types/data-contracts";
  import { MaintenanceFilterStatus } from "~~/lib/api/types/data-contracts";
  import type { StatsFormat } from "~~/components/global/StatCard/types";
  import MdiPlus from "~icons/mdi/plus";
  import MdiCalendarRepeat from "~icons/mdi/calendar-repeat";
  import MaintenanceEditModal from "~~/components/Maintenance/EditModal.vue";
  import PlanCard from "~~/components/Maintenance/PlanCard.vue";
  import PlanEditModal from "~~/components/Maintenance/PlanEditModal.vue";
  import EntryTable from "~~/components/Maintenance/EntryTable.vue";
  import { Button, ButtonGroup } from "@/components/ui/button";
  import StatCard from "~/components/global/StatCard/StatCard.vue";
  import BaseCard from "@/components/Base/Card.vue";
  import { toast } from "@/components/ui/sonner";
  import { useDialog } from "@/components/ui/dialog-provider";
  import { DialogID } from "../ui/dialog-provider/utils";
  import { onServerEvent, ServerEvent } from "~/composables/use-server-events";

  const maintenanceFilterStatus = ref(MaintenanceFilterStatus.MaintenanceFilterStatusScheduled);

  const api = useUserApi();
  const { t } = useI18n();
  const confirm = useConfirm();
  const { openDialog } = useDialog();

  const props = defineProps({
    currentItemId: {
      type: String,
      default: undefined,
    },
  });

  const { data: maintenanceDataList, refresh: refreshList } = useAsyncData(
    async () => {
      const { data } =
        props.currentItemId !== undefined
          ? await api.items.maintenance.getLog(props.currentItemId, { status: maintenanceFilterStatus.value })
          : await api.maintenance.getAll({ status: maintenanceFilterStatus.value });
      console.log(data);
      return data;
    },
    {
      watch: [maintenanceFilterStatus],
    }
  );

  const { data: plansData, refresh: refreshPlans } = useAsyncData(`item-${props.currentItemId}-plans`, async () => {
    if (!props.currentItemId) return [];
    const { data } = await api.items.plans.getAll(props.currentItemId);
    return data ?? [];
  });

  // WebSocket integration
  onServerEvent(ServerEvent.ItemMutation, () => {
    refreshList();
    refreshPlans();
  });

  // Plan card refs for scroll-to functionality
  const planCardRefs = ref<Map<string, HTMLElement>>(new Map());

  function scrollToPlan(planId: string) {
    const el = planCardRefs.value.get(planId);
    if (el) {
      el.scrollIntoView({ behavior: "smooth", block: "center" });
      // Brief highlight effect
      el.classList.add("ring-2", "ring-primary");
      setTimeout(() => el.classList.remove("ring-2", "ring-primary"), 2000);
    }
  }

  // Compute next scheduled date for each plan
  const plansWithNextDate = computed(() => {
    if (!plansData.value || !maintenanceDataList.value) return [];

    return plansData.value.map(plan => {
      // Find the earliest scheduled (not completed) entry for this plan
      const scheduledEntries = maintenanceDataList.value
        ?.filter(e => e.maintenancePlanId === plan.id && !e.completedDate)
        .sort((a, b) => new Date(a.scheduledDate).getTime() - new Date(b.scheduledDate).getTime());

      const nextScheduledDate = scheduledEntries?.[0]?.scheduledDate;
      return { plan, nextScheduledDate };
    });
  });

  const stats = computed(() => {
    console.log(maintenanceDataList);
    if (!maintenanceDataList.value) return [];

    const count = maintenanceDataList.value ? maintenanceDataList.value.length || 0 : 0;
    let total = 0;
    maintenanceDataList.value.forEach(item => {
      total += parseFloat(item.cost);
    });

    const average = count > 0 ? total / count : 0;

    return [
      {
        id: "count",
        title: t("maintenance.total_entries"),
        value: count,
        type: "number" as StatsFormat,
      },
      {
        id: "total",
        title: t("maintenance.total_cost"),
        value: total,
        type: "currency" as StatsFormat,
      },
      {
        id: "average",
        title: t("maintenance.monthly_average"),
        value: average,
        type: "currency" as StatsFormat,
      },
    ];
  });

  async function deleteEntry(id: string) {
    const result = await confirm.open(t("maintenance.modal.delete_confirmation"));
    if (result.isCanceled) {
      return;
    }

    const { error } = await api.maintenance.delete(id);

    if (error) {
      toast.error(t("maintenance.toast.failed_to_delete"));
      return;
    }
    refreshList();
  }

  async function completeEntry(maintenanceEntry: MaintenanceEntry) {
    const { error } = await api.maintenance.update(maintenanceEntry.id, {
      name: maintenanceEntry.name,
      completedDate: new Date(Date.now()),
      scheduledDate: maintenanceEntry.scheduledDate ?? "null",
      description: maintenanceEntry.description,
      cost: maintenanceEntry.cost,
    });
    if (error) {
      toast.error(t("maintenance.toast.failed_to_update"));
    }
    refreshList();
  }

  function openCreateEntry() {
    if (!props.currentItemId) return;
    openDialog(DialogID.EditMaintenance, {
      params: { type: "create", itemId: props.currentItemId },
      onClose: result => {
        if (result) {
          refreshList();
        }
      },
    });
  }

  function openCreatePlan() {
    if (!props.currentItemId) return;
    openDialog(DialogID.EditMaintenancePlan, {
      params: { type: "create", itemId: props.currentItemId },
      onClose: result => {
        if (result) refreshPlans();
      },
    });
  }

  function openEditPlan(plan: MaintenancePlan) {
    openDialog(DialogID.EditMaintenancePlan, {
      params: { type: "update", plan },
      onClose: result => {
        if (result) refreshPlans();
      },
    });
  }

  async function deletePlan(plan: MaintenancePlan) {
    const result = await confirm.open(t("maintenance.plan.delete_confirmation"));
    if (result.isCanceled) return;

    const { error } = await api.items.plans.delete(props.currentItemId!, plan.id);
    if (error) {
      toast.error(t("maintenance.plan.toast.failed_delete"));
      return;
    }
    toast.success(t("maintenance.plan.toast.deleted"));
    refreshPlans();
  }
</script>

<template>
  <section class="space-y-6">
    <!-- Stats Cards -->
    <div class="grid grid-cols-1 gap-6 md:grid-cols-3">
      <StatCard v-for="stat in stats" :key="stat.id" :title="stat.title" :value="stat.value" :type="stat.type" />
    </div>

    <!-- Plans Section -->
    <BaseCard v-if="props.currentItemId" collapsable>
      <template #title>{{ $t("maintenance.plan.title") }}</template>

      <!-- Plan cards grid -->
      <div v-if="plansWithNextDate.length > 0" class="grid gap-4 p-4 md:grid-cols-2">
        <div
          v-for="{ plan, nextScheduledDate } in plansWithNextDate"
          :key="plan.id"
          :ref="
            el => {
              if (el) planCardRefs.set(plan.id, el as HTMLElement);
            }
          "
          class="transition-all duration-300"
        >
          <PlanCard
            :plan="plan"
            :next-scheduled-date="nextScheduledDate"
            @edit="openEditPlan(plan)"
            @delete="deletePlan(plan)"
          />
        </div>
      </div>

      <!-- Empty state -->
      <div v-else class="p-8 text-center text-muted-foreground">
        <MdiCalendarRepeat class="mx-auto mb-2 size-12 opacity-50" />
        <p>{{ $t("maintenance.plan.no_plans") }}</p>
      </div>
    </BaseCard>

    <!-- Unified Action Area -->
    <section class="flex flex-wrap items-center justify-end gap-2">
      <!-- Filter buttons (Scheduled/Completed/Both) -->
      <div class="mr-auto flex gap-2">
        <ButtonGroup>
          <Button
            size="sm"
            :variant="
              maintenanceFilterStatus == MaintenanceFilterStatus.MaintenanceFilterStatusScheduled
                ? 'default'
                : 'outline'
            "
            @click="maintenanceFilterStatus = MaintenanceFilterStatus.MaintenanceFilterStatusScheduled"
          >
            {{ $t("maintenance.filter.scheduled") }}
          </Button>
          <Button
            size="sm"
            :variant="
              maintenanceFilterStatus == MaintenanceFilterStatus.MaintenanceFilterStatusCompleted
                ? 'default'
                : 'outline'
            "
            @click="maintenanceFilterStatus = MaintenanceFilterStatus.MaintenanceFilterStatusCompleted"
          >
            {{ $t("maintenance.filter.completed") }}
          </Button>
          <Button
            size="sm"
            :variant="
              maintenanceFilterStatus == MaintenanceFilterStatus.MaintenanceFilterStatusBoth ? 'default' : 'outline'
            "
            @click="maintenanceFilterStatus = MaintenanceFilterStatus.MaintenanceFilterStatusBoth"
          >
            {{ $t("maintenance.filter.both") }}
          </Button>
        </ButtonGroup>
      </div>

      <!-- Unified action buttons: BOTH Create Plan and Add Maintenance together -->
      <div v-if="props.currentItemId" class="flex gap-2">
        <Button size="sm" variant="outline" @click="openCreatePlan">
          <MdiCalendarRepeat class="mr-1 size-4" />
          {{ $t("maintenance.plan.create") }}
        </Button>
        <Button size="sm" @click="openCreateEntry">
          <MdiPlus class="mr-1 size-4" />
          {{ $t("maintenance.list.new") }}
        </Button>
      </div>
    </section>

    <!-- Entry Table -->
    <section class="mt-4">
      <EntryTable
        :entries="(maintenanceDataList as any) ?? []"
        :item-id="props.currentItemId"
        @edit="
          entry =>
            openDialog(DialogID.EditMaintenance, {
              params: { type: 'update', maintenanceEntry: entry },
              onClose: r => r && refreshList(),
            })
        "
        @complete="completeEntry"
        @duplicate="
          entry =>
            openDialog(DialogID.EditMaintenance, {
              params: { type: 'duplicate', maintenanceEntry: entry, itemId: props.currentItemId! },
              onClose: r => r && refreshList(),
            })
        "
        @delete="entry => deleteEntry(entry.id)"
        @plan-click="scrollToPlan"
      />
    </section>

    <!-- Modals -->
    <MaintenanceEditModal @changed="refreshList" />
    <PlanEditModal />
  </section>
</template>
