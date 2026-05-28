<script lang="ts">
  import { GlassCard } from '@thoth/ui';

  // Mock data representing the immutable ledger of cognitive operations
  let logs = $state([
    {
      id: 'TX-2026-0041',
      processo: '1029381-45.2026.8.26.0100',
      action: 'Prazo Computado',
      detail: 'Prazo de 15 dias úteis de Réplica à Contestação mapeado para 16/06/2026.',
      operator: 'ale (A.L.E)',
      timestamp: '2026-05-19T19:29:12Z',
      integrity: '0x8f2c...e90b',
      status: 'confirmed'
    },
    {
      id: 'TX-2026-0038',
      processo: '2019482-12.2026.8.26.0000',
      action: 'Dossiê Ingerido',
      detail: 'Evento EVT-2026-9812 associado manualmente ao processo.',
      operator: 'ale (A.L.E)',
      timestamp: '2026-05-19T18:12:00Z',
      integrity: '0x1a7e...4c8f',
      status: 'confirmed'
    },
    {
      id: 'TX-2026-0032',
      processo: '1029381-45.2026.8.26.0100',
      action: 'Monólogo Interno Cogitum',
      detail: 'Processamento cognitivo do Despacho de fls. 142. Identificado ato intimatório.',
      operator: 'SYSTEM (Autonomous stage)',
      timestamp: '2026-05-19T15:40:00Z',
      integrity: '0xf4d3...22ee',
      status: 'verified'
    }
  ]);
</script>

