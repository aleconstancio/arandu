<script lang="ts">
  import { onMount } from 'svelte';
  import { Card, Badge, PageLoading, EmptyState, DataTable, createApiClient, createAuth, Tabs, TabsList, TabsTrigger, TabsContent } from '@thoth/ui';
  import { toast } from 'svelte-sonner';

  const auth = createAuth();
  const api = createApiClient({
    baseUrl: import.meta.env.VITE_API_URL || 'http://localhost:8000',
    getToken: () => auth.token,
  });

  let events = $state<any[]>([]);
  let dossiers = $state<any[]>([]);
  let auditLogs = $state<any[]>([]);
  let loading = $state(true);
  let activeTab = $state('events');

  async function loadData() {
    loading = true;
    try {
      const [eventData, dossierData, auditData] = await Promise.all([
        api.get<{ events: any[] }>('/api/events').catch(() => ({ events: [] })),
        api.get<{ dossiers: any[] }>('/api/dossiers').catch(() => ({ dossiers: [] })),
        api.get<{ logs: any[] }>('/api/audit/logs').catch(() => ({ logs: [] })),
      ]);
      events = eventData.events;
      dossiers = dossierData.dossiers;
      auditLogs = auditData.logs;
    } catch (err) {
      toast.error('Erro ao carregar dados de triagem.');
    } finally {
      loading = false;
    }
  }

  onMount(loadData);

  let pendingItems = $derived(events.filter(e => e.status === 'pending'));
  let correctionItems = $derived(auditLogs.filter(l => l.action === 'correction' || l.action === 'retry' || l.action === 'reject'));
  let syncingDossiers = $derived(dossiers.filter(d => d.status_sync === 'pending' || d.status_sync === 'error'));

  let eventColumns = [
    { key: 'assunto', label: 'Assunto' },
    { key: 'remetente', label: 'Remetente' },
    { key: 'recebido_em', label: 'Recebido em', render: (v: string) => new Date(v).toLocaleDateString('pt-BR') },
    { key: 'confianca', label: 'Confiança', render: (v: number) => `${v}%` },
    { key: 'status', label: 'Status' },
  ];

  let dossierColumns = [
    { key: 'processo_id', label: 'Processo' },
    { key: 'status_contexto', label: 'Status Contexto' },
    { key: 'status_sync', label: 'Sync' },
    { key: 'modo_sincronizacao', label: 'Modo' },
  ];

  let auditColumns = [
    { key: 'action', label: 'Ação' },
    { key: 'processo', label: 'Processo' },
    { key: 'detail', label: 'Detalhe' },
    { key: 'operator', label: 'Operador' },
    { key: 'timestamp', label: 'Data', render: (v: string) => new Date(v).toLocaleDateString('pt-BR') },
  ];
</script>

<div class="triage-page">
  <Card variant="glass" class="triage-header">
    <div class="header-left">
      <div class="header-icon">🔍</div>
      <div>
        <h2 class="header-title">Painel de Triagem</h2>
        <p class="header-desc">Correções, reenvio e monitoramento de prazos processuais</p>
      </div>
    </div>
    <div class="header-stats">
      <div class="stat">
        <span class="stat-value">{pendingItems.length}</span>
        <span class="stat-label">Pendentes</span>
      </div>
      <div class="stat">
        <span class="stat-value">{syncingDossiers.length}</span>
        <span class="stat-label">Dossiês com erro</span>
      </div>
      <div class="stat">
        <span class="stat-value">{correctionItems.length}</span>
        <span class="stat-label">Correções recentes</span>
      </div>
    </div>
  </Card>

  {#if loading}
    <PageLoading type="table" rows={8} />
  {:else}
    <Tabs value={activeTab} onValueChange={(v: string) => activeTab = v}>
      <TabsList>
        <TabsTrigger value="events">
          Eventos Pendentes
          {#if pendingItems.length > 0}<Badge variant="warning">{pendingItems.length}</Badge>{/if}
        </TabsTrigger>
        <TabsTrigger value="dossiers">
          Dossiês com Problemas
          {#if syncingDossiers.length > 0}<Badge variant="destructive">{syncingDossiers.length}</Badge>{/if}
        </TabsTrigger>
        <TabsTrigger value="audit">
          Histórico de Correções
        </TabsTrigger>
      </TabsList>

      <TabsContent value="events">
        <Card variant="glass">
          {#if pendingItems.length === 0}
            <EmptyState icon="✅" title="Nenhum evento pendente" description="Todos os eventos foram processados e promovidos." />
          {:else}
            <DataTable data={pendingItems} columns={eventColumns} />
          {/if}
        </Card>
      </TabsContent>

      <TabsContent value="dossiers">
        <Card variant="glass">
          {#if syncingDossiers.length === 0}
            <EmptyState icon="📁" title="Dossiês saudáveis" description="Todos os dossiês estão sincronizados corretamente." />
          {:else}
            <DataTable data={syncingDossiers} columns={dossierColumns} />
          {/if}
        </Card>
      </TabsContent>

      <TabsContent value="audit">
        <Card variant="glass">
          {#if correctionItems.length === 0}
            <EmptyState icon="📜" title="Nenhuma correção recente" description="O histórico de correções aparecerá aqui." />
          {:else}
            <DataTable data={correctionItems} columns={auditColumns} />
          {/if}
        </Card>
      </TabsContent>
    </Tabs>
  {/if}
</div>

<style>
  .triage-page {
    display: flex;
    flex-direction: column;
    gap: 1.5rem;
    height: 100%;
  }

  .triage-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
    padding: 1.5rem 2rem !important;
  }

  .header-left {
    display: flex;
    align-items: center;
    gap: 1.25rem;
  }

  .header-icon {
    font-size: 2.25rem;
  }

  .header-title {
    font-size: 1.15rem;
    font-weight: 600;
    margin: 0;
    color: var(--foreground);
  }

  .header-desc {
    font-size: 0.85rem;
    color: var(--muted-foreground);
    margin: 0.15rem 0 0 0;
  }

  .header-stats {
    display: flex;
    gap: 1.5rem;
  }

  .stat {
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 0.25rem;
  }

  .stat-value {
    font-size: 1.5rem;
    font-weight: 700;
    color: var(--foreground);
  }

  .stat-label {
    font-size: 0.65rem;
    color: var(--muted-foreground);
    text-transform: uppercase;
    letter-spacing: 0.05em;
  }
</style>
