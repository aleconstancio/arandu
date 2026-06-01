<script lang="ts">
  import { page } from '$app/stores';
  import { Card, PageHeader, PageLoading, Alert, Badge, Button, createQuery } from '@thoth/bindrunes';
  import { api } from '$lib/api';

  let userId = $derived($page.params.id);

  const userQuery = createQuery({
    key: `/api/users/${userId}`,
    fetcher: () => api.get(`/users/${userId}`),
  });
</script>

<div class="space-y-6">
  <PageHeader
    title={$userQuery.data?.name ?? 'User'}
    description={$userQuery.data?.email}
    backHref="/dashboard/users"
    breadcrumbs={[
      { label: 'Dashboard', href: '/dashboard' },
      { label: 'Users', href: '/dashboard/users' },
      { label: $userQuery.data?.name ?? 'User' },
    ]}
  >
    {#snippet actions()}
      <Button variant="outline">Edit</Button>
    {/snippet}
  </PageHeader>

  {#if $userQuery.isLoading}
    <PageLoading type="text" lines={4} />
  {:else if $userQuery.isError}
    <Alert variant="destructive" title="Error" description={$userQuery.error?.message} />
  {:else if $userQuery.data}
    <div class="grid grid-cols-1 md:grid-cols-2 gap-4">
      <Card variant="glass" class="p-6">
        <h3 class="text-sm font-semibold mb-4" style="color: var(--muted-foreground);">Profile</h3>
        <div class="space-y-3">
          <div>
            <p class="text-xs" style="color: var(--muted-foreground);">Name</p>
            <p class="text-sm" style="color: var(--foreground);">{$userQuery.data.name}</p>
          </div>
          <div>
            <p class="text-xs" style="color: var(--muted-foreground);">Email</p>
            <p class="text-sm" style="color: var(--foreground);">{$userQuery.data.email}</p>
          </div>
          <div>
            <p class="text-xs" style="color: var(--muted-foreground);">Role</p>
            <Badge variant="primary">{$userQuery.data.role}</Badge>
          </div>
        </div>
      </Card>
    </div>
  {/if}
</div>
