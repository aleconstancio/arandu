<script lang="ts">
  import type { Event } from '$lib/types';

  let { event }: { event: Event } = $props();
</script>

<div class="document-viewer glass-panel">
  <div class="doc-header">
    <span class="mono">RAW EMAIL CONTENTS</span>
    <span class="mono text-secondary">ID: {event.id}</span>
  </div>

  <div class="doc-paper">
    <div class="doc-watermark">⚖️</div>
    
    <div class="doc-top border-gradient">
      <h2 class="mono">PODER JUDICIÁRIO</h2>
      <span class="doc-subhead mono">Tribunal de Justiça do Estado de São Paulo</span>
    </div>

    <div class="doc-meta">
      <div class="doc-meta-row"><span class="mono">DE:</span> <span>{event.remetente}</span></div>
      <div class="doc-meta-row"><span class="mono">DATA:</span> <span>{new Date(event.recebido_em).toLocaleString('pt-BR')}</span></div>
      <div class="doc-meta-row"><span class="mono">ASSUNTO:</span> <span>{event.assunto}</span></div>
    </div>

    <div class="doc-body font-serif">
      <p>São Paulo, {new Date(event.recebido_em).toLocaleDateString('pt-BR', { day: 'numeric', month: 'long', year: 'numeric' })}.</p>
      <p class="font-bold">DESPACHO / ATO ORDINATÓRIO:</p>
      <div class="teor-block">
        "{event.teor}"
      </div>
      <p class="signature mono">Serventia Cível Central do TJSP</p>
    </div>
  </div>
</div>

<style>
  .document-viewer {
    display: flex;
    flex-direction: column;
    padding: 1.5rem;
    overflow: hidden;
  }

  .doc-header {
    display: flex;
    justify-content: space-between;
    font-size: 0.75rem;
    padding-bottom: 0.75rem;
    border-bottom: 1px solid var(--glass-border);
    margin-bottom: 1.5rem;
    color: var(--muted-foreground);
  }

  .doc-paper {
    flex: 1;
    background: #ffffff;
    color: #1e293b;
    border-radius: var(--radius-sm);
    padding: 2.5rem;
    overflow-y: auto;
    position: relative;
    box-shadow: var(--shadow-lg);
  }

  .doc-watermark {
    position: absolute;
    top: 50%;
    left: 50%;
    transform: translate(-50%, -50%);
    font-size: 15rem;
    opacity: 0.02;
    pointer-events: none;
    user-select: none;
  }

  .doc-top {
    text-align: center;
    padding-bottom: 1.5rem;
    margin-bottom: 1.5rem;
    border-bottom: 2px solid #0f172a;
  }

  .doc-top h2 {
    font-size: 1.25rem;
    font-weight: 700;
    margin: 0;
    letter-spacing: 0.05em;
  }

  .doc-subhead {
    font-size: 0.75rem;
    color: #475569;
  }

  .doc-meta {
    background: #f8fafc;
    border: 1px solid #e2e8f0;
    border-radius: var(--radius-sm);
    padding: 1rem;
    margin-bottom: 2rem;
    display: flex;
    flex-direction: column;
    gap: 0.35rem;
  }

  .doc-meta-row {
    font-size: 0.75rem;
    display: grid;
    grid-template-columns: 80px 1fr;
  }

  .doc-meta-row span:first-child {
    font-weight: 700;
    color: #64748b;
  }

  .doc-body {
    line-height: 1.75;
    font-size: 0.9rem;
  }

  .teor-block {
    background: #f1f5f9;
    border-left: 3px solid #3b82f6;
    padding: 1rem 1.25rem;
    margin: 1.5rem 0;
    font-style: italic;
    color: #0f172a;
  }

  .signature {
    text-align: right;
    margin-top: 3rem;
    font-size: 0.75rem;
    color: #64748b;
  }
</style>
