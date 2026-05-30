<script lang="ts">
  import { page } from '$app/stores';
  import { goto } from '$app/navigation';
  import { DashboardShell, AuthGuard, createAuth } from '@thoth/ui';

  const auth = createAuth();
  let { children } = $props();

  function handleLogout() {
    auth.logout();
    goto('/');
  }

  const navigationGroups = [
    {
      label: 'Main',
      items: [
        { title: 'Dashboard', to: '/dashboard', description: 'Overview', icon: '📊' },
      ],
    },
  ];
</script>

<DashboardShell
  appName="My App"
  appSubtitle="Dashboard"
  brandIcon="🧠"
  navigation={navigationGroups}
  pathname={$page.url.pathname}
>
  <div class="flex items-center justify-end gap-3 mb-4">
    <button
      onclick={handleLogout}
      class="px-3 py-2 rounded-[--radius] border text-sm cursor-pointer transition-all"
      style="border-color: var(--border); color: var(--muted-foreground);"
    >
      Sign Out
    </button>
  </div>
  <AuthGuard>
    {@render children()}
  </AuthGuard>
</DashboardShell>
