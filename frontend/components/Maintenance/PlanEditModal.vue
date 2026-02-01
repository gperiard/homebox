<template>
  <Dialog :dialog-id="DialogID.EditMaintenancePlan">
    <DialogContent class="max-h-[90vh] overflow-y-auto">
      <DialogHeader>
        <DialogTitle>
          {{ planForm.id ? "Update Maintenance Plan" : "Create Maintenance Plan" }}
        </DialogTitle>
      </DialogHeader>

      <form class="flex flex-col gap-4" @submit.prevent="handleSubmit">
        <!-- Name -->
        <FormTextField v-model="planForm.name" :required="true" label="Name" autofocus />

        <!-- Description -->
        <FormTextArea v-model="planForm.description" label="Description" />

        <!-- Interval -->
        <div class="flex flex-col gap-2">
          <Label>Interval</Label>
          <div class="grid grid-cols-3 gap-2">
            <Button
              v-for="preset in intervalPresets"
              :key="preset.days"
              type="button"
              variant="outline"
              :class="{
                'border-primary bg-primary/10': planForm.intervalDays === preset.days,
              }"
              @click="planForm.intervalDays = preset.days"
            >
              {{ preset.label }}
            </Button>
          </div>
        </div>

        <!-- Advanced Section -->
        <Collapsible>
          <CollapsibleTrigger as-child>
            <Button type="button" variant="ghost" class="flex w-full items-center justify-between p-2">
              <span>Advanced</span>
              <MdiChevronDown class="h-4 w-4 transition-transform" />
            </Button>
          </CollapsibleTrigger>
          <CollapsibleContent>
            <FormTextField
              v-model.number="planForm.intervalDays"
              type="number"
              label="Custom Interval (days)"
              :min="1"
            />
          </CollapsibleContent>
        </Collapsible>

        <!-- First Scheduled Date -->
        <div class="flex flex-col gap-2">
          <Label>First Scheduled Date</Label>
          <p class="text-xs text-muted-foreground">
            By default, the first maintenance will be scheduled {{ planForm.intervalDays }} days from today. You can
            override this below.
          </p>
          <DatePicker v-model="planForm.firstScheduledDate" label="" />
        </div>

        <!-- Cost -->
        <FormTextField v-model="planForm.cost" type="number" label="Cost" step="0.01" :min="0" />

        <!-- Active Toggle -->
        <div class="flex items-center gap-2">
          <Switch :id="activeSwitchId" v-model:checked="planForm.active" />
          <Label :for="activeSwitchId">Active</Label>
        </div>

        <DialogFooter>
          <Button type="submit">
            {{ planForm.id ? "Update Plan" : "Create Plan" }}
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
  import { Collapsible, CollapsibleContent, CollapsibleTrigger } from "@/components/ui/collapsible";
  import { Switch } from "@/components/ui/switch";
  import { Label } from "@/components/ui/label";
  import { useDialog } from "@/components/ui/dialog-provider";
  import FormTextField from "~/components/Form/TextField.vue";
  import FormTextArea from "~/components/Form/TextArea.vue";
  import DatePicker from "~/components/Form/DatePicker.vue";
  import Button from "@/components/ui/button/Button.vue";
  import MdiChevronDown from "~icons/mdi/chevron-down";

  const { closeDialog, registerOpenDialogCallback } = useDialog();
  const { t } = useI18n();
  const api = useUserApi();

  const activeSwitchId = useId();

  const intervalPresets = [
    { label: "Weekly", days: 7 },
    { label: "Monthly", days: 30 },
    { label: "Quarterly", days: 90 },
    { label: "Every 30 days", days: 30 },
    { label: "Every 90 days", days: 90 },
    { label: "Every 6 months", days: 182 },
    { label: "Yearly", days: 365 },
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

  async function handleSubmit() {
    if (!planForm.itemId) {
      toast.error("Item ID is required");
      return;
    }

    // Compute firstScheduledDate if not overridden
    let computedFirstScheduledDate: string;
    if (planForm.firstScheduledDate) {
      computedFirstScheduledDate = planForm.firstScheduledDate.toISOString();
    } else {
      const defaultDate = new Date();
      defaultDate.setDate(defaultDate.getDate() + planForm.intervalDays);
      computedFirstScheduledDate = defaultDate.toISOString();
    }

    const payload = {
      name: planForm.name,
      description: planForm.description,
      intervalDays: planForm.intervalDays,
      firstScheduledDate: computedFirstScheduledDate,
      cost: parseFloat(planForm.cost) ? planForm.cost : "0",
      active: planForm.active,
    };

    if (planForm.id) {
      // Update existing plan
      const { error } = await api.items.plans.update(planForm.itemId, planForm.id, payload);

      if (error) {
        toast.error("Failed to update maintenance plan");
        return;
      }

      toast.success("Maintenance plan updated successfully");
    } else {
      // Create new plan
      const { error } = await api.items.plans.create(planForm.itemId, payload);

      if (error) {
        toast.error("Failed to create maintenance plan");
        return;
      }

      toast.success("Maintenance plan created successfully");
    }

    closeDialog(DialogID.EditMaintenancePlan, true);
  }

  onMounted(() => {
    const cleanup = registerOpenDialogCallback(DialogID.EditMaintenancePlan, params => {
      switch (params.type) {
        case "create":
          // Reset form for new plan
          planForm.id = null;
          planForm.name = "";
          planForm.description = "";
          planForm.intervalDays = 30;
          planForm.firstScheduledDate = null;
          planForm.cost = "";
          planForm.active = true;
          planForm.itemId = params.itemId;
          break;
        case "update":
          // Populate form with existing plan data
          planForm.id = params.plan.id;
          planForm.name = params.plan.name;
          planForm.description = params.plan.description;
          planForm.intervalDays = params.plan.intervalDays;
          planForm.firstScheduledDate = null; // Don't show firstScheduledDate for updates
          planForm.cost = params.plan.cost;
          planForm.active = params.plan.active;
          planForm.itemId = params.plan.itemId;
          break;
      }
    });

    onUnmounted(cleanup);
  });
</script>
