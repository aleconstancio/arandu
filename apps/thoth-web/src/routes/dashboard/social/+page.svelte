<script lang="ts">
  import { onMount } from 'svelte';
  import { GlassCard, Input } from '@thoth/ui';

  let events = $state<any[]>([]);
  let loading = $state(true);

  onMount(async () => {
    try {
      const res = await fetch('http://localhost:8000/api/events');
      if (res.ok) {
        const data = await res.json();
        events = data.events;
      }
    } catch (err) {
      console.error('Failed to fetch events:', err);
    } finally {
      loading = false;
    }
  });

  let selectedId = $state(events[0]?.id);
  let activeEvent = $derived(events.find(e => e.id === selectedId) || events[0]);
  let activeIndex = $derived(events.findIndex(e => e.id === selectedId));

  let processoIdInput = $state(activeEvent?.processo_sugerido || '');

  // Reset input when active event changes
  $effect(() => {
    if (activeEvent) {
      processoIdInput = activeEvent.processo_sugerido || '';
    }
  });

  async function handlePromote() {
    if (!processoIdInput) return;
    
    try {
      const res = await fetch('http://localhost:8000/api/events/promote', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ event_id: selectedId, cnj: processoIdInput })
      });
      if (!res.ok) throw new Error('Promotion failed on server');
      
      alert(`Evento ${selectedId} promovido com sucesso para o Processo CNJ: ${processoIdInput}`);
      
      const oldId = selectedId;
      events = events.filter(e => e.id !== oldId);
      
      if (events.length > 0) {
        selectedId = events[0].id;
      } else {
        selectedId = '';
      }
    } catch (err) {
      alert('Error promoting event. Ensure talos-bot is running.');
      console.error(err);
    }
  }

  // Keyboard navigation J (down) and K (up)
  onMount(() => {
    const handleKeys = (e: KeyboardEvent) => {
      if (events.length === 0) return;
      // Ensure we are not typing in the input
      if (document.activeElement?.tagName === 'INPUT') return;

      if (e.key === 'j') {
        const nextIndex = (activeIndex + 1) % events.length;
        selectedId = events[nextIndex].id;
      } else if (e.key === 'k') {
        const prevIndex = (activeIndex - 1 + events.length) % events.length;
        selectedId = events[prevIndex].id;
      }
    };
    window.addEventListener('keydown', handleKeys);
    return () => window.removeEventListener('keydown', handleKeys);
  });
</script>

