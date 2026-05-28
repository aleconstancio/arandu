<script lang="ts">
  import { GlassCard } from '@thoth/ui';

  // Mock data of process dossiers and local Cogitum memory states
  let dossiers = $state([
    {
      id: 'DOS-2026-0912',
      processo_id: '1029381-45.2026.8.26.0100',
      modo_sincronizacao: 'Offline obsidian (Mente Mecânica)',
      origem: 'TJSP Cível 1ª Instância',
      status_contexto: 'sufficient',
      status_sync: 'synced',
      recent_artifacts: [
        { nome: 'Despacho Inicial - Contestação.pdf', categoria: 'Decisão Judicial', status: 'synced' },
        { nome: 'Procuracao_Assinada.pdf', categoria: 'Representação', status: 'synced' }
      ],
      device: {
        nome: 'NixOS Workstation (dedalo-node-1)',
        heartbeat: '2026-05-19T19:28:00Z',
        last_sync: '2026-05-19T19:29:12Z',
        health: 'healthy'
      }
    },
    {
      id: 'DOS-2026-0915',
      processo_id: '2019482-12.2026.8.26.0000',
      modo_sincronizacao: 'Cloud-Sync (Neon PG)',
      origem: 'TJSP 2º Grau Cível',
      status_contexto: 'insufficient',
      status_sync: 'conflict',
      recent_artifacts: [
        { nome: 'Acordao_Agravo_Recurso.pdf', categoria: 'Acórdão', status: 'conflict' },
        { nome: 'Peticiao_Contraminuta_Draft.md', categoria: 'Petição Inicial', status: 'pending' }
      ],
      device: {
        nome: 'Mobile Sync Daemon (orb-sync-dae)',
        heartbeat: '2026-05-19T19:15:00Z',
        last_sync: '2026-05-19T18:00:00Z',
        health: 'degraded',
        failure: 'OneDrive API Throttle: Re-trying in 15min'
      }
    }
  ]);
</script>

