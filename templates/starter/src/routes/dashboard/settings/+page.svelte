<script lang="ts">
  import { Card, SectionHeader, Input, Button, Switch, Label } from 'bindrunes';

  let appName = $state('My App');
  let notifications = $state(true);
  let darkMode = $state(true);
</script>

<div class="space-y-6">
  {@render SectionHeader({ label: 'Settings' })}

  <Card variant="glass" class="p-6">
    <h2 class="text-lg font-semibold mb-4" style="color: var(--foreground);">General</h2>
    <div class="flex flex-col gap-4">
      <Input
        name="appName"
        label="Application Name"
        bind:value={appName}
      />
    </div>
  </Card>

  <Card variant="glass" class="p-6">
    <h2 class="text-lg font-semibold mb-4" style="color: var(--foreground);">Preferences</h2>
    <div class="flex flex-col gap-4">
      <div class="flex items-center justify-between">
        <Label>Email Notifications</Label>
        <Switch bind:checked={notifications} />
      </div>
      <div class="flex items-center justify-between">
        <Label>Dark Mode</Label>
        <Switch bind:checked={darkMode} />
      </div>
    </div>
  </Card>

  <div class="flex justify-end">
    <Button variant="primary">Save Changes</Button>
  </div>
</div>