<div class="audit-dashboard">
  <!-- Info Banner -->
  <GlassCard class="audit-banner animate-pulse-glow">
    <div class="banner-left">
      <div class="pulsing-ledger">📜</div>
      <div>
        <h3 class="banner-title">Livro de Auditoria Imutável</h3>
        <p class="banner-desc">Rastreabilidade ponta a ponta. Cada análise, monólogo e decisão do motor Vico é registrada com sua assinatura.</p>
      </div>
    </div>
    
    <div class="integrity-badge glass-panel">
      🔐 SYSTEM HASH: 9F8A2B...E71D00
    </div>
  </GlassCard>

  <!-- Split Panel Layout -->
  <div class="details-split">
    <!-- Left Column: Ledger Log Entries -->
    <div class="ledger-column glass-panel">
      <div class="section-header">
        <h3 class="mono text-gradient-violet">IMMUTABLE OPERATIONS LEDGER</h3>
      </div>

      <div class="logs-list">
        {#each logs as log}
          <div class="log-card glass-panel">
            <div class="log-top">
              <div class="log-left">
                <span class="log-id mono">{log.id}</span>
                <span class="log-action font-bold">{log.action}</span>
                <span class="log-process mono">{log.processo}</span>
              </div>
              <span class="log-status-pill mono" style="background: {log.status === 'confirmed' ? 'rgba(16, 185, 129, 0.12)' : 'rgba(138, 43, 226, 0.12)'}; color: {log.status === 'confirmed' ? 'var(--state-success)' : 'var(--accent-violet)'}">
                {log.status}
              </span>
            </div>
            
            <p class="log-detail">{log.detail}</p>
            
            <div class="log-footer mono">
              <div class="footer-left">
                <span>OPERATOR: {log.operator}</span>
                <span>•</span>
                <span>{new Date(log.timestamp).toLocaleString('pt-BR')}</span>
              </div>
              <div class="hash-signature">
                🔑 HASH: {log.integrity}
              </div>
            </div>
          </div>
        {/each}
      </div>
    </div>

    <!-- Right Column: Ledger Strict Rules -->
    <div class="strict-rules-column flex-col">
      <div class="protocol-panel glass-panel">
        <div class="section-header">
          <h3 class="mono text-gradient-gold">LEDGER SECURITY LAWS</h3>
        </div>

        <div class="rules-list text-sm leading-relaxed text-secondary">
          <div class="rule-item glass-panel">
            <span class="rule-title font-bold text-gradient-gold">Sem Caminho de Sucesso Silencioso</span>
            <p class="rule-desc mt-2">Nenhuma mudança de estado processual (triagem, promoção ou expiração de prazos) é executada pelo backend em silêncio. Qualquer anomalia, conflito ou alteração gera um registro de auditoria criptografado.</p>
          </div>

          <div class="rule-item glass-panel">
            <span class="rule-title font-bold text-gradient-violet">Assinatura Digital</span>
            <p class="rule-desc mt-2">Ações executadas por operadores humanos requerem login ativo e chave de dispositivo. Decisões do bot exigem validação prévia de assembly da memória Cogitum.</p>
          </div>
        </div>
      </div>

      <div class="ledger-lockbox glass-panel">
        <h4 class="mono">VERIFICADOR DE INTEGRIDADE</h4>
        <p>A trilha de auditoria utiliza hashing encadeado (SHA-256). Qualquer modificação maliciosa nas tabelas de banco locais invalida instantaneamente a assinatura de encadeamento, forçando o motor a suspender as operações do bot.</p>
      </div>
    </div>
  </div>
</div>

<style>
  .audit-dashboard {
    display: flex;
    flex-direction: column;
    gap: 1.5rem;
    height: 100%;
  }

  .audit-banner {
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

  .pulsing-ledger {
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

  .integrity-badge {
    background: rgba(255, 255, 255, 0.02) !important;
    border: 1px solid var(--glass-border);
    padding: 0.5rem 1rem !important;
    border-radius: var(--radius-sm) !important;
    font-size: 0.75rem;
    color: var(--state-success);
    font-weight: 700;
    letter-spacing: 0.05em;
  }

  .details-split {
    display: grid;
    grid-template-columns: 1.45fr 0.85fr;
    gap: 1.5rem;
    flex: 1;
    overflow: hidden;
  }

  .ledger-column {
    display: flex;
    flex-direction: column;
    padding: 1.5rem;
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

  .logs-list {
    flex: 1;
    overflow-y: auto;
    display: flex;
    flex-direction: column;
    gap: 1rem;
    padding-right: 0.25rem;
  }

  .log-card {
    padding: 1.25rem !important;
    background: rgba(255, 255, 255, 0.01) !important;
    display: flex;
    flex-direction: column;
    gap: 0.75rem;
  }

  .log-top {
    display: flex;
    justify-content: space-between;
    align-items: flex-start;
  }

  .log-left {
    display: flex;
    align-items: center;
    gap: 0.75rem;
  }

  .log-id {
    font-size: 0.65rem;
    color: var(--text-muted);
    letter-spacing: 0.05em;
  }

  .log-action {
    font-size: 0.9rem;
    color: var(--text-primary);
  }

  .log-process {
    font-size: 0.75rem;
    color: var(--accent-cyan);
    background: rgba(34, 211, 238, 0.08);
    padding: 0.1rem 0.35rem;
    border-radius: var(--radius-sm);
  }

  .log-status-pill {
    font-size: 0.6rem;
    font-weight: 700;
    text-transform: uppercase;
    padding: 0.15rem 0.5rem;
    border-radius: var(--radius-full);
  }

  .log-detail {
    font-size: 0.85rem;
    color: var(--text-secondary);
    line-height: 1.5;
    margin: 0;
  }

  .log-footer {
    display: flex;
    justify-content: space-between;
    align-items: center;
    font-size: 0.68rem;
    color: var(--text-muted);
    border-top: 1px solid var(--glass-border);
    padding-top: 0.75rem;
  }

  .footer-left {
    display: flex;
    gap: 0.5rem;
  }

  .hash-signature {
    color: var(--accent-gold);
    font-weight: 600;
  }

  .flex-col {
    display: flex;
    flex-direction: column;
    gap: 1.5rem;
  }

  .protocol-panel {
    padding: 1.5rem;
    flex: 1;
    display: flex;
    flex-direction: column;
  }

  .rules-list {
    display: flex;
    flex-direction: column;
    gap: 1.25rem;
    margin-top: 0.5rem;
  }

  .rule-item {
    padding: 1.25rem !important;
    background: rgba(255, 255, 255, 0.01) !important;
  }

  .rule-item .rule-title {
    font-size: 0.85rem;
    letter-spacing: 0.02em;
  }

  .rule-desc {
    font-size: 0.75rem;
    color: var(--text-secondary);
    line-height: 1.5;
    margin: 0;
  }

  .ledger-lockbox {
    padding: 1.25rem;
    background: rgba(239, 68, 68, 0.02);
    border: 1px solid rgba(239, 68, 68, 0.1);
  }

  .ledger-lockbox h4 {
    font-size: 0.7rem;
    font-weight: 700;
    margin: 0 0 0.35rem 0;
    color: var(--state-danger);
    letter-spacing: 0.05em;
  }

  .ledger-lockbox p {
    font-size: 0.7rem;
    color: var(--text-secondary);
    line-height: 1.4;
    margin: 0;
  }
</style>
