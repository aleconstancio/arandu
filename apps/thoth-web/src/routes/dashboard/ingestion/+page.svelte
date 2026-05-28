<script lang="ts">
  import { GlassCard } from '@thoth/ui';

  // Mock data representing ingestion mailboxes and sync statistics
  let sources = $state([
    {
      id: 'src-1',
      address: 'operator@talos.network',
      provider: 'Microsoft 365',
      status: 'healthy',
      last_success: '2026-05-19T19:00:00Z',
      mode: 'Sync Inbox',
      ownership: 'Exclusive API'
    },
    {
      id: 'src-2',
      address: 'tjsp-triage-mailbox@empresa.com.br',
      provider: 'Google Workspace',
      status: 'healthy',
      last_success: '2026-05-19T18:45:00Z',
      mode: 'Sync Inbox',
      ownership: 'Overlapped Ingest'
    }
  ]);

  let alerts = $state([
    {
      id: 'alt-1',
      severity: 'critical',
      title: 'Token de Autenticação Expirando',
      description: 'A API do Google Workspace para a caixa secundária expira em 2 dias. Ação necessária.',
      source: 'src-2',
      created_at: '2026-05-19T15:20:00Z'
    },
    {
      id: 'alt-2',
      severity: 'info',
      title: 'Volume Elevado Detectado',
      description: 'O TJSP Cível Central emitiu 45 novas intimações automáticas na última hora.',
      source: 'Global Ingest',
      created_at: '2026-05-19T19:10:00Z'
    }
  ]);

  let isSyncing = $state(false);

  function triggerSync() {
    isSyncing = true;
    setTimeout(() => {
      isSyncing = false;
      alert('Sincronização concluída com sucesso! 4 novos eventos capturados.');
    }, 2000);
  }
</script>

<div class="ingestion-dashboard">
  <!-- Top Sync Panel -->
  <GlassCard class="sync-banner animate-pulse-glow">
    <div class="banner-left">
      <div class="pulsing-radar">📡</div>
      <div>
        <h3 class="banner-title">Monitor de Ingestão de Atos</h3>
        <p class="banner-desc">Gerenciamento de conexões IMAP/API e logs de captura em tempo real do TJSP.</p>
      </div>
    </div>
    
    <button 
      class="sync-btn glass-interactive" 
      onclick={triggerSync}
      disabled={isSyncing}
    >
      {#if isSyncing}
        <span class="spinner">⏳</span> Sincronizando...
      {:else}
        🔄 Sincronizar Canais Agora
      {/if}
    </button>
  </GlassCard>

  <!-- Ingestion Metrics Grid -->
  <div class="metrics-grid">
    <div class="metric-box glass-panel text-gradient-violet">
      <span class="metric-label mono">EVENTOS PROCESSADOS</span>
      <h2 class="metric-value">4.520</h2>
      <p class="metric-trend">📈 +12% esta semana</p>
    </div>

    <div class="metric-box glass-panel text-gradient-gold">
      <span class="metric-label mono">PANDING TRIAGEM</span>
      <h2 class="metric-value">{sources.length + 1}</h2>
      <p class="metric-trend">🔍 Confirmação manual pendente</p>
    </div>

    <div class="metric-box glass-panel">
      <span class="metric-label mono">FALHAS DE PARSE</span>
      <h2 class="metric-value" style="color: var(--state-danger)">0</h2>
      <p class="metric-trend">✅ 100% de integridade</p>
    </div>

    <div class="metric-box glass-panel">
      <span class="metric-label mono">LATÊNCIA MÉDIA</span>
      <h2 class="metric-value" style="color: var(--accent-cyan)">8s</h2>
      <p class="metric-trend">⚡ Resposta ultrarrápida</p>
    </div>
  </div>

  <!-- Detail Split Grid -->
  <div class="details-split">
    <!-- Left Column: Fontes de E-mail List -->
    <div class="sources-column glass-panel">
      <div class="section-header">
        <h3 class="mono text-gradient-violet">EMAIL SOURCES</h3>
        <button class="add-source-btn glass-panel glass-interactive">+ Adicionar Canal</button>
      </div>

      <div class="sources-list">
        {#each sources as source}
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
                <span class="dot" style="background-color: var(--state-success)"></span>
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
          {#each alerts as alert}
            <div class="alert-item glass-panel" style="border-left: 3px solid {alert.severity === 'critical' ? 'var(--state-danger)' : 'var(--accent-cyan)'}">
              <div class="alert-top">
                <span class="alert-title font-bold">{alert.title}</span>
                <span class="alert-badge mono" style="background: {alert.severity === 'critical' ? 'rgba(239, 68, 68, 0.15)' : 'rgba(34, 211, 238, 0.15)'}; color: {alert.severity === 'critical' ? 'var(--state-danger)' : 'var(--accent-cyan)'}">{alert.severity}</span>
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
    color: var(--text-primary);
  }

  .banner-desc {
    font-size: 0.85rem;
    color: var(--text-secondary);
    margin: 0.15rem 0 0 0;
  }

  .sync-btn {
    background: linear-gradient(135deg, var(--accent-violet) 0%, hsla(263, 70%, 40%, 0.8) 100%);
    border: 1px solid rgba(255, 255, 255, 0.1);
    color: var(--text-primary);
    padding: 0.75rem 1.5rem;
    border-radius: var(--radius-md);
    font-weight: 600;
    font-size: 0.9rem;
    cursor: pointer;
    transition: transform var(--transition-fast), box-shadow var(--transition-fast);
  }

  .sync-btn:hover:not(:disabled) {
    box-shadow: 0 0 15px var(--accent-violet-glow);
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
    color: var(--text-muted);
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
    color: var(--text-secondary);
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
    color: var(--text-secondary);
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
    color: var(--text-secondary);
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
    color: var(--state-success);
    font-weight: 700;
  }

  .sync-date-stat {
    font-size: 0.65rem;
    color: var(--text-muted);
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
    color: var(--text-primary);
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
    color: var(--text-secondary);
    line-height: 1.4;
    margin: 0;
  }

  .alert-meta {
    display: flex;
    justify-content: space-between;
    font-size: 0.65rem;
    color: var(--text-muted);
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
    color: var(--state-success);
    letter-spacing: 0.05em;
  }

  .ingest-gate-protocol p {
    font-size: 0.7rem;
    color: var(--text-secondary);
    line-height: 1.4;
    margin: 0;
  }

  @keyframes rotate {
    from { transform: rotate(0deg); }
    to { transform: rotate(360deg); }
  }
</style>
