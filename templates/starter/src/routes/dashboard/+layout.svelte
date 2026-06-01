<script lang="ts">
  import { page } from '$app/stores';
  import { goto } from '$app/navigation';
  import { DashboardShell, AuthGuard, Omnibar, createOmnibar, deriveOmnibarOptions } from '@thoth/bindrunes';
  import { auth } from '$lib/api';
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
        { title: 'Users', to: '/dashboard/users', description: 'User management', icon: '👥' },
        { title: 'Profile', to: '/dashboard/profile', description: 'Your profile', icon: '👤' },
        { title: 'Onboarding', to: '/dashboard/onboarding', description: 'Setup wizard', icon: '🚀' },
        { title: 'Settings', to: '/dashboard/settings', description: 'App settings', icon: '⚙️' },
      ],
    },
  ];

  const omnibarOptions = deriveOmnibarOptions(navigationGroups);
  const omnibar = createOmnibar({ options: omnibarOptions });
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
      onclick={() => omnibar.open()}
      class="flex items-center gap-3 px-4 py-2 rounded-[--radius] border text-sm cursor-pointer transition-all"
      style="border-color: var(--border); background: oklch(1 0 0 / 0.02); color: var(--muted-foreground);"
    >
      <span style="font-family: 'JetBrains Mono', monospace;">Press ⌘K or Ctrl+K to search</span>
      <kbd class="px-1.5 py-0.5 rounded text-[0.7rem]" style="background: var(--muted); border: 1px solid var(--border); font-family: 'JetBrains Mono', monospace;">⌘K</kbd>
    </button>
    <button
      onclick={handleLogout}
      class="px-3 py-2 rounded-[--radius] border text-sm cursor-pointer transition-all"
      style="border-color: var(--border); background: oklch(1 0 0 / 0.02); color: var(--muted-foreground); font-family: 'JetBrains Mono', monospace;"
    >
      Sign Out
    </button>
  </div>
  <AuthGuard>
    {@render children()}
  </AuthGuard>
</DashboardShell>

<Omnibar state={omnibar} />
