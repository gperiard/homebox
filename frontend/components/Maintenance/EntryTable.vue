<script setup lang="ts">
  import { useI18n } from "vue-i18n";
  import { useVueTable, FlexRender, getCoreRowModel } from "@tanstack/vue-table";
  import type { MaintenanceEntry, MaintenanceEntryWithDetails } from "~/lib/api/types/data-contracts";
  import { makeMaintenanceColumns } from "./tableColumns";
  import BaseCard from "@/components/Base/Card.vue";
  import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from "@/components/ui/table";

  const props = defineProps<{
    entries: (MaintenanceEntry | MaintenanceEntryWithDetails)[];
    itemId?: string;
  }>();

  const emit = defineEmits<{
    (e: "edit", entry: MaintenanceEntry | MaintenanceEntryWithDetails): void;
    (e: "complete", entry: MaintenanceEntry | MaintenanceEntryWithDetails): void;
    (e: "duplicate", entry: MaintenanceEntry | MaintenanceEntryWithDetails): void;
    (e: "delete", entry: MaintenanceEntry | MaintenanceEntryWithDetails): void;
    (e: "planClick", planId: string): void;
  }>();

  const { t } = useI18n();

  const columns = makeMaintenanceColumns({
    t,
    onEdit: entry => emit("edit", entry),
    onComplete: entry => emit("complete", entry),
    onDuplicate: entry => emit("duplicate", entry),
    onDelete: entry => emit("delete", entry),
    onPlanClick: planId => emit("planClick", planId),
  });

  const table = useVueTable({
    get data() {
      return props.entries;
    },
    columns,
    getCoreRowModel: getCoreRowModel(),
  });
</script>

<template>
  <BaseCard>
    <Table>
      <TableHeader>
        <TableRow v-for="headerGroup in table.getHeaderGroups()" :key="headerGroup.id">
          <TableHead v-for="header in headerGroup.headers" :key="header.id">
            <FlexRender
              v-if="!header.isPlaceholder"
              :render="header.column.columnDef.header"
              :props="header.getContext()"
            />
          </TableHead>
        </TableRow>
      </TableHeader>
      <TableBody>
        <TableRow v-for="row in table.getRowModel().rows" :key="row.id">
          <TableCell v-for="cell in row.getVisibleCells()" :key="cell.id">
            <FlexRender :render="cell.column.columnDef.cell" :props="cell.getContext()" />
          </TableCell>
        </TableRow>
        <TableRow v-if="table.getRowModel().rows.length === 0">
          <TableCell :colspan="columns.length" class="text-center text-muted-foreground">
            {{ $t("maintenance.table.no_entries") }}
          </TableCell>
        </TableRow>
      </TableBody>
    </Table>
  </BaseCard>
</template>
