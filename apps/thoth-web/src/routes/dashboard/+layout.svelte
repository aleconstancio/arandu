<script lang="ts">
  import { page } from '$app/stores';
  import { goto } from '$app/navigation';
  import { DashboardShell, deriveOmnibarOptions, AuthGuard, createAuth } from '@thoth/ui';
  import Omnibar from '@thoth/ui/components/Omnibar.svelte';

  const auth = createAuth();

  let { children } = $props();
  let isOmnibarOpen = $state(false);

  function handleLogout() {
    auth.logout();
    goto('/');
  }

  const navigationGroups = [
    {
      label: 'Fluxo Operacional',
      items: [
        { title: 'Ingestão', to: '/dashboard/ingestion', description: 'Caixas de entrada e saúde de captura', icon: '📥' },
        { title: 'Contexto', to: '/dashboard/context', description: 'Dossiês e dependências locais', icon: '📁' },
        { title: 'Triagem', to: '/dashboard/triage', description: 'Correções e reenvio de prazos', icon: '🔍' },
        { title: 'Auditoria', to: '/dashboard/audit', description: 'Eventos e rastreabilidade', icon: '📜' },
      ],
    },
  ];

  const omnibarOptions = deriveOmnibarOptions(navigationGroups);
</script>

<DashboardShell
  appName="TALOS"
  appSubtitle="Controle"
  brandIcon="⚖️"
  navigation={navigationGroups}
  pathname={$page.url.pathname}
  scopeLabel="ESCOPO V1"
  scopeTitle="TJSP Cível de 1º Grau"
  scopeDescription="Revisão humana obrigatória ativa no agente."
  headerPrefix="PAINEL OPERACIONAL"
  statusChipLabel="REALTIME"
  statusChipVariant="success"
  statusChipDot={true}
  statusChipAnimate={true}
>
  <div class="flex items-center justify-end gap-3 mb-4">
    <button
      onclick={() => isOmnibarOpen = true}
      class="flex items-center gap-3 px-4 py-2 rounded-[--radius] border text-sm cursor-pointer transition-all"
      style="border-color: var(--border); background: oklch(1 0 0 / 0.02); color: var(--muted-foreground);"
      onmouseenter={(e) => { e.currentTarget.style.boxShadow = '0 0 15px oklch(from var(--primary) l 0.3 h / 0.15)'; }}
      onmouseleave={(e) => { e.currentTarget.style.boxShadow = 'none'; }}
    >
      <span class="mono">Press ⌘K or Ctrl+K to search</span>
      <kbd class="bg-muted border border-border px-1.5 py-0.5 rounded text-[0.7rem] font-mono">⌘K</kbd>
    </button>
    <button
      onclick={handleLogout}
      class="px-3 py-2 rounded-[--radius] border text-sm cursor-pointer transition-all mono"
      style="border-color: var(--border); background: oklch(1 0 0 / 0.02); color: var(--muted-foreground);"
    >
      Sair
    </button>
  </div>
  <AuthGuard>
    {@render children()}
  </AuthGuard>
</DashboardShell>

<Omnibar bind:isOpen={isOmnibarOpen} options={omnibarOptions} />
