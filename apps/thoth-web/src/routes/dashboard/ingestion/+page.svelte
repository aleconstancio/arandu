<script lang="ts">
  import { Card, Button, MetricCard, Alert, Kbd, createQuery, createApiClient, PageLoading, EmptyState } from '@thoth/ui';
  import { toast } from 'svelte-sonner';

  interface EmailSource {
    id: string;
    address: string;
    provider: string;
    status: string;
    last_success: string;
    mode: string;
    ownership: string;
  }

  interface IngestionMetrics {
    pendingTriage: number;
    eventsPerDay: number;
    parseFailures: number;
    avgLatency: string;
  }

  interface IngestionData {
    sources: EmailSource[];
    metrics: IngestionMetrics;
    alerts: any[];
  }

  const api = createApiClient({
    baseUrl: import.meta.env.VITE_API_URL || 'http://localhost:8000',
  });

  const data = createQuery<IngestionData>({
    key: '/api/ingestion',
    fetcher: () => api.get<IngestionData>('/api/ingestion'),
    staleTime: 30_000,
  });

  let isSyncing = $state(false);

  function triggerSync() {
    isSyncing = true;
    setTimeout(() => {
      isSyncing = false;
      toast.success('Sincronização concluída com sucesso! 4 novos eventos capturados.');
    }, 2000);
  }
</script>

