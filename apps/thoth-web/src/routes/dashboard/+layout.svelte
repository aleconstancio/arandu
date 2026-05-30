<script lang="ts">
  import { onMount, onDestroy } from 'svelte';
  import { page } from '$app/stores';
  import { goto } from '$app/navigation';
  import { DashboardShell, deriveOmnibarOptions, AuthGuard, createAuth, createOmnibar, Omnibar, RealtimeClient, handleSSEEvent, type RealtimeStatus, type RealtimeEvent } from '@thoth/ui';
  import { createAppI18n, useI18n } from '$lib/useI18n.svelte';

  const auth = createAuth();
  const appI18n = createAppI18n();
  const { t } = useI18n();

  let { children } = $props();

  let rtStatus = $state<RealtimeStatus>('disconnected');
  let rtClient = $state<RealtimeClient | undefined>(undefined);

  const API_URL = import.meta.env.VITE_API_URL || 'http://localhost:8000';

  onMount(() => {
    rtClient = new RealtimeClient({
      url: `${API_URL}/api/v1/realtime/stream`,
      getToken: () => auth.token,
      onEvent: (event: RealtimeEvent) => {
        handleSSEEvent(event.type);
      },
      reconnectDelay: 1000,
      maxReconnectDelay: 30000,
    });
    rtClient.connect();
  });

  $effect(() => {
    rtStatus = rtClient?.status ?? 'disconnected';
  });

  onDestroy(() => {
    rtClient?.disconnect();
  });

  let statusChipLabel = $derived(rtClient ? (
    rtClient.status === 'connected' ? 'CONECTADO' :
    rtClient.status === 'reconnecting' ? 'RECONECTANDO' :
    rtClient.status === 'degraded' ? 'DEGRADADO' :
    'DESCONECTADO'
  ) : 'CONECTANDO...');

  let statusChipVariant = $derived(rtClient ? (
    rtClient.status === 'connected' ? 'success' as const :
    rtClient.status === 'reconnecting' ? 'warning' as const :
    'destructive' as const
  ) : 'warning' as const);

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
  const omnibar = createOmnibar({ options: omnibarOptions });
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
  statusChipLabel={statusChipLabel}
  statusChipVariant={statusChipVariant}
  statusChipDot={true}
  statusChipAnimate={true}
>
  <div class="flex items-center justify-end gap-3 mb-4">
    <button
      onclick={() => omnibar.open()}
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
      {t("common.sair")}
    </button>
  </div>
  <AuthGuard>
    {@render children()}
  </AuthGuard>
</DashboardShell>

<Omnibar state={omnibar} />
