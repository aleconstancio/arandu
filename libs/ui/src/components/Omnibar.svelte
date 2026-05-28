<script lang="ts">
  import { onMount } from 'svelte';
  import GlassCard from './GlassCard.svelte';

  interface Option {
    id: string;
    label: string;
    description?: string;
    category?: string;
    action: () => void;
  }

  interface Props {
    placeholder?: string;
    options?: Option[];
    isOpen?: boolean;
    onClose?: () => void;
  }

  let { 
    placeholder = 'Search commands, routes, memory...', 
    options = [], 
    isOpen = $bindable(false),
    onClose
  }: Props = $props();

  let searchQuery = $state('');
  let selectedIndex = $state(0);

  let filteredOptions = $derived.by(() => {
    if (!searchQuery) return options;
    const query = searchQuery.toLowerCase();
    return options.filter(opt => 
      opt.label.toLowerCase().includes(query) || 
      opt.description?.toLowerCase().includes(query) ||
      opt.category?.toLowerCase().includes(query)
    );
  });

  onMount(() => {
    const handleKeyDown = (e: KeyboardEvent) => {
      if (e.key === 'k' && (e.metaKey || e.ctrlKey)) {
        e.preventDefault();
        isOpen = !isOpen;
      }
      if (e.key === 'Escape' && isOpen) {
        isOpen = false;
        onClose?.();
      }
    };
    window.addEventListener('keydown', handleKeyDown);
    return () => window.removeEventListener('keydown', handleKeyDown);
  });

  $effect(() => {
    if (filteredOptions.length > 0 && selectedIndex >= filteredOptions.length) {
      selectedIndex = 0;
    }
  });

  function handleKeyDown(e: KeyboardEvent) {
    if (!isOpen) return;
    if (e.key === 'ArrowDown') {
      e.preventDefault();
      selectedIndex = (selectedIndex + 1) % filteredOptions.length;
    } else if (e.key === 'ArrowUp') {
      e.preventDefault();
      selectedIndex = (selectedIndex - 1 + filteredOptions.length) % filteredOptions.length;
    } else if (e.key === 'Enter') {
      e.preventDefault();
      if (filteredOptions[selectedIndex]) {
        filteredOptions[selectedIndex].action();
        isOpen = false;
        onClose?.();
      }
    }
  }
</script>

{#if isOpen}
  <!-- Backdrop -->
  <div class="omnibar-backdrop" onclick={() => { isOpen = false; onClose?.(); }} role="presentation">
    <div class="omnibar-container" onclick={(e) => e.stopPropagation()} role="presentation" onkeydown={handleKeyDown}>
      <GlassCard class="omnibar-card animate-pulse-glow">
        <div class="omnibar-header">
          <svg class="search-icon" xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><circle cx="11" cy="11" r="8"></circle><line x1="21" y1="21" x2="16.65" y2="16.65"></line></svg>
          <input 
            type="text" 
            bind:value={searchQuery} 
            {placeholder} 
            class="omnibar-input"
            autofocus
          />
          <kbd class="shortcut-badge">ESC</kbd>
        </div>

        {#if filteredOptions.length > 0}
          <div class="options-list">
            {#each filteredOptions as option, index}
              <div 
                class="option-item {index === selectedIndex ? 'selected' : ''}" 
                onclick={() => { option.action(); isOpen = false; onClose?.(); }}
                role="button"
                tabindex={0}
                onmouseenter={() => selectedIndex = index}
              >
                <div class="option-details">
                  <span class="option-label">{option.label}</span>
                  {#if option.description}
                    <span class="option-description">{option.description}</span>
                  {/if}
                </div>
                {#if option.category}
                  <span class="option-category">{option.category}</span>
                {/if}
              </div>
            {/each}
          </div>
        {:else}
          <div class="empty-state">
            No results found for "{searchQuery}"
          </div>
        {/if}
      </GlassCard>
    </div>
  </div>
{/if}

<style>
  .omnibar-backdrop {
    position: fixed;
    top: 0;
    left: 0;
    width: 100vw;
    height: 100vh;
    background: rgba(0, 0, 0, 0.75);
    backdrop-filter: blur(8px);
    z-index: 9999;
    display: flex;
    justify-content: center;
    align-items: flex-start;
    padding-top: 10vh;
  }

  .omnibar-container {
    width: 100%;
    max-width: 650px;
    padding: 0 1rem;
    box-sizing: border-box;
  }

  :global(.omnibar-card) {
    padding: 0.5rem !important;
    background: rgba(10, 10, 12, 0.9) !important;
    border: 1px solid rgba(255, 255, 255, 0.12) !important;
  }

  .omnibar-header {
    display: flex;
    align-items: center;
    gap: 0.75rem;
    padding: 0.75rem 1rem;
    border-bottom: 1px solid rgba(255, 255, 255, 0.08);
  }

  .search-icon {
    width: 1.25rem;
    height: 1.25rem;
    color: var(--text-secondary);
  }

  .omnibar-input {
    flex: 1;
    background: transparent;
    border: none;
    outline: none;
    color: var(--text-primary);
    font-size: 1.1rem;
    font-family: var(--font-sans);
  }

  .shortcut-badge {
    background: var(--bg-tertiary);
    border: 1px solid var(--glass-border);
    padding: 0.2rem 0.4rem;
    border-radius: var(--radius-sm);
    font-size: 0.7rem;
    color: var(--text-muted);
    font-weight: 600;
  }

  .options-list {
    max-height: 350px;
    overflow-y: auto;
    padding: 0.5rem;
    display: flex;
    flex-direction: column;
    gap: 0.25rem;
  }

  .option-item {
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: 0.75rem 1rem;
    border-radius: var(--radius-md);
    cursor: pointer;
    transition: background-color var(--transition-fast);
    outline: none;
  }

  .option-item.selected {
    background: rgba(255, 255, 255, 0.06);
    border-left: 3px solid var(--accent-violet);
    padding-left: calc(1rem - 3px);
  }

  .option-details {
    display: flex;
    flex-direction: column;
  }

  .option-label {
    font-weight: 500;
    font-size: 0.95rem;
    color: var(--text-primary);
  }

  .option-description {
    font-size: 0.8rem;
    color: var(--text-secondary);
    margin-top: 0.15rem;
  }

  .option-category {
    font-size: 0.75rem;
    color: var(--accent-gold);
    text-transform: uppercase;
    letter-spacing: 0.05em;
    font-weight: 600;
    background: hsla(43, 96%, 56%, 0.1);
    padding: 0.15rem 0.4rem;
    border-radius: var(--radius-sm);
  }

  .empty-state {
    padding: 2rem;
    text-align: center;
    color: var(--text-muted);
    font-size: 0.95rem;
  }
</style>