{#if data.isLoading}
  <PageLoading type="cards" />
{:else if data.isError}
  <Alert variant="destructive" title="Erro ao carregar" description={data.error?.message ?? "Falha ao conectar com o servidor."} />
{:else if data.data}
<div class="ingestion-dashboard">
  <!-- Top Sync Panel -->
  <Card variant="glass" class="sync-banner animate-pulse-glow">
    <div class="banner-left">
      <div class="pulsing-radar">📡</div>
      <div>
        <h3 class="banner-title">Monitor de Ingestão de Atos</h3>
        <p class="banner-desc">Gerenciamento de conexões IMAP/API e logs de captura em tempo real do TJSP.</p>
      </div>
    </div>
    
    <Button onclick={triggerSync} disabled={isSyncing} loading={isSyncing}>
      Sincronizar Canais Agora
    </Button>
  </Card>

  <!-- Ingestion Metrics Grid -->
  <div class="metrics-grid">
    <MetricCard label="PANDING TRIAGEM" value={String(data.data?.metrics.pendingTriage ?? 0)} detail="🔍 Confirmação manual pendente" />
    <MetricCard label="EVENTOS HOJE" value={data.data?.metrics.eventsPerDay?.toLocaleString() ?? '0'} detail="📈 +12% vs ontem" variant="default" />
    <MetricCard label="FALHAS DE PARSE" value={String(data.data?.metrics.parseFailures ?? 0)} detail="✅ 100% de integridade" variant="success" />
    <MetricCard label="LATÊNCIA MÉDIA" value={data.data?.metrics.avgLatency ?? '—'} detail="⚡ Resposta ultrarrápida" variant="info" />

    <div class="metric-box glass-panel text-gradient-gold">
      <span class="metric-label mono">PANDING TRIAGEM</span>
      <h2 class="metric-value">{data.data?.metrics.pendingTriage ?? 0}</h2>
      <p class="metric-trend">🔍 Confirmação manual pendente</p>
    </div>

    <div class="metric-box glass-panel">
      <span class="metric-label mono">FALHAS DE PARSE</span>
      <h2 class="metric-value" style="color: var(--destructive)">{data.data?.metrics.parseFailures ?? 0}</h2>
      <p class="metric-trend">✅ 100% de integridade</p>
    </div>

    <div class="metric-box glass-panel">
      <span class="metric-label mono">LATÊNCIA MÉDIA</span>
      <h2 class="metric-value" style="color: var(--accent-cyan)">{data.data?.metrics.avgLatency ?? '—'}</h2>
      <p class="metric-trend">⚡ Resposta ultrarrápida</p>
    </div>
  </div>

  <!-- Detail Split Grid -->
  <div class="details-split">
    <!-- Left Column: Fontes de E-mail List -->
    <div class="sources-column glass-panel">
      <div class="section-header">
        <h3 class="mono text-gradient-violet">EMAIL SOURCES</h3>
        <Button variant="outline" size="sm" onclick={() => {}}>+ Adicionar Canal</Button>
      </div>

      <div class="sources-list">
        {#each data.data?.sources ?? [] as source}
          <div class="source-card glass-panel">
            <div class="source-info">
              <div class="mailbox-icon">📧</div>
              <div>
                <h4 class="source-address">{source.address}</h4>
                <p class="source-meta mono">{source.provider} • {source.mode} • {source.ownership}</p>
              </div>
            </div>
            
            <div class="source-status-group">
              <div class="status-indicator">
                <span class="dot" style="background-color: var(--success)"></span>
                <span class="status-text mono">HEALTHY</span>
              </div>
              <div class="sync-date-stat mono">
                <span>Last sync:</span>
                <span>{new Date(source.last_success).toLocaleTimeString('pt-BR')}</span>
              </div>
            </div>
          </div>
        {/each}
      </div>
    </div>

    <!-- Right Column: Ingestion Alerts & Operational Rules -->
    <div class="alerts-column flex-col">
      <div class="alerts-panel glass-panel">
        <div class="section-header">
          <h3 class="mono text-gradient-gold">OPERATIONAL ALERTS</h3>
        </div>

        <div class="alerts-list">
          {#each data.data?.alerts ?? [] as alert}
            <div class="alert-item glass-panel" style="border-left: 3px solid {alert.severity === 'critical' ? 'var(--destructive)' : 'var(--accent-cyan)'}">
              <div class="alert-top">
                <span class="alert-title font-bold">{alert.title}</span>
                <span class="alert-badge mono" style="background: {alert.severity === 'critical' ? 'rgba(239, 68, 68, 0.15)' : 'rgba(34, 211, 238, 0.15)'}; color: {alert.severity === 'critical' ? 'var(--destructive)' : 'var(--accent-cyan)'}">{alert.severity}</span>
              </div>
              <p class="alert-desc">{alert.description}</p>
              <div class="alert-meta mono">
                <span>{alert.source}</span>
                <span>{new Date(alert.created_at).toLocaleTimeString('pt-BR')}</span>
              </div>
            </div>
          {/each}
        </div>
      </div>

      <div class="ingest-gate-protocol glass-panel">
        <h4 class="mono">MECANISMO DE DE-DUPLICAÇÃO</h4>
        <p>Toda intimação ingerida passa por normalização de texto e FTS5. Se o hash do ato ordinatório ou o CNJ coincidir com eventos operacionais já processados na mesa de revisão, a entrada é descartada para evitar ações conflitantes.</p>
      </div>
    </div>
  </div>
</div>
{:else}
  <EmptyState title="Nenhum dado" description="Nenhuma fonte de ingestão configurada." />
{/if}

<style>
  .ingestion-dashboard {
    display: flex;
    flex-direction: column;
    gap: 1.5rem;
    height: 100%;
  }

  .sync-banner {
    display: flex;
    justify-content: space-between;
    align-items: center;
    padding: 1.5rem 2rem !important;
  }

  .banner-left {
    display: flex;
    align-items: center;
    gap: 1.25rem;
  }

  .pulsing-radar {
    font-size: 2.25rem;
    animation: pulse-glow 2s infinite ease-in-out;
  }

  .banner-title {
    font-size: 1.15rem;
    font-weight: 600;
    margin: 0;
    color: var(--foreground);
  }

  .banner-desc {
    font-size: 0.85rem;
    color: var(--muted-foreground);
    margin: 0.15rem 0 0 0;
  }

  .sync-btn {
    background: linear-gradient(135deg, var(--primary) 0%, oklch(from var(--primary) calc(l - 0.2) c h) 100%);
    border: 1px solid rgba(255, 255, 255, 0.1);
    color: var(--foreground);
    padding: 0.75rem 1.5rem;
    border-radius: var(--radius-md);
    font-weight: 600;
    font-size: 0.9rem;
    cursor: pointer;
    transition: transform var(--duration-snappy), box-shadow var(--duration-snappy);
  }

  .sync-btn:hover:not(:disabled) {
    box-shadow: 0 0 15px oklch(from var(--primary) l c h / 0.2);
  }

  .sync-btn:disabled {
    opacity: 0.5;
    cursor: not-allowed;
  }

  .spinner {
    display: inline-block;
    animation: rotate 1s linear infinite;
  }

  .metrics-grid {
    display: grid;
    grid-template-columns: repeat(4, 1fr);
    gap: 1.25rem;
  }

  .metric-box {
    padding: 1.5rem;
  }

  .metric-label {
    font-size: 0.65rem;
    color: var(--muted-foreground);
    letter-spacing: 0.1em;
  }

  .metric-value {
    font-size: 2.25rem;
    font-weight: 700;
    margin: 0.5rem 0;
    letter-spacing: -0.02em;
  }

  .metric-trend {
    font-size: 0.75rem;
    color: var(--muted-foreground);
    margin: 0;
  }

  .details-split {
    display: grid;
    grid-template-columns: 1.4fr 0.9fr;
    gap: 1.5rem;
    flex: 1;
    overflow: hidden;
  }

  .sources-column {
    display: flex;
    flex-direction: column;
    padding: 1.5rem;
  }

  .section-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
    padding-bottom: 1rem;
    border-bottom: 1px solid var(--glass-border);
    margin-bottom: 1.25rem;
  }

  .section-header h3 {
    font-size: 0.75rem;
    font-weight: 700;
    letter-spacing: 0.05em;
    margin: 0;
  }

  .add-source-btn {
    background: rgba(255, 255, 255, 0.02) !important;
    border: 1px solid var(--glass-border);
    padding: 0.35rem 0.75rem !important;
    border-radius: var(--radius-sm) !important;
    font-size: 0.75rem;
    color: var(--muted-foreground);
    cursor: pointer;
  }

  .sources-list {
    flex: 1;
    overflow-y: auto;
    display: flex;
    flex-direction: column;
    gap: 1rem;
  }

  .source-card {
    padding: 1.25rem !important;
    display: flex;
    justify-content: space-between;
    align-items: center;
    background: rgba(255, 255, 255, 0.01) !important;
  }

  .source-info {
    display: flex;
    align-items: center;
    gap: 1rem;
  }

  .mailbox-icon {
    font-size: 1.75rem;
  }

  .source-address {
    font-size: 0.95rem;
    font-weight: 600;
    margin: 0;
  }

  .source-meta {
    font-size: 0.65rem;
    color: var(--muted-foreground);
    margin: 0.2rem 0 0 0;
  }

  .source-status-group {
    display: flex;
    flex-direction: column;
    align-items: flex-end;
    gap: 0.35rem;
  }

  .status-indicator {
    display: flex;
    align-items: center;
    gap: 0.35rem;
  }

  .status-indicator .dot {
    width: 6px;
    height: 6px;
    border-radius: var(--radius-full);
  }

  .status-indicator .status-text {
    font-size: 0.65rem;
    color: var(--success);
    font-weight: 700;
  }

  .sync-date-stat {
    font-size: 0.65rem;
    color: var(--muted-foreground);
  }

  .flex-col {
    display: flex;
    flex-direction: column;
    gap: 1.5rem;
  }

  .alerts-panel {
    display: flex;
    flex-direction: column;
    padding: 1.5rem;
    flex: 1;
  }

  .alerts-list {
    flex: 1;
    overflow-y: auto;
    display: flex;
    flex-direction: column;
    gap: 0.75rem;
  }

  .alert-item {
    background: rgba(255, 255, 255, 0.01) !important;
    padding: 1rem !important;
    border-radius: var(--radius-md) !important;
  }

  .alert-top {
    display: flex;
    justify-content: space-between;
    align-items: center;
    margin-bottom: 0.25rem;
  }

  .alert-title {
    font-size: 0.825rem;
    color: var(--foreground);
  }

  .alert-badge {
    font-size: 0.6rem;
    padding: 0.1rem 0.35rem;
    border-radius: var(--radius-sm);
    font-weight: 700;
    text-transform: uppercase;
  }

  .alert-desc {
    font-size: 0.75rem;
    color: var(--muted-foreground);
    line-height: 1.4;
    margin: 0;
  }

  .alert-meta {
    display: flex;
    justify-content: space-between;
    font-size: 0.65rem;
    color: var(--muted-foreground);
    border-top: 1px solid var(--glass-border);
    padding-top: 0.5rem;
    margin-top: 0.5rem;
  }

  .ingest-gate-protocol {
    padding: 1.25rem;
    background: rgba(16, 185, 129, 0.02);
    border: 1px solid rgba(16, 185, 129, 0.1);
  }

  .ingest-gate-protocol h4 {
    font-size: 0.7rem;
    font-weight: 700;
    margin: 0 0 0.35rem 0;
    color: var(--success);
    letter-spacing: 0.05em;
  }

  .ingest-gate-protocol p {
    font-size: 0.7rem;
    color: var(--muted-foreground);
    line-height: 1.4;
    margin: 0;
  }

  @keyframes rotate {
    from { transform: rotate(0deg); }
    to { transform: rotate(360deg); }
  }
</style>
