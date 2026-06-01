<script lang="ts">
  import { Card, PageLoading, EmptyState, Alert } from '@thoth/bindrunes';
  import { useAuthenticatedQuery } from '$lib/composables/useApi.svelte';
  import type { Dossier } from '$lib/types';

  const dossiers = useAuthenticatedQuery<Dossier[]>({
    key: '/api/dossiers',
    fetcher: (api) => api.get<Dossier[]>('/api/dossiers'),
    staleTime: 30_000,
  });
</script>

<div class="context-dashboard">
  {#if dossiers.isLoading}
    <PageLoading type="cards" rows={3} />
  {:else if dossiers.isError}
    <Alert variant="destructive" title="Erro ao carregar dossiês" description={dossiers.error?.message} />
  {:else if dossiers.isSuccess && dossiers.data?.length === 0}
    <EmptyState title="Nenhum dossiê encontrado" description="Não há dossiês processuais disponíveis no momento." />
  {:else}
    <!-- Header Info Banner -->
  <Card variant="glass" class="context-banner animate-pulse-glow">
    <div class="banner-left">
      <div class="pulsing-brain">🧠</div>
      <div>
        <h3 class="banner-title">Painel de Contexto Cogitum</h3>
        <p class="banner-desc">Suficiência de dossiês processuais, indexação FTS5 de PDFs e dependências do agente local.</p>
      </div>
    </div>
    
    <div class="status-shield glass-panel">
      🛡️ LOCAL-FIRST VERIFICATION ACTIVE
    </div>
  </Card>

  <!-- Metric Panels -->
  <div class="metrics-grid">
    <div class="metric-box glass-panel text-gradient-violet">
      <span class="metric-label mono">DOSSIÊS SUFICIENTES</span>
      <h2 class="metric-value">12</h2>
      <p class="metric-trend">📂 Dossiês com contexto completo</p>
    </div>

    <div class="metric-box glass-panel text-gradient-gold">
      <span class="metric-label mono">CONTEXTO INSUFICIENTE</span>
      <h2 class="metric-value">1</h2>
      <p class="metric-trend">⚠️ Falta petição ou procuração</p>
    </div>

    <div class="metric-box glass-panel">
      <span class="metric-label mono">CONFLITOS DE ARQUIVO</span>
      <h2 class="metric-value" style="color: var(--destructive)">1</h2>
      <p class="metric-trend">🚨 Conflito no OneDrive/Obsidian</p>
    </div>

    <div class="metric-box glass-panel">
      <span class="metric-label mono">DISPOSITIVOS ATIVOS</span>
      <h2 class="metric-value" style="color: var(--accent-cyan)">2/2</h2>
      <p class="metric-trend">💻 Nós de processamento saudáveis</p>
    </div>
  </div>

  <!-- Main Grid Layout -->
  <div class="details-split">
    <!-- Left Column: Dossier Cards -->
    <div class="dossiers-column">
      <div class="section-header">
        <h3 class="mono text-gradient-violet">ACTIVE PROCESS DOSSIERS</h3>
      </div>

      <div class="dossiers-list">
        {#each dossiers.data as dossie}
          <div class="dossier-card glass-panel" style="border-top: 2px solid {dossie.status_contexto === 'sufficient' ? 'var(--success)' : 'var(--accent-gold)'}">
            <div class="dossier-header">
              <div>
                <span class="dossier-id mono">{dossie.id}</span>
                <h4 class="dossier-process font-bold">{dossie.processo_id}</h4>
                <p class="dossier-meta mono">Sync Mode: {dossie.modo_sincronizacao} • Origin: {dossie.origem}</p>
              </div>
              <div class="pills-group">
                <span class="pill mono" style="background: {dossie.status_contexto === 'sufficient' ? 'rgba(16, 185, 129, 0.15)' : 'rgba(245, 158, 11, 0.15)'}; color: {dossie.status_contexto === 'sufficient' ? 'var(--success)' : 'var(--accent-gold)'}">
                  {dossie.status_contexto === 'sufficient' ? 'Sufficient' : 'Insufficient Context'}
                </span>
                <span class="pill mono" style="background: {dossie.status_sync === 'synced' ? 'rgba(16, 185, 129, 0.15)' : 'rgba(239, 68, 68, 0.15)'}; color: {dossie.status_sync === 'synced' ? 'var(--success)' : 'var(--destructive)'}">
                  {dossie.status_sync === 'synced' ? 'Synced' : 'Conflict'}
                </span>
              </div>
            </div>

            <!-- Nested Artifacts and Device Details -->
            <div class="dossier-details-grid">
              <!-- Recent Artifacts -->
              <div class="artifacts-box glass-panel">
                <div class="box-title mono">RECENT ARTEFACTS</div>
                <div class="artifacts-list">
                  {#each dossie.recent_artifacts as art}
                    <div class="artifact-item glass-panel">
                      <div>
                        <span class="art-name">{art.nome}</span>
                        <span class="art-cat mono">{art.categoria}</span>
                      </div>
                      <span class="art-status mono" style="color: {art.status === 'synced' ? 'var(--success)' : art.status === 'conflict' ? 'var(--destructive)' : 'var(--accent-gold)'}">{art.status}</span>
                    </div>
                  {/each}
                </div>
              </div>

              <!-- Device Status -->
              <div class="device-box glass-panel">
                <div class="box-title mono">PRIMARY NODE CONFIG</div>
                <div class="device-details font-sans">
                  <div class="detail-row"><span class="mono">NODE:</span> <span>{dossie.device.nome}</span></div>
                  <div class="detail-row"><span class="mono">LAST SYNC:</span> <span>{new Date(dossie.device.last_sync).toLocaleString('pt-BR')}</span></div>
                  <div class="detail-row"><span class="mono">HEARTBEAT:</span> <span>{new Date(dossie.device.heartbeat).toLocaleTimeString('pt-BR')}</span></div>
                  {#if dossie.device.failure}
                    <div class="device-error-box font-bold mono">
                      ⚠️ ERROR: {dossie.device.failure}
                    </div>
                  {:else}
                    <div class="device-success-box font-bold mono">
                      ✅ NODE OPERATING IN CRITICAL STRICT MODE
                    </div>
                  {/if}
                </div>
              </div>
            </div>
          </div>
        {/each}
      </div>
    </div>

    <!-- Right Column: Cogitum System Rules -->
    <div class="protocol-column flex-col">
      <div class="rules-panel glass-panel">
        <div class="section-header">
          <h3 class="mono text-gradient-gold">COGITUM LAWS</h3>
        </div>

        <div class="laws-list text-sm leading-relaxed text-secondary">
          <div class="law-item glass-panel">
            <span class="law-num mono">LAW I</span>
            <p class="law-text">Nenhuma decisão ou prazo de tribunal cível pode ser gerado sem que a petição inicial e a intimação correspondente estejam indexadas com FTS5 no banco SQLite local.</p>
          </div>

          <div class="law-item glass-panel">
            <span class="law-num mono">LAW II</span>
            <p class="law-text">Se houver conflito de sincronização local de arquivos, o motor Vico entrará em estado de quarentena cível (degrade), bloqueando atualizações automáticas na mesa de triagem até a resolução.</p>
          </div>
        </div>
      </div>

      <div class="protocol-box glass-panel">
        <h4 class="mono">MEMÓRIA MENTE MECÂNICA</h4>
        <p>A sincronização com o cofre Obsidian Mente Mecânica é bidirecional. Mudanças na pasta `/dossies` do cofre re-mapeiam instantaneamente o grimoire relacional no banco SQLite local.</p>
      </div>
    </div>
  </div>
  {/if}
</div>

<style>
  .context-dashboard {
    display: flex;
    flex-direction: column;
    gap: 1.5rem;
    height: 100%;
  }

  .context-banner {
    display: flex;
    justify-content: space-between;
    align-items: center;
    padding: 1.5rem 2rem !important;
    background: radial-gradient(circle at 10% 10%, oklch(from var(--primary) l c h / 0.05), transparent 75%), var(--glass-surface) !important;
  }

  .banner-left {
    display: flex;
    align-items: center;
    gap: 1.25rem;
  }

  .pulsing-brain {
    font-size: 2.25rem;
    filter: drop-shadow(0 0 10px oklch(from var(--primary) l c h / 0.35));
    animation: brain-pulse 4s ease-in-out infinite;
  }

  @keyframes brain-pulse {
    0%, 100% { transform: translateY(0) scale(1); filter: drop-shadow(0 0 10px oklch(from var(--primary) l c h / 0.25)); }
    50% { transform: translateY(-6px) scale(1.04); filter: drop-shadow(0 0 18px oklch(from var(--primary) l c h / 0.45)); }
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

  .status-shield {
    background: rgba(255, 255, 255, 0.005) !important;
    border: 1px solid var(--border) !important;
    padding: 0.5rem 1rem !important;
    border-radius: var(--radius-sm) !important;
    font-size: 0.72rem;
    color: var(--accent-gold);
    font-weight: 700;
    letter-spacing: 0.08em;
    box-shadow: 0 0 8px oklch(from var(--accent-gold) l c h / 0.12);
  }

  .metrics-grid {
    display: grid;
    grid-template-columns: repeat(4, 1fr);
    gap: 1.25rem;
  }

  .metric-box {
    padding: 1.5rem;
    background: rgba(255, 255, 255, 0.005) !important;
    transition: 
      border-color var(--duration-fluid, 250ms), 
      box-shadow var(--duration-fluid, 250ms), 
      transform var(--duration-fluid, 250ms) !important;
  }
  .metric-box:hover {
    transform: translateY(-2px);
    box-shadow: 
      0 12px 22px -8px oklch(from var(--primary) l c h / 0.08),
      0 0 12px -3px oklch(from var(--primary) l c h / 0.04) !important;
    border-color: oklch(from var(--primary) l c h / 0.18) !important;
  }

  .metric-label {
    font-size: 0.62rem;
    color: var(--muted-foreground);
    letter-spacing: 0.08em;
  }

  .metric-value {
    font-size: 2.25rem;
    font-weight: 700;
    margin: 0.5rem 0;
    letter-spacing: -0.02em;
  }

  .metric-trend {
    font-size: 0.72rem;
    color: var(--muted-foreground);
    margin: 0;
  }

  .details-split {
    display: grid;
    grid-template-columns: 1.45fr 0.85fr;
    gap: 1.5rem;
    flex: 1;
    overflow: hidden;
  }

  .dossiers-column {
    display: flex;
    flex-direction: column;
    overflow: hidden;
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
    font-size: 0.72rem;
    font-weight: 700;
    letter-spacing: 0.08em;
    margin: 0;
  }

  .dossiers-list {
    flex: 1;
    overflow-y: auto;
    display: flex;
    flex-direction: column;
    gap: 1.5rem;
    padding-right: 0.25rem;
  }

  .dossier-card {
    padding: 1.5rem !important;
    background: rgba(255, 255, 255, 0.005) !important;
    transition: 
      border-color var(--duration-fluid, 250ms), 
      box-shadow var(--duration-fluid, 250ms), 
      transform var(--duration-fluid, 250ms) !important;
  }
  .dossier-card:hover {
    transform: translateY(-2px);
    box-shadow: 
      0 12px 24px -10px oklch(from var(--primary) l c h / 0.1),
      0 0 12px -3px oklch(from var(--primary) l c h / 0.04) !important;
  }

  .dossier-header {
    display: flex;
    justify-content: space-between;
    align-items: flex-start;
    padding-bottom: 1rem;
    border-bottom: 1px solid var(--glass-border);
    margin-bottom: 1.25rem;
  }

  .dossier-id {
    font-size: 0.65rem;
    color: var(--muted-foreground);
    letter-spacing: 0.08em;
  }

  .dossier-process {
    font-size: 1.1rem;
    margin: 0.25rem 0;
    color: var(--foreground);
    letter-spacing: 0.01em;
  }

  .dossier-meta {
    font-size: 0.7rem;
    color: var(--muted-foreground);
    margin: 0;
    letter-spacing: 0.02em;
  }

  .pills-group {
    display: flex;
    gap: 0.5rem;
  }

  .pill {
    font-size: 0.62rem;
    padding: 0.15rem 0.5rem;
    border-radius: var(--radius-full);
    font-weight: 700;
    text-transform: uppercase;
    letter-spacing: 0.08em;
    box-shadow: 0 0 8px oklch(from currentColor l c h / 0.12);
  }

  .dossier-details-grid {
    display: grid;
    grid-template-columns: 1.15fr 0.85fr;
    gap: 1.25rem;
  }

  .box-title {
    font-size: 0.62rem;
    color: var(--muted-foreground);
    letter-spacing: 0.08em;
    margin-bottom: 0.75rem;
    font-weight: 700;
  }

  .artifacts-box, .device-box {
    padding: 1rem !important;
    background: rgba(255, 255, 255, 0.005) !important;
  }

  .artifacts-list {
    display: flex;
    flex-direction: column;
    gap: 0.5rem;
  }

  .artifact-item {
    display: flex;
    justify-content: space-between;
    align-items: center;
    padding: 0.65rem 0.85rem !important;
    background: rgba(255, 255, 255, 0.01) !important;
    border-left: 2px solid transparent !important;
    transition: 
      border-color var(--duration-fluid, 250ms), 
      background-color var(--duration-fluid, 250ms), 
      transform var(--duration-fluid, 250ms) !important;
  }
  .artifact-item:hover {
    background-color: rgba(255, 255, 255, 0.02) !important;
    border-left-color: var(--primary) !important;
    transform: translateX(2px);
  }

  .art-name {
    font-size: 0.78rem;
    font-weight: 600;
    color: var(--foreground);
    display: block;
    letter-spacing: 0.01em;
  }

  .art-cat {
    font-size: 0.62rem;
    color: var(--muted-foreground);
    letter-spacing: 0.02em;
  }

  .art-status {
    font-size: 0.62rem;
    font-weight: 700;
    text-transform: uppercase;
    letter-spacing: 0.08em;
  }

  .device-details {
    display: flex;
    flex-direction: column;
    gap: 0.5rem;
    font-size: 0.78rem;
  }

  .detail-row {
    display: grid;
    grid-template-columns: 100px 1fr;
  }

  .detail-row span:first-child {
    font-weight: 700;
    color: var(--muted-foreground);
    letter-spacing: 0.05em;
  }

  .detail-row span:last-child {
    color: var(--foreground);
  }

  .device-error-box {
    margin-top: 0.75rem;
    background: rgba(239, 68, 68, 0.06) !important;
    border: 1px solid rgba(239, 68, 68, 0.12) !important;
    border-radius: var(--radius-sm);
    padding: 0.5rem 0.75rem;
    font-size: 0.68rem;
    color: var(--destructive);
    line-height: 1.45;
    letter-spacing: 0.02em;
    box-shadow: 0 0 8px oklch(from var(--destructive) l c h / 0.08);
  }

  .device-success-box {
    margin-top: 0.75rem;
    background: rgba(16, 185, 129, 0.06) !important;
    border: 1px solid rgba(16, 185, 129, 0.12) !important;
    border-radius: var(--radius-sm);
    padding: 0.5rem 0.75rem;
    font-size: 0.68rem;
    color: var(--success);
    line-height: 1.45;
    letter-spacing: 0.02em;
    box-shadow: 0 0 8px oklch(from var(--success) l c h / 0.08);
  }

  .flex-col {
    display: flex;
    flex-direction: column;
    gap: 1.5rem;
  }

  .rules-panel {
    padding: 1.5rem;
    flex: 1;
    display: flex;
    flex-direction: column;
    overflow: hidden;
  }

  .laws-list {
    display: flex;
    flex-direction: column;
    gap: 1rem;
    margin-top: 0.5rem;
    overflow-y: auto;
    padding-right: 0.25rem;
  }

  .law-item {
    padding: 1.25rem !important;
    background: rgba(255, 255, 255, 0.005) !important;
    transition: 
      background-color var(--duration-fluid, 250ms), 
      transform var(--duration-snappy, 150ms) !important;
  }
  .law-item:hover {
    background-color: rgba(255, 255, 255, 0.015) !important;
    transform: translateX(2px);
  }

  .law-num {
    font-size: 0.65rem;
    font-weight: 700;
    color: var(--accent-gold);
    display: block;
    margin-bottom: 0.35rem;
    letter-spacing: 0.08em;
  }

  .law-text {
    font-size: 0.75rem;
    color: var(--muted-foreground);
    line-height: 1.5;
    margin: 0;
  }

  .protocol-box {
    padding: 1.25rem;
    background: rgba(138, 43, 226, 0.01) !important;
    border: 1px solid rgba(138, 43, 226, 0.12) !important;
  }

  .protocol-box h4 {
    font-size: 0.7rem;
    font-weight: 700;
    margin: 0 0 0.45rem 0;
    color: var(--primary);
    letter-spacing: 0.08em;
  }

  .protocol-box p {
    font-size: 0.7rem;
    color: var(--muted-foreground);
    line-height: 1.45;
    margin: 0;
  }
</style>
