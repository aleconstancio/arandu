<script lang="ts">
  import { Card, SectionHeader, Button, DataTable, EmptyState, PageLoading, Alert, createQuery, createMutation, invalidateQuery, createToast } from '@thoth/bindrunes';
  import { api } from '$lib/api';

  type User = { id: string; name: string; email: string; role: string };

  const toast = createToast();

  const usersQuery = createQuery<User[]>({
    key: '/api/users',
    fetcher: () => api.get<User[]>('/users'),
    staleTime: 30_000,
    onError: (err) => toast.error(err.message),
  });

  const deleteUser = createMutation<void, string>({
    mutator: (id) => api.delete(`/users/${id}`),
    onSuccess: () => {
      invalidateQuery('/api/users');
      toast.success('User deleted successfully');
    },
    onError: (err) => toast.error(err.message),
  });

  const columns = [
    { key: 'name', label: 'Name', sortable: true },
    { key: 'email', label: 'Email', sortable: true },
    { key: 'role', label: 'Role' },
  ];
</script>

<div class="space-y-6">
  {@render SectionHeader({ label: 'Users' })}

  {#if $usersQuery.isLoading}
    <PageLoading type="table" />
  {:else if $usersQuery.isError}
    <Alert variant="destructive" title="Error" description={$usersQuery.error?.message} />
  {:else if $usersQuery.data?.length === 0}
    <EmptyState title="No users" description="No users found in the system." />
  {:else}
    <Card variant="glass" class="p-6">
      <DataTable
        data={$usersQuery.data ?? []}
        {columns}
        hoverable
        striped
        currentPage={1}
        totalPages={1}
      />
    </Card>
  {/if}
</div>
