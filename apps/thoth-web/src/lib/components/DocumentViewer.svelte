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
    font-size: 0.72rem;
    padding-bottom: 0.75rem;
    border-bottom: 1px solid var(--glass-border);
    margin-bottom: 1.5rem;
    color: var(--muted-foreground);
  }

  .doc-paper {
    flex: 1;
    background: linear-gradient(135deg, #fdfcf9 0%, #f7f4eb 100%);
    color: #1e201c;
    border-radius: var(--radius-md);
    padding: 2.5rem 3rem;
    overflow-y: auto;
    position: relative;
    box-shadow: 
      0 20px 40px -10px oklch(0 0 0 / 0.5),
      inset 0 1px 0 oklch(1 0 0 / 0.2);
    border: 1px solid oklch(0.2 0.02 80 / 0.12);
  }

  .doc-watermark {
    position: absolute;
    top: 50%;
    left: 50%;
    transform: translate(-50%, -50%);
    font-size: 15rem;
    opacity: 0.035;
    pointer-events: none;
    user-select: none;
  }

  .doc-top {
    text-align: center;
    padding-bottom: 1.25rem;
    margin-bottom: 1.5rem;
    border-bottom: 3px double #2e302b;
  }

  .doc-top h2 {
    font-size: 1.2rem;
    font-weight: 700;
    margin: 0;
    letter-spacing: 0.08em;
    color: #121310;
  }

  .doc-subhead {
    font-size: 0.72rem;
    color: #555750;
    letter-spacing: 0.02em;
  }

  .doc-meta {
    background: #f1ebd8;
    border: 1px solid #dcd7bf;
    border-radius: var(--radius-sm);
    padding: 1rem 1.25rem;
    margin-bottom: 2rem;
    display: flex;
    flex-direction: column;
    gap: 0.45rem;
  }

  .doc-meta-row {
    font-size: 0.75rem;
    display: grid;
    grid-template-columns: 80px 1fr;
    line-height: 1.5;
  }

  .doc-meta-row span:first-child {
    font-weight: 700;
    color: #6a6c62;
    letter-spacing: 0.05em;
  }

  .doc-meta-row span:last-child {
    color: #22241f;
  }

  .doc-body {
    line-height: 1.85;
    font-size: 0.92rem;
    font-family: 'Georgia', 'Times New Roman', serif;
    color: #22241f;
  }

  .teor-block {
    background: #e8eaf6;
    border-left: 4px solid var(--primary);
    padding: 1.25rem 1.5rem;
    margin: 1.75rem 0;
    font-style: italic;
    color: #101115;
    border-radius: 0 var(--radius-sm) var(--radius-sm) 0;
    box-shadow: inset 1px 1px 4px oklch(0 0 0 / 0.02);
    line-height: 1.75;
  }

  .signature {
    text-align: right;
    margin-top: 3.5rem;
    font-size: 0.72rem;
    color: #6a6c62;
    letter-spacing: 0.02em;
  }
</style>
