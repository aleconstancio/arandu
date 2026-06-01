<script lang="ts">
  import { Card, SectionHeader, Input, Button, Badge, createWizard, createToast } from '@thoth/bindrunes';
  import { string, minLength, pipe, email } from 'valibot';

  const toast = createToast();

  const wizard = createWizard({
    steps: [
      {
        id: 'personal',
        label: 'Personal Info',
        schema: {
          name: pipe(string(), minLength(2, 'Name is required')),
          email: pipe(string(), email('Invalid email')),
        },
      },
      {
        id: 'preferences',
        label: 'Preferences',
        schema: {
          language: string(),
          notifications: string(),
        },
      },
      { id: 'confirm', label: 'Confirm' },
    ],
    initialValues: { name: '', email: '', language: 'pt-BR', notifications: 'all' },
    onSubmit: async (values) => {
      await new Promise(r => setTimeout(r, 1000));
      toast.success('Onboarding completed!');
    },
  });
</script>

<div class="space-y-6">
  {@render SectionHeader({ label: 'Onboarding' })}

  <!-- Step Indicator -->
  <div class="flex gap-2">
    {#each wizard.steps as step, i}
      <Badge
        variant={wizard.currentStep.id === step.id ? 'primary' : wizard.completedSteps.has(step.id) ? 'success' : 'secondary'}
      >
        {i + 1}. {step.label}
      </Badge>
    {/each}
  </div>

  <Card variant="glass" class="p-6">
    {#if wizard.currentStep.id === 'personal'}
      <h2 class="text-lg font-semibold mb-4" style="color: var(--foreground);">Personal Information</h2>
      <div class="flex flex-col gap-4 max-w-lg">
        <Input
          label="Name"
          bind:value={wizard.values.name}
          error={wizard.errors.name}
        />
        <Input
          label="Email"
          type="email"
          bind:value={wizard.values.email}
          error={wizard.errors.email}
        />
      </div>

    {:else if wizard.currentStep.id === 'preferences'}
      <h2 class="text-lg font-semibold mb-4" style="color: var(--foreground);">Preferences</h2>
      <div class="flex flex-col gap-4 max-w-lg">
        <div class="flex flex-col gap-1.5">
          <label class="text-sm font-medium" style="color: var(--muted-foreground);">Language</label>
          <select
            bind:value={wizard.values.language}
            class="rounded-[--radius] border px-3 py-2 text-sm focus:outline-none focus:ring-2 focus:ring-[--ring]"
            style="background: var(--input); border-color: var(--border); color: var(--foreground);"
          >
            <option value="pt-BR">Portuguese (BR)</option>
            <option value="en">English</option>
            <option value="es">Spanish</option>
          </select>
        </div>
        <div class="flex flex-col gap-1.5">
          <label class="text-sm font-medium" style="color: var(--muted-foreground);">Notifications</label>
          <select
            bind:value={wizard.values.notifications}
            class="rounded-[--radius] border px-3 py-2 text-sm focus:outline-none focus:ring-2 focus:ring-[--ring]"
            style="background: var(--input); border-color: var(--border); color: var(--foreground);"
          >
            <option value="all">All notifications</option>
            <option value="important">Important only</option>
            <option value="none">None</option>
          </select>
        </div>
      </div>

    {:else if wizard.currentStep.id === 'confirm'}
      <h2 class="text-lg font-semibold mb-4" style="color: var(--foreground);">Confirm Your Details</h2>
      <div class="space-y-2 text-sm" style="color: var(--muted-foreground);">
        <p><span class="font-medium" style="color: var(--foreground);">Name:</span> {wizard.values.name}</p>
        <p><span class="font-medium" style="color: var(--foreground);">Email:</span> {wizard.values.email}</p>
        <p><span class="font-medium" style="color: var(--foreground);">Language:</span> {wizard.values.language}</p>
        <p><span class="font-medium" style="color: var(--foreground);">Notifications:</span> {wizard.values.notifications}</p>
      </div>
    {/if}

    <div class="flex justify-between mt-6">
      <Button variant="ghost" onclick={wizard.back} disabled={wizard.isFirstStep}>
        Back
      </Button>
      <Button onclick={wizard.isLastStep ? wizard.submit : wizard.next} loading={wizard.isSubmitting}>
        {wizard.isLastStep ? 'Complete' : 'Next'}
      </Button>
    </div>
  </Card>
</div>
