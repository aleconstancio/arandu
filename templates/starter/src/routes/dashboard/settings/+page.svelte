<script lang="ts">
  import { Card, SectionHeader, Input, Button, Switch, Label, createForm, createToast, createTheme } from '@thoth/bindrunes';
  import { string, minLength, pipe } from 'valibot';

  const toast = createToast();
  const theme = createTheme({ default: 'dracula' });

  const form = createForm({
    schema: {
      appName: pipe(string(), minLength(1, 'App name is required')),
    },
    initialValues: { appName: 'My App' },
    onSubmit: async (values) => {
      await new Promise(r => setTimeout(r, 500));
      toast.success('Settings saved');
    },
  });

  let notifications = $state(true);
</script>

<div class="space-y-6">
  {@render SectionHeader({ label: 'Settings' })}

  <Card variant="glass" class="p-6">
    <h2 class="text-lg font-semibold mb-4" style="color: var(--foreground);">General</h2>
    <form onsubmit={form.handleSubmit} class="flex flex-col gap-4 max-w-lg">
      <Input
        label="Application Name"
        bind:value={form.values.appName}
        error={form.errors.appName}
      />
      <div class="flex items-center justify-between">
        <Label>Email Notifications</Label>
        <Switch bind:checked={notifications} />
      </div>
      <div class="flex justify-end">
        <Button type="submit" loading={form.isSubmitting}>Save</Button>
      </div>
    </form>
  </Card>

  <Card variant="glass" class="p-6">
    <h2 class="text-lg font-semibold mb-4" style="color: var(--foreground);">Theme</h2>
    <div class="flex flex-wrap gap-2">
      {#each theme.themes as t}
        <Button
          variant={theme.theme === t ? 'primary' : 'outline'}
          size="sm"
          onclick={() => theme.setTheme(t)}
        >
          {t}
        </Button>
      {/each}
    </div>
  </Card>
</div>
