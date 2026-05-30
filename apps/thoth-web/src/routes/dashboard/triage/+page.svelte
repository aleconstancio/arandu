<script lang="ts">
  import { onMount } from 'svelte';
  import { Card, Badge, PageLoading, EmptyState, DataTable, Tabs, TabsList, TabsTrigger, TabsContent } from '@thoth/ui';
  import { useTriageData } from '$lib/composables/useTriageData.svelte';

  const triageData = useTriageData();
  let activeTab = $state('events');

  onMount(() => triageData.load());

  let pendingItems = $derived(triageData.events.filter((e: any) => e.status === 'pending'));
  let correctionItems = $derived(triageData.auditLogs.filter((l: any) => l.action === 'correction' || l.action === 'retry' || l.action === 'reject'));
  let syncingDossiers = $derived(triageData.dossiers.filter((d: any) => d.status_sync === 'pending' || d.status_sync === 'error'));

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

  {#if triageData.loading}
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
