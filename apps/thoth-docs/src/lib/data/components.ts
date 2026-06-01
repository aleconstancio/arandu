export type ComponentMeta = {
  slug: string;
  label: string;
  category: string;
  description: string;
  importPath: string;
  props: { name: string; type: string; default?: string; description: string }[];
  examples: { title: string; code: string }[];
};

export const components: ComponentMeta[] = [
  {
    slug: 'button',
    label: 'Button',
    category: 'Foundation',
    description: '6 variants (primary/secondary/outline/ghost/destructive), 3 sizes, loading spinner, href support.',
    importPath: '@thoth/bindrunes',
    props: [
      { name: 'variant', type: "'primary' | 'secondary' | 'outline' | 'ghost' | 'destructive'", default: "'primary'", description: 'Button visual style' },
      { name: 'size', type: "'sm' | 'md' | 'lg'", default: "'md'", description: 'Button size' },
      { name: 'loading', type: 'boolean', default: 'false', description: 'Shows spinner and disables interaction' },
      { name: 'disabled', type: 'boolean', default: 'false', description: 'Disables the button' },
      { name: 'fullWidth', type: 'boolean', default: 'false', description: 'Expands to fill container width' },
      { name: 'href', type: 'string', description: 'Renders as an anchor tag' },
    ],
    examples: [
      {
        title: 'Variants',
        code: `<Button>Primary</Button>
<Button variant="secondary">Secondary</Button>
<Button variant="outline">Outline</Button>
<Button variant="ghost">Ghost</Button>
<Button variant="destructive">Destructive</Button>`,
      },
      {
        title: 'Sizes',
        code: `<Button size="sm">Small</Button>
<Button size="md">Medium</Button>
<Button size="lg">Large</Button>`,
      },
      {
        title: 'Loading state',
        code: `<Button loading>Saving...</Button>`,
      },
    ],
  },
  {
    slug: 'card',
    label: 'Card',
    category: 'Foundation',
    description: '4 variants (surface/glass/outlined/ghost), interactive mode, href link support.',
    importPath: '@thoth/bindrunes',
    props: [
      { name: 'variant', type: "'surface' | 'glass' | 'outlined' | 'ghost'", default: "'surface'", description: 'Card visual style' },
      { name: 'interactive', type: 'boolean', default: 'false', description: 'Adds hover/active effects and cursor' },
      { name: 'padding', type: 'boolean', default: 'true', description: 'Applies default padding' },
      { name: 'href', type: 'string', description: 'Renders as an anchor tag' },
    ],
    examples: [
      {
        title: 'Glass card',
        code: `<Card variant="glass" class="p-6">
  <h2 class="font-semibold">Glass Card</h2>
  <p class="text-sm text-muted-foreground">With backdrop blur effect</p>
</Card>`,
      },
    ],
  },
  {
    slug: 'input',
    label: 'Input',
    category: 'Foundation',
    description: 'Text input with label, error/helper text, prefix/suffix slots. $bindable.',
    importPath: '@thoth/bindrunes',
    props: [
      { name: 'label', type: 'string', description: 'Input label text' },
      { name: 'error', type: 'string', description: 'Error message displayed below input' },
      { name: 'placeholder', type: 'string', description: 'Placeholder text' },
      { name: 'type', type: 'string', default: "'text'", description: 'HTML input type' },
      { name: 'value', type: 'string', description: 'Bind:value for two-way binding' },
    ],
    examples: [
      {
        title: 'With label and error',
        code: `<Input label="Email" placeholder="you@example.com" />
<Input label="Password" error="Invalid password" type="password" />`,
      },
    ],
  },
  {
    slug: 'badge',
    label: 'Badge',
    category: 'Foundation',
    description: '7 variants including success/warning/destructive.',
    importPath: '@thoth/bindrunes',
    props: [
      { name: 'variant', type: "'default' | 'primary' | 'secondary' | 'success' | 'warning' | 'destructive' | 'info'", default: "'default'", description: 'Badge color variant' },
    ],
    examples: [
      {
        title: 'Variants',
        code: `<Badge>Default</Badge>
<Badge variant="primary">Primary</Badge>
<Badge variant="success">Success</Badge>
<Badge variant="warning">Warning</Badge>
<Badge variant="destructive">Destructive</Badge>`,
      },
    ],
  },
  {
    slug: 'alert',
    label: 'Alert',
    category: 'Feedback',
    description: 'Info/success/warning/destructive with icon, title, description, action.',
    importPath: '@thoth/bindrunes',
    props: [
      { name: 'variant', type: "'info' | 'success' | 'warning' | 'destructive'", default: "'info'", description: 'Alert color variant' },
      { name: 'title', type: 'string', description: 'Alert title' },
      { name: 'description', type: 'string', description: 'Alert body text' },
    ],
    examples: [
      {
        title: 'Variants',
        code: `<Alert variant="info" title="Info" description="This is informational." />
<Alert variant="success" title="Success" description="Operation completed." />
<Alert variant="warning" title="Warning" description="Approaching limit." />
<Alert variant="destructive" title="Error" description="Something failed." />`,
      },
    ],
  },
  {
    slug: 'dialog',
    label: 'Dialog',
    category: 'Overlays',
    description: 'Modal dialog with overlay, animation, title, icon, and action buttons.',
    importPath: '@thoth/bindrunes',
    props: [
      { name: 'open', type: 'boolean', description: 'Bind:open for two-way binding' },
      { name: 'title', type: 'string', description: 'Dialog title' },
    ],
    examples: [
      {
        title: 'Basic dialog',
        code: `<script lang="ts">
  let open = $state(false);
</script>

<Button onclick={() => open = true}>Open Dialog</Button>
<Dialog bind:open title="Confirm Action">
  {#snippet children()}
    <p>Are you sure you want to proceed?</p>
  {/snippet}
  {#snippet actions()}
    <Button variant="ghost" onclick={() => open = false}>Cancel</Button>
    <Button onclick={() => open = false}>Confirm</Button>
  {/snippet}
</Dialog>`,
      },
    ],
  },
  {
    slug: 'sheet',
    label: 'Sheet',
    category: 'Overlays',
    description: 'Side-panel overlay with fly transitions. Supports left/right/top/bottom.',
    importPath: '@thoth/bindrunes',
    props: [
      { name: 'open', type: 'boolean', description: 'Bind:open for two-way binding' },
      { name: 'side', type: "'left' | 'right' | 'top' | 'bottom'", default: "'right'", description: 'Panel position' },
      { name: 'title', type: 'string', description: 'Sheet title in header' },
    ],
    examples: [
      {
        title: 'Right panel',
        code: `<script lang="ts">
  let open = $state(false);
</script>

<Button onclick={() => open = true}>Open Settings</Button>
<Sheet bind:open title="Settings">
  <p>Sheet content goes here.</p>
  {#snippet footer()}
    <Button onclick={() => open = false}>Close</Button>
  {/snippet}
</Sheet>`,
      },
    ],
  },
  {
    slug: 'popover',
    label: 'Popover',
    category: 'Overlays',
    description: 'Positioned popover with outside-click and ESC dismiss.',
    importPath: '@thoth/bindrunes',
    props: [
      { name: 'open', type: 'boolean', description: 'Bind:open for two-way binding' },
      { name: 'side', type: "'top' | 'right' | 'bottom' | 'left'", default: "'bottom'", description: 'Popover position' },
    ],
    examples: [
      {
        title: 'Basic popover',
        code: `<Popover>
  {#snippet trigger()}
    <Button>Open Popover</Button>
  {/snippet}
  <div class="p-2">Popover content here</div>
</Popover>`,
      },
    ],
  },
  {
    slug: 'popconfirm',
    label: 'Popconfirm',
    category: 'Overlays',
    description: 'Confirmation popover for destructive actions with confirm/cancel.',
    importPath: '@thoth/bindrunes',
    props: [
      { name: 'title', type: 'string', default: "'Are you sure?'", description: 'Confirmation title' },
      { name: 'description', type: 'string', description: 'Additional description' },
      { name: 'confirmLabel', type: 'string', default: "'Confirm'", description: 'Confirm button text' },
      { name: 'destructive', type: 'boolean', default: 'false', description: 'Uses destructive button variant' },
      { name: 'onConfirm', type: '() => void', description: 'Called when confirmed' },
    ],
    examples: [
      {
        title: 'Delete confirmation',
        code: `<Popconfirm
  title="Delete user?"
  description="This action cannot be undone."
  destructive
  onConfirm={handleDelete}
>
  {#snippet trigger()}
    <Button variant="destructive">Delete</Button>
  {/snippet}
</Popconfirm>`,
      },
    ],
  },
  {
    slug: 'accordion',
    label: 'Accordion',
    category: 'Navigation',
    description: 'Expandable content sections with single/multiple mode and animated height.',
    importPath: '@thoth/bindrunes',
    props: [
      { name: 'multiple', type: 'boolean', default: 'false', description: 'Allow multiple sections open' },
      { name: 'value', type: 'string[]', description: 'Bind:value for open sections' },
    ],
    examples: [
      {
        title: 'Basic accordion',
        code: `<Accordion>
  <AccordionItem value="item-1">
    {#snippet trigger()}Section 1{/snippet}
    <p>Content for section 1</p>
  </AccordionItem>
  <AccordionItem value="item-2">
    {#snippet trigger()}Section 2{/snippet}
    <p>Content for section 2</p>
  </AccordionItem>
</Accordion>`,
      },
    ],
  },
  {
    slug: 'tabs',
    label: 'Tabs',
    category: 'Navigation',
    description: 'Tabbed interface with Tabs, TabsList, TabsTrigger, TabsContent.',
    importPath: '@thoth/bindrunes',
    props: [
      { name: 'value', type: 'string', description: 'Bind:value for active tab' },
    ],
    examples: [
      {
        title: 'Basic tabs',
        code: `<script lang="ts">
  let tab = $state('tab1');
</script>

<Tabs bind:value={tab}>
  <TabsList>
    <TabsTrigger value="tab1">Tab 1</TabsTrigger>
    <TabsTrigger value="tab2">Tab 2</TabsTrigger>
  </TabsList>
  <TabsContent value="tab1">Content 1</TabsContent>
  <TabsContent value="tab2">Content 2</TabsContent>
</Tabs>`,
      },
    ],
  },
  {
    slug: 'data-table',
    label: 'DataTable',
    category: 'Data',
    description: 'Sortable columns, pagination, row click, selection, striped rows.',
    importPath: '@thoth/bindrunes',
    props: [
      { name: 'data', type: 'any[]', description: 'Row data array' },
      { name: 'columns', type: '{ key: string; label: string; sortable?: boolean }[]', description: 'Column definitions' },
      { name: 'hoverable', type: 'boolean', default: 'false', description: 'Row hover effect' },
      { name: 'striped', type: 'boolean', default: 'false', description: 'Alternating row colors' },
    ],
    examples: [
      {
        title: 'Basic table',
        code: `<DataTable
  columns={[
    { key: 'name', label: 'Name', sortable: true },
    { key: 'email', label: 'Email' },
  ]}
  data={[
    { name: 'Alice', email: 'alice@example.com' },
    { name: 'Bob', email: 'bob@example.com' },
  ]}
  hoverable
  striped
/>`,
      },
    ],
  },
  {
    slug: 'create-query',
    label: 'createQuery',
    category: 'Composables',
    description: 'Reactive data fetching with cache dedup, SWR, retry, polling, window focus refetch.',
    importPath: '@thoth/bindrunes',
    props: [
      { name: 'key', type: 'string', description: 'Cache key for dedup' },
      { name: 'fetcher', type: '() => Promise<T>', description: 'Async fetch function' },
      { name: 'staleTime', type: 'number', default: '0', description: 'Milliseconds before data is stale' },
      { name: 'retry', type: 'number', default: '3', description: 'Retry count on error' },
      { name: 'refetchOnWindowFocus', type: 'boolean', default: 'true', description: 'Refetch when tab gains focus' },
      { name: 'refetchInterval', type: 'number', description: 'Polling interval in ms' },
    ],
    examples: [
      {
        title: 'Basic usage',
        code: `<script lang="ts">
  import { createQuery } from '@thoth/bindrunes';

  const users = createQuery<User[]>({
    key: '/api/users',
    fetcher: () => api.get<User[]>('/users'),
    staleTime: 30_000,
  });
</script>

{#if users.isLoading}
  <PageLoading type="table" />
{:else if users.isError}
  <Alert variant="destructive" title="Error" description={users.error?.message} />
{:else}
  <DataTable data={users.data} columns={...} />
{/if}`,
      },
    ],
  },
  {
    slug: 'create-mutation',
    label: 'createMutation',
    category: 'Composables',
    description: 'Mutation lifecycle (idle → loading → success/error) with callbacks.',
    importPath: '@thoth/bindrunes',
    props: [
      { name: 'mutator', type: '(vars: T) => Promise<R>', description: 'Async mutation function' },
      { name: 'onSuccess', type: '(data: R, vars: T) => void', description: 'Called on success' },
      { name: 'onError', type: '(err: Error, vars: T) => void', description: 'Called on error' },
    ],
    examples: [
      {
        title: 'Create user',
        code: `<script lang="ts">
  const createUser = createMutation<void, { name: string }>({
    mutator: (vars) => api.post('/users', vars),
    onSuccess: () => invalidateQuery('/api/users'),
  });
</script>

<button onclick={() => createUser.mutate({ name: 'Ale' })} disabled={createUser.isLoading}>
  {createUser.isLoading ? 'Creating...' : 'Create User'}
</button>`,
      },
    ],
  },
  {
    slug: 'create-form',
    label: 'createForm',
    category: 'Composables',
    description: 'Typesafe form state with valibot validation, touched/dirty tracking.',
    importPath: '@thoth/bindrunes',
    props: [
      { name: 'schema', type: 'Record<string, BaseSchema>', description: 'Valibot schema per field' },
      { name: 'initialValues', type: 'Record<string, any>', description: 'Initial form values' },
      { name: 'onSubmit', type: '(values) => Promise<void> | void', description: 'Submit handler' },
    ],
    examples: [
      {
        title: 'Validated form',
        code: `<script lang="ts">
  import { createForm, Form, Input, Button } from '@thoth/bindrunes';
  import { string, email, minLength, pipe } from 'valibot';

  const form = createForm({
    schema: {
      name: pipe(string(), minLength(3, 'Min 3 chars')),
      email: pipe(string(), email('Invalid email')),
    },
    initialValues: { name: '', email: '' },
    onSubmit: async (values) => await api.post('/users', values),
  });
</script>

<Form onsubmit={form.handleSubmit}>
  <Input label="Name" bind:value={form.values.name} error={form.errors.name} />
  <Input label="Email" bind:value={form.values.email} error={form.errors.email} />
  <Button type="submit" loading={form.isSubmitting}>Save</Button>
</Form>`,
      },
    ],
  },
  {
    slug: 'create-table',
    label: 'createTable',
    category: 'Composables',
    description: 'Reactive DataTable state: sorting, filtering, pagination, row selection.',
    importPath: '@thoth/bindrunes',
    props: [
      { name: 'data', type: 'T[] | (() => T[])', description: 'Row data source' },
      { name: 'columns', type: 'Column<T>[]', description: 'Column definitions' },
      { name: 'initialState', type: 'object', description: 'Initial sort/filter/pagination' },
    ],
    examples: [
      {
        title: 'Reactive table state',
        code: `<script lang="ts">
  import { createTable } from '@thoth/bindrunes';

  const table = createTable({
    data: users,
    columns: [
      { key: 'name', label: 'Name', sortable: true },
      { key: 'email', label: 'Email', filterable: true },
    ],
  });
</script>

<DataTable data={table.data} columns={table.columns} />`,
      },
    ],
  },
  {
    slug: 'create-wizard',
    label: 'createWizard',
    category: 'Composables',
    description: 'Multi-step form wizard with per-step validation, back/next, progress.',
    importPath: '@thoth/bindrunes',
    props: [
      { name: 'steps', type: 'WizardStep[]', description: 'Step definitions with optional schemas' },
      { name: 'onSubmit', type: '(values) => Promise<void>', description: 'Final submit handler' },
    ],
    examples: [
      {
        title: '3-step wizard',
        code: `<script lang="ts">
  import { createWizard } from '@thoth/bindrunes';

  const wizard = createWizard({
    steps: [
      { id: 'personal', label: 'Personal', schema: { name: string([minLength(2)]) } },
      { id: 'confirm', label: 'Confirm' },
    ],
    onSubmit: async (values) => await api.post('/users', values),
  });
</script>

<Button onclick={wizard.isLastStep ? wizard.submit : wizard.next}>
  {wizard.isLastStep ? 'Submit' : 'Next'}
</Button>`,
      },
    ],
  },
  {
    slug: 'create-toast',
    label: 'createToast',
    category: 'Composables',
    description: 'Typed svelte-sonner wrapper with success/error/warning/info and actions.',
    importPath: '@thoth/bindrunes',
    props: [
      { name: 'defaultDuration', type: 'number', default: '4000', description: 'Default toast duration' },
    ],
    examples: [
      {
        title: 'Basic toasts',
        code: `const toast = createToast();

toast.success('Saved!');
toast.error('Failed', { action: { label: 'Retry', onClick: retry } });
toast.warning('Session expiring');`,
      },
    ],
  },
  {
    slug: 'create-theme',
    label: 'createTheme',
    category: 'Composables',
    description: 'Runtime theme switching with 7 built-in presets and localStorage persistence.',
    importPath: '@thoth/bindrunes',
    props: [
      { name: 'default', type: 'Theme', default: "'dracula'", description: 'Initial theme' },
    ],
    examples: [
      {
        title: 'Theme switcher',
        code: `<script lang="ts">
  import { createTheme } from '@thoth/bindrunes';
  const theme = createTheme({ default: 'dracula' });
</script>

{#each theme.themes as t}
  <Button variant={theme.theme === t ? 'primary' : 'outline'} onclick={() => theme.setTheme(t)}>
    {t}
  </Button>
{/each}`,
      },
    ],
  },
];

export const categories = [...new Set(components.map(c => c.category))];

export function getComponentBySlug(slug: string): ComponentMeta | undefined {
  return components.find(c => c.slug === slug);
}

export function getComponentsByCategory(category: string): ComponentMeta[] {
  return components.filter(c => c.category === category);
}