{#if events.length === 0}
  <div class="empty-container">
    <div class="empty-graphic">📥</div>
    <h2>Fila de Triagem Limpa</h2>
    <p>Todos os eventos de e-mail foram triados e promovidos com sucesso. Excelente trabalho!</p>
  </div>
{:else}
  <div class="triage-grid">
    <!-- Event Queue Sidebar -->
    <div class="queue-sidebar glass-panel">
      <div class="sidebar-header">
        <span class="mono text-gradient-violet">PANDING QUEUE</span>
        <span class="badge mono">{events.length}</span>
      </div>

      <div class="queue-list">
        {#each events as event}
          {@const isActive = event.id === selectedId}
          <button 
            class="queue-item glass-panel {isActive ? 'active' : ''}" 
            onclick={() => selectedId = event.id}
          >
            <div class="item-meta">
              <span class="item-id mono">{event.id}</span>
              <span class="item-date mono">{new Date(event.recebido_em).toLocaleTimeString('pt-BR', { hour: '2-digit', minute: '2-digit' })}</span>
            </div>
            <p class="item-subject">{event.assunto}</p>
            <div class="item-confidence">
              <span class="confidence-label mono">Confidence:</span>
              <span class="confidence-val mono" style="color: {event.confianca > 80 ? 'var(--state-success)' : event.confianca > 50 ? 'var(--state-warning)' : 'var(--state-danger)'}">{event.confianca}%</span>
            </div>
          </button>
        {/each}
      </div>
      
      <div class="sidebar-footer mono">
        Press J/K to navigate queue
      </div>
    </div>

    <!-- Center Panel: Raw Legal Document Content -->
    <div class="document-viewer glass-panel">
      <div class="doc-header">
        <span class="mono">RAW EMAIL CONTENTS</span>
        <span class="mono text-secondary">ID: {activeEvent?.id}</span>
      </div>

      <div class="doc-paper">
        <div class="doc-watermark">⚖️</div>
        
        <div class="doc-top border-gradient">
          <h2 class="mono">PODER JUDICIÁRIO</h2>
          <span class="doc-subhead mono">Tribunal de Justiça do Estado de São Paulo</span>
        </div>

        <div class="doc-meta">
          <div class="doc-meta-row"><span class="mono">DE:</span> <span>{activeEvent?.remetente}</span></div>
          <div class="doc-meta-row"><span class="mono">DATA:</span> <span>{new Date(activeEvent?.recebido_em).toLocaleString('pt-BR')}</span></div>
          <div class="doc-meta-row"><span class="mono">ASSUNTO:</span> <span>{activeEvent?.assunto}</span></div>
        </div>

        <div class="doc-body font-serif">
          <p>São Paulo, {new Date(activeEvent?.recebido_em).toLocaleDateString('pt-BR', { day: 'numeric', month: 'long', year: 'numeric' })}.</p>
          <p class="font-bold">DESPACHO / ATO ORDINATÓRIO:</p>
          <div class="teor-block">
            "{activeEvent?.teor}"
          </div>
          <p class="signature mono">Serventia Cível Central do TJSP</p>
        </div>
      </div>
    </div>

    <!-- Right Panel: Promotion Action Gate -->
    <div class="action-sidebar glass-panel">
      <div class="sidebar-header">
        <span class="mono text-gradient-gold">PROMOTION GATE</span>
      </div>

      <div class="action-form">
        <div class="form-section">
          <span class="section-label mono">ASSOCIATE TARGET CNJ</span>
          <Input 
            id="processo-input"
            type="text" 
            placeholder="0000000-00.2026.8.26.0000" 
            label="Número CNJ do Processo" 
            bind:value={processoIdInput}
          />
        </div>

        <div class="confidence-breakdown glass-panel">
          <span class="breakdown-label mono">AI EXTRACTION METRICS</span>
          <div class="gauge-container">
            <div class="gauge-track">
              <div class="gauge-bar" style="width: {activeEvent?.confianca}%; background-color: {activeEvent?.confianca > 80 ? 'var(--accent-cyan)' : 'var(--accent-gold)'}"></div>
            </div>
            <span class="gauge-number mono">{activeEvent?.confianca}%</span>
          </div>
          <p class="breakdown-desc">
            {activeEvent?.confianca > 80 
              ? 'Alta probabilidade de extração correta baseada no remetente e nos autos mencionados no e-mail.' 
              : 'Extração inconclusiva. A verificação e o preenchimento manual do número do processo são obrigatórios.'}
          </p>
        </div>

        <button 
          class="promote-btn glass-interactive" 
          disabled={!processoIdInput}
          onclick={handlePromote}
        >
          Confirmar e Promover a Dossiê
        </button>
      </div>

      <div class="triage-protocol-box glass-panel">
        <h4 class="mono">TALOS PROTOCOL</h4>
        <p>A promoção deste evento confirma a vinculação. O sistema criará imediatamente uma tarefa de extração cognitiva via Cogitum para computar os prazos fatais e os atos intimados.</p>
      </div>
    </div>
  </div>
{/if}

<style>
  .triage-grid {
    display: grid;
    grid-template-columns: 300px 1fr 340px;
    gap: 1.5rem;
    height: calc(100vh - 90px - 4rem);
    overflow: hidden;
  }

  .queue-sidebar {
    display: flex;
    flex-direction: column;
    padding: 1rem;
    overflow: hidden;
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
    font-size: 0.75rem;
    font-weight: 700;
    letter-spacing: 0.05em;
  }

  .badge {
    background: var(--accent-violet-glow);
    border: 1px solid rgba(138, 43, 226, 0.3);
    padding: 0.15rem 0.5rem;
    border-radius: var(--radius-full);
    font-size: 0.7rem;
    color: var(--text-primary);
    font-weight: 700;
  }

  .queue-list {
    flex: 1;
    overflow-y: auto;
    display: flex;
    flex-direction: column;
    gap: 0.75rem;
    padding-right: 0.25rem;
  }

  .queue-item {
    text-align: left;
    background: rgba(255, 255, 255, 0.01) !important;
    padding: 0.85rem !important;
    border-radius: var(--radius-md) !important;
    cursor: pointer;
    transition: background var(--transition-fast) !important;
  }

  .queue-item:hover {
    background: rgba(255, 255, 255, 0.03) !important;
  }

  .queue-item.active {
    background: rgba(255, 255, 255, 0.05) !important;
    border-color: var(--accent-violet) !important;
    box-shadow: 0 0 10px var(--accent-violet-glow) !important;
  }

  .item-meta {
    display: flex;
    justify-content: space-between;
    font-size: 0.65rem;
    color: var(--text-muted);
    margin-bottom: 0.25rem;
  }

  .item-subject {
    font-size: 0.8rem;
    font-weight: 600;
    line-height: 1.35;
    color: var(--text-primary);
    margin: 0;
    display: -webkit-box;
    -webkit-line-clamp: 2;
    -webkit-box-orient: vertical;
    overflow: hidden;
  }

  .item-confidence {
    display: flex;
    align-items: center;
    gap: 0.35rem;
    margin-top: 0.5rem;
    font-size: 0.65rem;
  }

  .confidence-label {
    color: var(--text-muted);
  }

  .confidence-val {
    font-weight: 700;
  }

  .sidebar-footer {
    padding-top: 0.75rem;
    border-top: 1px solid var(--glass-border);
    margin-top: 1rem;
    font-size: 0.65rem;
    color: var(--text-muted);
    text-align: center;
  }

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
    color: var(--text-secondary);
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

  .action-sidebar {
    display: flex;
    flex-direction: column;
    padding: 1.25rem;
  }

  .action-form {
    display: flex;
    flex-direction: column;
    gap: 1.5rem;
    margin-top: 1rem;
  }

  .section-label {
    font-size: 0.65rem;
    color: var(--text-muted);
    letter-spacing: 0.05em;
    display: block;
    margin-bottom: 0.5rem;
  }

  .confidence-breakdown {
    padding: 1rem;
  }

  .breakdown-label {
    font-size: 0.65rem;
    color: var(--text-muted);
    letter-spacing: 0.05em;
    display: block;
    margin-bottom: 0.5rem;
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
    background: rgba(255, 255, 255, 0.05);
    border-radius: var(--radius-full);
    overflow: hidden;
  }

  .gauge-bar {
    height: 100%;
    border-radius: var(--radius-full);
    box-shadow: 0 0 8px rgba(255, 255, 255, 0.15);
  }

  .gauge-number {
    font-size: 0.9rem;
    font-weight: 700;
  }

  .breakdown-desc {
    font-size: 0.72rem;
    color: var(--text-secondary);
    line-height: 1.4;
    margin: 0;
  }

  .promote-btn {
    background: linear-gradient(135deg, var(--accent-violet) 0%, hsla(263, 70%, 40%, 0.8) 100%);
    border: 1px solid rgba(255, 255, 255, 0.1);
    color: var(--text-primary);
    padding: 0.85rem;
    border-radius: var(--radius-md);
    font-weight: 600;
    font-size: 0.9rem;
    cursor: pointer;
    transition: transform var(--transition-fast), box-shadow var(--transition-fast);
  }

  .promote-btn:hover:not(:disabled) {
    box-shadow: 0 0 15px var(--accent-violet-glow);
  }

  .promote-btn:disabled {
    opacity: 0.4;
    cursor: not-allowed;
  }

  .triage-protocol-box {
    margin-top: auto;
    padding: 1rem;
    background: rgba(255, 255, 255, 0.01);
  }

  .triage-protocol-box h4 {
    font-size: 0.7rem;
    font-weight: 700;
    margin: 0 0 0.35rem 0;
    color: var(--accent-gold);
    letter-spacing: 0.05em;
  }

  .triage-protocol-box p {
    font-size: 0.7rem;
    color: var(--text-secondary);
    line-height: 1.4;
    margin: 0;
  }

  .empty-container {
    height: 100%;
    display: flex;
    flex-direction: column;
    justify-content: center;
    align-items: center;
    text-align: center;
    max-width: 500px;
    margin: 0 auto;
  }

  .empty-graphic {
    font-size: 4rem;
    margin-bottom: 1.5rem;
    animation: float 4s ease-in-out infinite;
  }

  .empty-container h2 {
    font-size: 1.5rem;
    font-weight: 600;
    margin-bottom: 0.5rem;
  }

  .empty-container p {
    font-size: 0.9rem;
    color: var(--text-secondary);
    line-height: 1.5;
  }

  @keyframes float {
    0%, 100% { transform: translateY(0); }
    50% { transform: translateY(-10px); }
  }
</style>
