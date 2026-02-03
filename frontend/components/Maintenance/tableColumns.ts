import type { ColumnDef } from "@tanstack/vue-table";
import { h } from "vue";
import Badge from "@/components/ui/badge/Badge.vue";
import Button from "~/components/ui/button/Button.vue";
import DateTime from "~/components/global/DateTime.vue";
import Currency from "~/components/global/Currency.vue";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu";
import type { MaintenanceEntry, MaintenanceEntryWithDetails } from "~/lib/api/types/data-contracts";
import MdiCalendarRepeat from "~icons/mdi/calendar-repeat";
import MdiCalendarClock from "~icons/mdi/calendar-clock";
import MdiCheck from "~icons/mdi/check";
import MdiPencil from "~icons/mdi/pencil";
import MdiContentDuplicate from "~icons/mdi/content-duplicate";
import MdiDelete from "~icons/mdi/delete";
import MdiDotsVertical from "~icons/mdi/dots-vertical";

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
      id: "status",
      header: () => "",
      cell: ({ row }) => {
        const entry = row.original;
        const isCompleted = !!entry.completedDate;

        return h(
          "div",
          {
            class: "flex items-center justify-center",
            title: isCompleted ? t("maintenance.status.completed") : t("maintenance.status.scheduled"),
          },
          isCompleted
            ? h(MdiCheck, { class: "text-muted-foreground" })
            : h(MdiCalendarClock, { class: "text-muted-foreground" })
        );
      },
    },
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

        return h("div", { class: isCompleted ? "opacity-50" : "" }, h("span", { class: "font-medium" }, entry.name));
      },
    },
    {
      id: "cost",
      accessorKey: "cost",
      header: () => t("maintenance.table.cost"),
      cell: ({ row }) => {
        const entry = row.original;
        const isCompleted = !!entry.completedDate;

        return h("div", { class: isCompleted ? "opacity-50" : "" }, h(Currency, { amount: Number(entry.cost) }));
      },
    },
    {
      id: "actions",
      header: () => "",
      cell: ({ row }) => {
        const entry = row.original;
        const isCompleted = !!entry.completedDate;
        const hasPlan = !!entry.maintenancePlanId;

        const actions = [];

        // Plan badge - show if entry has a plan
        if (hasPlan) {
          actions.push(
            h(
              Badge,
              {
                variant: "outline",
                class: "cursor-pointer hover:bg-secondary/50 transition-colors text-xs opacity-60",
                onClick: () => onPlanClick(entry.maintenancePlanId),
              },
              () => [h(MdiCalendarRepeat, { class: "w-3 h-3 mr-1" }), "Plan"]
            )
          );
        }

        // Complete button - primary action, only show if not completed
        if (!isCompleted) {
          actions.push(
            h(
              Button,
              {
                variant: "outline",
                size: "sm",
                onClick: () => onComplete(entry),
                title: t("maintenance.list.complete"),
              },
              () => [h(MdiCheck, { class: "w-4 h-4" }), t("maintenance.list.complete")]
            )
          );
        }

        // More actions dropdown menu
        actions.push(
          h(DropdownMenu, null, () => [
            h(DropdownMenuTrigger, { asChild: true }, () =>
              h(
                Button,
                {
                  variant: "ghost",
                  size: "sm",
                  class: "h-8 w-8 p-0",
                },
                () => h(MdiDotsVertical, { class: "w-4 h-4" })
              )
            ),
            h(DropdownMenuContent, { align: "end" }, () => [
              // Edit
              h(DropdownMenuItem, { onClick: () => onEdit(entry) }, () => [
                h(MdiPencil, { class: "mr-2 w-4 h-4" }),
                t("global.edit"),
              ]),
              // Duplicate
              h(DropdownMenuItem, { onClick: () => onDuplicate(entry) }, () => [
                h(MdiContentDuplicate, { class: "mr-2 w-4 h-4" }),
                t("global.duplicate"),
              ]),
              h(DropdownMenuSeparator),
              // Delete
              h(
                DropdownMenuItem,
                {
                  class: "text-destructive focus:text-destructive",
                  onClick: () => onDelete(entry),
                },
                () => [h(MdiDelete, { class: "mr-2 w-4 h-4" }), t("global.delete")]
              ),
            ]),
          ])
        );

        return h("div", { class: "flex w-full justify-end gap-2" }, actions);
      },
    },
  ];
}
