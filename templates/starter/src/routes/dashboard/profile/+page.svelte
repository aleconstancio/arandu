<script lang="ts">
  import { Card, SectionHeader, Input, Button, createForm, createToast } from '@thoth/bindrunes';
  import { string, email, minLength, pipe } from 'valibot';

  const toast = createToast();

  const form = createForm({
    schema: {
      name: pipe(string(), minLength(2, 'Name must be at least 2 characters')),
      email: pipe(string(), email('Invalid email address')),
      bio: string(),
    },
    initialValues: { name: '', email: '', bio: '' },
    onSubmit: async (values) => {
      await new Promise(r => setTimeout(r, 800));
      toast.success('Profile saved successfully');
    },
  });
</script>

<div class="space-y-6">
  {@render SectionHeader({ label: 'Profile' })}

  <Card variant="glass" class="p-6">
    <form onsubmit={form.handleSubmit} class="flex flex-col gap-5 max-w-lg">
      <Input
        label="Name"
        bind:value={form.values.name}
        error={form.errors.name}
        onblur={() => form.setFieldTouched('name')}
      />

      <Input
        label="Email"
        type="email"
        bind:value={form.values.email}
        error={form.errors.email}
        onblur={() => form.setFieldTouched('email')}
      />

      <div class="flex flex-col gap-1.5">
        <label class="text-sm font-medium" style="color: var(--muted-foreground);">Bio</label>
        <textarea
          bind:value={form.values.bio}
          rows={4}
          class="rounded-[--radius] border px-3 py-2 text-sm focus:outline-none focus:ring-2 focus:ring-[--ring]"
          style="background: var(--input); border-color: var(--border); color: var(--foreground);"
          placeholder="Tell us about yourself..."
        ></textarea>
      </div>

      <div class="flex items-center gap-3">
        <Button type="submit" loading={form.isSubmitting} disabled={!form.isDirty}>
          Save Changes
        </Button>
        {#if form.isDirty}
          <span class="text-xs" style="color: var(--muted-foreground);">Unsaved changes</span>
        {/if}
      </div>
    </form>
  </Card>
</div>
