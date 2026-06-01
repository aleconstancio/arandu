<script lang="ts">
  import { onMount } from 'svelte';
  import { Badge, PageLoading } from '@thoth/bindrunes';
  import { toast } from 'svelte-sonner';
  import { useSocialEvents } from '$lib/composables/useSocialEvents.svelte';
  import DocumentViewer from '$lib/components/DocumentViewer.svelte';
  import PromotionGate from '$lib/components/PromotionGate.svelte';

  const socialEvents = useSocialEvents();

  onMount(() => socialEvents.load());

  let selectedId = $state<string>();

  let activeEvent = $derived(socialEvents.events.find((e: any) => e.id === selectedId) || socialEvents.events[0]);
  let activeIndex = $derived(socialEvents.events.findIndex((e: any) => e.id === selectedId));

  async function handlePromote(processoIdInput: string) {
    if (!processoIdInput) {
      toast.error('Número CNJ é obrigatório.');
      return;
    }
    try {
      await socialEvents.promote(selectedId || socialEvents.events[0]?.id, processoIdInput);
      if (socialEvents.events.length > 0) {
        selectedId = socialEvents.events[0].id;
      }
    } catch (err) {
      toast.error('Erro ao promover evento: ' + (err instanceof Error ? err.message : 'Erro desconhecido'));
    }
  }

  // Keyboard navigation J (down) and K (up)
  onMount(() => {
    const handleKeys = (e: KeyboardEvent) => {
      if (socialEvents.events.length === 0) return;
      if (document.activeElement?.tagName === 'INPUT') return;
      if (e.key === 'j') {
        const nextIndex = (activeIndex + 1) % socialEvents.events.length;
        selectedId = socialEvents.events[nextIndex].id;
      } else if (e.key === 'k') {
        const prevIndex = (activeIndex - 1 + socialEvents.events.length) % socialEvents.events.length;
        selectedId = socialEvents.events[prevIndex].id;
      }
    };
    window.addEventListener('keydown', handleKeys);
    return () => window.removeEventListener('keydown', handleKeys);
  });

  $effect(() => {
    if (socialEvents.events.length > 0 && !selectedId) {
      selectedId = socialEvents.events[0].id;
    }
  });
</script>

{#if socialEvents.loading}
  <PageLoading type="table" rows={6} />
{:else if socialEvents.events.length === 0}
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
        <span class="badge mono">{socialEvents.events.length}</span>
      </div>

      <div class="queue-list">
        {#each socialEvents.events as event}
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
              <span class="confidence-val mono" style="color: {event.confianca > 80 ? 'var(--success)' : event.confianca > 50 ? 'var(--state-warning)' : 'var(--destructive)'}">{event.confianca}%</span>
            </div>
          </button>
        {/each}
      </div>
      
      <div class="sidebar-footer mono">
        Press J/K to navigate queue
      </div>
    </div>

    <!-- Center Panel: Raw Legal Document Content -->
    {#if activeEvent}
      <DocumentViewer event={activeEvent} />
    {/if}

    <!-- Right Panel: Promotion Action Gate -->
    {#if activeEvent}
      <PromotionGate event={activeEvent} onPromote={handlePromote} />
    {/if}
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
    background: oklch(from var(--primary) l c h / 0.2);
    border: 1px solid rgba(138, 43, 226, 0.3);
    padding: 0.15rem 0.5rem;
    border-radius: var(--radius-full);
    font-size: 0.7rem;
    color: var(--foreground);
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
    padding: 0.85rem 1rem !important;
    border-radius: var(--radius-md) !important;
    border-left: 3px solid transparent !important;
    cursor: pointer;
    transition: 
      border-color var(--duration-fluid, 250ms), 
      background-color var(--duration-fluid, 250ms), 
      box-shadow var(--duration-fluid, 250ms), 
      transform var(--duration-snappy, 150ms) !important;
  }

  .queue-item:hover {
    background: rgba(255, 255, 255, 0.03) !important;
    transform: translateX(2px);
  }

  .queue-item.active {
    background: rgba(255, 255, 255, 0.05) !important;
    border-color: oklch(from var(--primary) l c h / 0.3) !important;
    border-left: 3px solid var(--primary) !important;
    box-shadow: 
      0 10px 20px -8px oklch(from var(--primary) l c h / 0.12),
      0 0 12px -3px oklch(from var(--primary) l c h / 0.06) !important;
  }

  .item-meta {
    display: flex;
    justify-content: space-between;
    font-size: 0.65rem;
    color: var(--muted-foreground);
    margin-bottom: 0.35rem;
  }

  .item-subject {
    font-size: 0.82rem;
    font-weight: 600;
    line-height: 1.4;
    color: var(--foreground);
    margin: 0;
    display: -webkit-box;
    -webkit-line-clamp: 2;
    -webkit-box-orient: vertical;
    overflow: hidden;
    letter-spacing: 0.01em;
  }

  .item-confidence {
    display: flex;
    align-items: center;
    gap: 0.35rem;
    margin-top: 0.5rem;
    font-size: 0.65rem;
  }

  .confidence-label {
    color: var(--muted-foreground);
    letter-spacing: 0.02em;
  }

  .confidence-val {
    font-weight: 700;
    letter-spacing: 0.02em;
    text-shadow: 0 0 8px oklch(from currentColor l c h / 0.15);
  }

  .sidebar-footer {
    padding-top: 0.75rem;
    border-top: 1px solid var(--glass-border);
    margin-top: 1rem;
    font-size: 0.65rem;
    color: var(--muted-foreground);
    text-align: center;
    letter-spacing: 0.08em;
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
    color: var(--muted-foreground);
    line-height: 1.5;
  }

  @keyframes float {
    0%, 100% { transform: translateY(0); }
    50% { transform: translateY(-10px); }
  }
</style>
