<script lang="ts">
  import { Card, PageLoading, EmptyState, Alert } from '@thoth/bindrunes';
  import { useAuthenticatedQuery } from '$lib/composables/useApi.svelte';
  import type { AuditLog } from '$lib/types';

  const logs = useAuthenticatedQuery<AuditLog[]>({
    key: '/api/audit/logs',
    fetcher: (api) => api.get<AuditLog[]>('/api/audit/logs'),
    staleTime: 30_000,
  });
</script>

<div class="audit-dashboard">
  <!-- Info Banner -->
  <Card variant="glass" class="audit-banner animate-pulse-glow">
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
  </Card>

  {#if logs.isLoading}
    <PageLoading type="table" rows={6} />
  {:else if logs.isError}
    <Alert variant="destructive" title="Erro ao carregar auditoria" description={logs.error?.message ?? "Falha ao conectar com o servidor."} />
  {:else if logs.data && logs.data.length > 0}
    <!-- Split Panel Layout -->
    <div class="details-split">
      <!-- Left Column: Ledger Log Entries -->
      <div class="ledger-column glass-panel">
        <div class="section-header">
          <h3 class="mono text-gradient-violet">IMMUTABLE OPERATIONS LEDGER</h3>
        </div>

        <div class="logs-list">
          {#each logs.data as log}
            <div class="log-card glass-panel">
              <div class="log-top">
                <div class="log-left">
                  <span class="log-id mono">{log.id}</span>
                  <span class="log-action font-bold">{log.action}</span>
                  <span class="log-process mono">{log.processo}</span>
                </div>
                <span class="log-status-pill mono" style="background: {log.status === 'confirmed' ? 'rgba(16, 185, 129, 0.12)' : 'rgba(138, 43, 226, 0.12)'}; color: {log.status === 'confirmed' ? 'var(--success)' : 'var(--primary)'}">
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
  {:else}
    <EmptyState title="Nenhum registro" description="Nenhum evento de auditoria encontrado." />
  {/if}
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
    background: radial-gradient(circle at 10% 10%, oklch(from var(--primary) l c h / 0.05), transparent 75%), var(--glass-surface) !important;
  }

  .banner-left {
    display: flex;
    align-items: center;
    gap: 1.25rem;
  }

  .pulsing-ledger {
    font-size: 2.25rem;
    filter: drop-shadow(0 0 10px oklch(from var(--primary) l c h / 0.35));
    animation: ledger-bounce 3s infinite ease-in-out;
  }

  @keyframes ledger-bounce {
    0%, 100% { transform: scale(1) translateY(0); }
    50% { transform: scale(1.05) translateY(-3px); }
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

  .integrity-badge {
    background: rgba(255, 255, 255, 0.005) !important;
    border: 1px solid var(--border) !important;
    padding: 0.5rem 1rem !important;
    border-radius: var(--radius-sm) !important;
    font-size: 0.72rem;
    color: var(--success);
    font-weight: 700;
    letter-spacing: 0.08em;
    box-shadow: 0 0 8px oklch(from var(--success) l c h / 0.12);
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
    font-size: 0.72rem;
    font-weight: 700;
    letter-spacing: 0.08em;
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
    background: rgba(255, 255, 255, 0.005) !important;
    display: flex;
    flex-direction: column;
    gap: 0.75rem;
    transition: 
      border-color var(--duration-fluid, 250ms), 
      transform var(--duration-snappy, 150ms) !important;
  }

  .log-card:hover {
    transform: translateY(-1px);
    border-color: oklch(from var(--primary) l c h / 0.18) !important;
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
    color: var(--muted-foreground);
    letter-spacing: 0.08em;
  }

  .log-action {
    font-size: 0.9rem;
    color: var(--foreground);
    letter-spacing: 0.01em;
  }

  .log-process {
    font-size: 0.72rem;
    color: var(--accent-cyan);
    background: rgba(34, 211, 238, 0.06) !important;
    border: 1px solid rgba(34, 211, 238, 0.12) !important;
    padding: 0.1rem 0.4rem;
    border-radius: var(--radius-sm);
    letter-spacing: 0.02em;
    box-shadow: 0 0 6px oklch(from var(--accent-cyan) l c h / 0.08);
  }

  .log-status-pill {
    font-size: 0.62rem;
    font-weight: 700;
    text-transform: uppercase;
    padding: 0.15rem 0.5rem;
    border-radius: var(--radius-full);
    letter-spacing: 0.08em;
    box-shadow: 0 0 8px oklch(from currentColor l c h / 0.12);
  }

  .log-detail {
    font-size: 0.85rem;
    color: var(--muted-foreground);
    line-height: 1.5;
    margin: 0;
  }

  .log-footer {
    display: flex;
    justify-content: space-between;
    align-items: center;
    font-size: 0.68rem;
    color: var(--muted-foreground);
    border-top: 1px solid var(--glass-border);
    padding-top: 0.75rem;
  }

  .footer-left {
    display: flex;
    gap: 0.5rem;
    letter-spacing: 0.02em;
  }

  .hash-signature {
    color: var(--accent-gold);
    font-weight: 700;
    letter-spacing: 0.02em;
    text-shadow: 0 0 8px oklch(from var(--accent-gold) l c h / 0.15);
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
    overflow: hidden;
  }

  .rules-list {
    display: flex;
    flex-direction: column;
    gap: 1.25rem;
    margin-top: 0.5rem;
    overflow-y: auto;
    padding-right: 0.25rem;
  }

  .rule-item {
    padding: 1.25rem !important;
    background: rgba(255, 255, 255, 0.005) !important;
    transition: 
      background-color var(--duration-fluid, 250ms), 
      transform var(--duration-snappy, 150ms) !important;
  }

  .rule-item:hover {
    background-color: rgba(255, 255, 255, 0.015) !important;
    transform: translateX(2px);
  }

  .rule-item .rule-title {
    font-size: 0.85rem;
    letter-spacing: 0.02em;
  }

  .rule-desc {
    font-size: 0.75rem;
    color: var(--muted-foreground);
    line-height: 1.5;
    margin: 0;
  }

  .ledger-lockbox {
    padding: 1.25rem;
    background: rgba(239, 68, 68, 0.02) !important;
    border: 1px solid rgba(239, 68, 68, 0.12) !important;
  }

  .ledger-lockbox h4 {
    font-size: 0.7rem;
    font-weight: 700;
    margin: 0 0 0.45rem 0;
    color: var(--destructive);
    letter-spacing: 0.08em;
  }

  .ledger-lockbox p {
    font-size: 0.7rem;
    color: var(--muted-foreground);
    line-height: 1.45;
    margin: 0;
  }
</style>
