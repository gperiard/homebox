import type { ColumnDef } from "@tanstack/vue-table";
import { h } from "vue";
import Badge from "@/components/ui/badge/Badge.vue";
import Button from "~/components/ui/button/Button.vue";
import DateTime from "~/components/global/DateTime.vue";
import Currency from "~/components/global/Currency.vue";
import type { MaintenanceEntry, MaintenanceEntryWithDetails } from "~/lib/api/types/data-contracts";
import MdiCalendarRepeat from "~icons/mdi/calendar-repeat";
import MdiCheck from "~icons/mdi/check";
import MdiPencil from "~icons/mdi/pencil";
import MdiContentDuplicate from "~icons/mdi/content-duplicate";
import MdiDelete from "~icons/mdi/delete";

/**
 * Create maintenance entry columns with i18n support.
 * Pass `t` from useI18n() when creating the columns in your component.
 */
export function makeMaintenanceColumns({
  t,
  onEdit,
  onComplete,
  onDuplicate,
  onDelete,
  onPlanClick,
}: {
  t: (key: string) => string;
  onEdit: (entry: MaintenanceEntry | MaintenanceEntryWithDetails) => void;
  onComplete: (entry: MaintenanceEntry | MaintenanceEntryWithDetails) => void;
  onDuplicate: (entry: MaintenanceEntry | MaintenanceEntryWithDetails) => void;
  onDelete: (entry: MaintenanceEntry | MaintenanceEntryWithDetails) => void;
  onPlanClick: (planId: string) => void;
}): ColumnDef<MaintenanceEntry | MaintenanceEntryWithDetails>[] {
  return [
    {
      id: "date",
      accessorKey: "scheduledDate",
      header: () => t("maintenance.table.date"),
      cell: ({ row }) => {
        const entry = row.original;
        const isCompleted = !!entry.completedDate;
        const displayDate = isCompleted ? entry.completedDate : entry.scheduledDate;

        return h(
          "div",
          { class: isCompleted ? "opacity-50" : "" },
          h(DateTime, { date: displayDate as Date, format: "human", datetimeType: "date" })
        );
      },
    },
    {
      id: "name",
      accessorKey: "name",
      header: () => t("maintenance.table.name"),
      cell: ({ row }) => {
        const entry = row.original;
        const isCompleted = !!entry.completedDate;
        const hasPlan = !!entry.maintenancePlanId;

        const children = [
          h("span", { class: "font-medium" }, entry.name),
        ];

        if (hasPlan) {
          children.push(
            h(
              Badge,
              {
                variant: "secondary",
                class: "ml-2 cursor-pointer hover:opacity-70 transition-opacity",
                onClick: () => onPlanClick(entry.maintenancePlanId),
              },
              () => [
                h(MdiCalendarRepeat, { class: "w-3 h-3 mr-1" }),
                "Plan",
              ]
            )
          );
        }

        return h(
          "div",
          { class: `flex items-center gap-2 ${isCompleted ? "opacity-50" : ""}` },
          children
        );
      },
    },
    {
      id: "status",
      accessorKey: "completedDate",
      header: () => t("maintenance.table.status"),
      cell: ({ row }) => {
        const entry = row.original;
        const isCompleted = !!entry.completedDate;

        return h(
          Badge,
          { variant: isCompleted ? "default" : "outline" },
          () => isCompleted ? t("maintenance.status.completed") : t("maintenance.status.scheduled")
        );
      },
    },
    {
      id: "cost",
      accessorKey: "cost",
      header: () => t("maintenance.table.cost"),
      cell: ({ row }) => {
        const entry = row.original;
        const isCompleted = !!entry.completedDate;

        return h(
          "div",
          { class: isCompleted ? "opacity-50" : "" },
          h(Currency, { amount: Number(entry.cost) })
        );
      },
    },
    {
      id: "actions",
      header: () => "",
      cell: ({ row }) => {
        const entry = row.original;
        const isCompleted = !!entry.completedDate;

        const buttons = [];

        // Complete button - only show if not completed
        if (!isCompleted) {
          buttons.push(
            h(
              Button,
              {
                variant: "outline",
                size: "sm",
                onClick: () => onComplete(entry),
              },
              () => h(MdiCheck, { class: "w-4 h-4" })
            )
          );
        }

        // Edit button
        buttons.push(
          h(
            Button,
            {
              variant: "outline",
              size: "sm",
              onClick: () => onEdit(entry),
            },
            () => h(MdiPencil, { class: "w-4 h-4" })
          )
        );

        // Duplicate button
        buttons.push(
          h(
            Button,
            {
              variant: "outline",
              size: "sm",
              onClick: () => onDuplicate(entry),
            },
            () => h(MdiContentDuplicate, { class: "w-4 h-4" })
          )
        );

        // Delete button
        buttons.push(
          h(
            Button,
            {
              variant: "destructive",
              size: "sm",
              onClick: () => onDelete(entry),
            },
            () => h(MdiDelete, { class: "w-4 h-4" })
          )
        );

        return h(
          "div",
          { class: "flex items-center gap-2" },
          buttons
        );
      },
    },
  ];
}