<div class="context-dashboard">
  <!-- Header Info Banner -->
  <GlassCard class="context-banner animate-pulse-glow">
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
  </GlassCard>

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
      <h2 class="metric-value" style="color: var(--state-danger)">1</h2>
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
        {#each dossiers as dossie}
          <div class="dossier-card glass-panel" style="border-top: 2px solid {dossie.status_contexto === 'sufficient' ? 'var(--state-success)' : 'var(--accent-gold)'}">
            <div class="dossier-header">
              <div>
                <span class="dossier-id mono">{dossie.id}</span>
                <h4 class="dossier-process font-bold">{dossie.processo_id}</h4>
                <p class="dossier-meta mono">Sync Mode: {dossie.modo_sincronizacao} • Origin: {dossie.origem}</p>
              </div>
              <div class="pills-group">
                <span class="pill mono" style="background: {dossie.status_contexto === 'sufficient' ? 'rgba(16, 185, 129, 0.15)' : 'rgba(245, 158, 11, 0.15)'}; color: {dossie.status_contexto === 'sufficient' ? 'var(--state-success)' : 'var(--accent-gold)'}">
                  {dossie.status_contexto === 'sufficient' ? 'Sufficient' : 'Insufficient Context'}
                </span>
                <span class="pill mono" style="background: {dossie.status_sync === 'synced' ? 'rgba(16, 185, 129, 0.15)' : 'rgba(239, 68, 68, 0.15)'}; color: {dossie.status_sync === 'synced' ? 'var(--state-success)' : 'var(--state-danger)'}">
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
                      <span class="art-status mono" style="color: {art.status === 'synced' ? 'var(--state-success)' : art.status === 'conflict' ? 'var(--state-danger)' : 'var(--accent-gold)'}">{art.status}</span>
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
  }

  .banner-left {
    display: flex;
    align-items: center;
    gap: 1.25rem;
  }

  .pulsing-brain {
    font-size: 2.25rem;
    animation: float 4s ease-in-out infinite;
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

  .status-shield {
    background: rgba(255, 255, 255, 0.02) !important;
    border: 1px solid var(--glass-border);
    padding: 0.5rem 1rem !important;
    border-radius: var(--radius-sm) !important;
    font-size: 0.75rem;
    color: var(--accent-gold);
    font-weight: 600;
    letter-spacing: 0.05em;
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
    font-size: 0.75rem;
    font-weight: 700;
    letter-spacing: 0.05em;
    margin: 0;
  }

  .dossiers-list {
    flex: 1;
    overflow-y: auto;
    display: flex;
    flex-direction: column;
    gap: 1.5rem;
  }

  .dossier-card {
    padding: 1.5rem !important;
    background: rgba(255, 255, 255, 0.01) !important;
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
    color: var(--text-muted);
    letter-spacing: 0.05em;
  }

  .dossier-process {
    font-size: 1.1rem;
    margin: 0.2rem 0;
    color: var(--text-primary);
  }

  .dossier-meta {
    font-size: 0.7rem;
    color: var(--text-secondary);
    margin: 0;
  }

  .pills-group {
    display: flex;
    gap: 0.5rem;
  }

  .pill {
    font-size: 0.65rem;
    padding: 0.15rem 0.5rem;
    border-radius: var(--radius-full);
    font-weight: 700;
    text-transform: uppercase;
  }

  .dossier-details-grid {
    display: grid;
    grid-template-columns: 1.15fr 0.85fr;
    gap: 1.25rem;
  }

  .box-title {
    font-size: 0.65rem;
    color: var(--text-muted);
    letter-spacing: 0.05em;
    margin-bottom: 0.75rem;
    font-weight: 700;
  }

  .artifacts-box, .device-box {
    padding: 1rem !important;
    background: rgba(255, 255, 255, 0.01) !important;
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
    padding: 0.5rem 0.75rem !important;
    background: rgba(255, 255, 255, 0.02) !important;
  }

  .art-name {
    font-size: 0.78rem;
    font-weight: 500;
    color: var(--text-primary);
    display: block;
  }

  .art-cat {
    font-size: 0.62rem;
    color: var(--text-secondary);
  }

  .art-status {
    font-size: 0.65rem;
    font-weight: 700;
    text-transform: uppercase;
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
    color: var(--text-muted);
  }

  .detail-row span:last-child {
    color: var(--text-primary);
  }

  .device-error-box {
    margin-top: 0.75rem;
    background: rgba(239, 68, 68, 0.08);
    border: 1px solid rgba(239, 68, 68, 0.15);
    border-radius: var(--radius-sm);
    padding: 0.5rem 0.75rem;
    font-size: 0.68rem;
    color: var(--state-danger);
    line-height: 1.4;
  }

  .device-success-box {
    margin-top: 0.75rem;
    background: rgba(16, 185, 129, 0.08);
    border: 1px solid rgba(16, 185, 129, 0.15);
    border-radius: var(--radius-sm);
    padding: 0.5rem 0.75rem;
    font-size: 0.68rem;
    color: var(--state-success);
    line-height: 1.4;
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
  }

  .laws-list {
    display: flex;
    flex-direction: column;
    gap: 1rem;
    margin-top: 0.5rem;
  }

  .law-item {
    padding: 1rem !important;
    background: rgba(255, 255, 255, 0.01) !important;
  }

  .law-num {
    font-size: 0.65rem;
    font-weight: 700;
    color: var(--accent-gold);
    display: block;
    margin-bottom: 0.25rem;
  }

  .law-text {
    font-size: 0.75rem;
    color: var(--text-secondary);
    line-height: 1.5;
    margin: 0;
  }

  .protocol-box {
    padding: 1.25rem;
    background: rgba(138, 43, 226, 0.02);
    border: 1px solid rgba(138, 43, 226, 0.1);
  }

  .protocol-box h4 {
    font-size: 0.7rem;
    font-weight: 700;
    margin: 0 0 0.35rem 0;
    color: var(--accent-violet);
    letter-spacing: 0.05em;
  }

  .protocol-box p {
    font-size: 0.7rem;
    color: var(--text-secondary);
    line-height: 1.4;
    margin: 0;
  }

  @keyframes float {
    0%, 100% { transform: translateY(0); }
    50% { transform: translateY(-8px); }
  }
</style>
