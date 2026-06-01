<script lang="ts">
  import { Input, Form } from '@thoth/bindrunes';
  import type { Event } from '$lib/types';

  let { event, onPromote }: { event: Event; onPromote: (cnj: string) => Promise<void> } = $props();

  let processoIdInput = $state(event.processo_sugerido || '');

  $effect(() => {
    processoIdInput = event.processo_sugerido || '';
  });

  let onSubmit = async () => {
    await onPromote(processoIdInput);
  };
</script>

<div class="action-sidebar glass-panel">
  <div class="sidebar-header">
    <span class="mono text-gradient-gold">PROMOTION GATE</span>
  </div>

  <div class="action-form">
    <Form submitLabel="Confirmar e Promover a Dossiê" {onSubmit} successMessage="Evento promovido com sucesso!" errorMessage="Erro ao promover evento.">
      <div class="form-section">
        <span class="section-label mono">ASSOCIATE TARGET CNJ</span>
        <Input name="processo-input" type="text" placeholder="0000000-00.2026.8.26.0000" label="Número CNJ do Processo" bind:value={processoIdInput} />
      </div>
    </Form>

    <div class="confidence-breakdown glass-panel">
      <span class="breakdown-label mono">AI EXTRACTION METRICS</span>
      <div class="gauge-container">
        <div class="gauge-track">
          <div class="gauge-bar" style="width: {event.confianca}%; background-color: {event.confianca > 80 ? 'var(--info)' : 'var(--accent-gold)'}"></div>
        </div>
        <span class="gauge-number mono">{event.confianca}%</span>
      </div>
      <p class="breakdown-desc">
        {event.confianca > 80 
          ? 'Alta probabilidade de extração correta baseada no remetente e nos autos mencionados no e-mail.' 
          : 'Extração inconclusiva. A verificação e o preenchimento manual do número do processo são obrigatórios.'}
      </p>
    </div>
  </div>

  <div class="triage-protocol-box glass-panel">
    <h4 class="mono">TALOS PROTOCOL</h4>
    <p>A promoção deste evento confirma a vinculação. O sistema criará imediatamente uma tarefa de extração cognitiva via Cogitum para computar os prazos fatais e os atos intimados.</p>
  </div>
</div>

<style>
  .action-sidebar {
    display: flex;
    flex-direction: column;
    padding: 1.25rem;
    height: 100%;
  }

  .sidebar-header {
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding-bottom: 0.75rem;
    border-bottom: 1px solid var(--glass-border);
    margin-bottom: 1rem;
  }

  .sidebar-header span {
    font-size: 0.72rem;
    font-weight: 700;
    letter-spacing: 0.08em;
  }

  .action-form {
    display: flex;
    flex-direction: column;
    gap: 1.5rem;
    margin-top: 0.5rem;
  }

  .section-label {
    font-size: 0.65rem;
    color: var(--muted-foreground);
    letter-spacing: 0.08em;
    display: block;
    margin-bottom: 0.5rem;
  }

  .confidence-breakdown {
    padding: 1.25rem !important;
    background: radial-gradient(circle at 10% 10%, oklch(from var(--primary) l c h / 0.02), transparent 75%), rgba(255,255,255,0.01) !important;
  }

  .breakdown-label {
    font-size: 0.62rem;
    color: var(--muted-foreground);
    letter-spacing: 0.08em;
    display: block;
    margin-bottom: 0.75rem;
  }

  .gauge-container {
    display: flex;
    align-items: center;
    gap: 0.75rem;
    margin-bottom: 0.75rem;
  }

  .gauge-track {
    flex: 1;
    height: 6px;
    background: rgba(255, 255, 255, 0.04);
    border-radius: var(--radius-full);
    overflow: hidden;
  }

  .gauge-bar {
    height: 100%;
    border-radius: var(--radius-full);
    box-shadow: 0 0 10px -1px var(--bar-glow, var(--primary));
    animation: bar-glow-pulse 2s infinite ease-in-out;
  }

  @keyframes bar-glow-pulse {
    0%, 100% { filter: brightness(1); }
    50% { filter: brightness(1.25); }
  }

  .gauge-number {
    font-size: 0.95rem;
    font-weight: 700;
  }

  .breakdown-desc {
    font-size: 0.7rem;
    color: var(--muted-foreground);
    line-height: 1.45;
    margin: 0;
  }

  .triage-protocol-box {
    margin-top: auto;
    padding: 1.25rem !important;
    background: rgba(245, 158, 11, 0.02) !important;
    border: 1px solid rgba(245, 158, 11, 0.12) !important;
  }

  .triage-protocol-box h4 {
    font-size: 0.7rem;
    font-weight: 700;
    margin: 0 0 0.45rem 0;
    color: var(--accent-gold);
    letter-spacing: 0.08em;
  }

  .triage-protocol-box p {
    font-size: 0.7rem;
    color: var(--muted-foreground);
    line-height: 1.45;
    margin: 0;
  }
</style>
