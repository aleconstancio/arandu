<script lang="ts">
  import { onMount } from 'svelte';
  import Card from './Card.svelte';

  type TFunction = (key: string, params?: Record<string, string | number>) => string;

  interface Option {
    id: string;
    label: string;
    description?: string;
    category?: string;
    action: () => void;
  }

  interface Props {
    t?: TFunction;
    placeholder?: string;
    options?: Option[];
    isOpen?: boolean;
    onClose?: () => void;
  }

  let { 
    t = undefined as TFunction | undefined,
    placeholder = t?.('omnibar.Omnibar.placeholder') ?? 'Search commands, routes, memory...', 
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
    document.addEventListener('keydown', handleKeyDown);
    return () => document.removeEventListener('keydown', handleKeyDown);
  });

  function handleOptionClick(option: Option) {
    isOpen = false;
    option.action();
  }
</script>

{#if isOpen}
  <div
    class="omnibar-backdrop"
    role="dialog"
    aria-modal="true"
    onclick={() => { isOpen = false; onClose?.(); }}
  >
    <div
      class="omnibar-container"
      onclick={(e) => e.stopPropagation()}
    >
      <Card variant="glass" padding={false} class="border-primary/20 contain-layout">
        <div class="omnibar-search-wrapper">
          <svg class="search-icon" width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5" stroke-linecap="round" stroke-linejoin="round">
            <circle cx="11" cy="11" r="8" />
            <path d="m21 21-4.3-4.3" />
          </svg>
          <input
            type="text"
            placeholder={placeholder}
            bind:value={searchQuery}
            class="omnibar-input"
            aria-label={t?.('common.search') ?? 'Search'}
            autocomplete="off"
            onclick={(e) => e.stopPropagation()}
          />
        </div>

        {#if filteredOptions.length > 0}
          <div class="options-list" role="listbox">
            {#each filteredOptions as option, i}
              <div
                class="option-item"
                class:selected={i === selectedIndex}
                role="option"
                tabindex="-1"
                onclick={() => handleOptionClick(option)}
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
        {:else if searchQuery}
          <div class="empty-state">
            {t?.('omnibar.Omnibar.noResults', { query: searchQuery }) ?? `No results found for "${searchQuery}"`}
          </div>
        {/if}
      </Card>
    </div>
  </div>
{/if}

<style>
  .omnibar-backdrop {
    position: fixed;
    inset: 0;
    background: rgba(0, 0, 0, 0.75);
    backdrop-filter: blur(8px);
    z-index: var(--z-omnibar, 50);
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

  .omnibar-search-wrapper {
    display: flex;
    align-items: center;
    gap: 0.75rem;
    padding: 0.75rem 1rem;
    border-bottom: 1px solid var(--border, oklch(1 0 0 / 0.08));
  }

  .search-icon {
    flex-shrink: 0;
    color: var(--muted-foreground, oklch(0.55 0.03 280));
  }

  .omnibar-input {
    flex: 1;
    background: transparent;
    border: none;
    outline: none;
    font-size: 1rem;
    font-family: inherit;
    color: var(--foreground, oklch(0.95 0.01 290));
  }

  .omnibar-input::placeholder {
    color: var(--muted-foreground, oklch(0.55 0.03 280));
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
    border-radius: var(--radius, 0.625rem);
    cursor: pointer;
    transition: background-color var(--duration-snappy, 150ms);
    outline: none;
  }

  .option-item.selected,
  .option-item:hover {
    background: oklch(1 0 0 / 0.06);
  }

  .option-item.selected {
    border-left: 3px solid var(--primary, oklch(0.75 0.21 310));
    padding-left: calc(1rem - 3px);
  }

  .option-details {
    display: flex;
    flex-direction: column;
  }

  .option-label {
    font-weight: 500;
    font-size: 0.95rem;
    color: var(--foreground, oklch(0.95 0.01 290));
  }

  .option-description {
    font-size: 0.8rem;
    color: var(--muted-foreground, oklch(0.55 0.03 280));
    margin-top: 0.15rem;
  }

  .option-category {
    font-size: 0.75rem;
    color: var(--primary, oklch(0.75 0.21 310));
    text-transform: uppercase;
    letter-spacing: 0.05em;
    font-weight: 600;
    background: oklch(from var(--primary, oklch(0.75 0.21 310)) l c h / 0.1);
    padding: 0.15rem 0.4rem;
    border-radius: var(--radius, 0.625rem);
  }

  .empty-state {
    padding: 2rem;
    text-align: center;
    color: var(--muted-foreground, oklch(0.55 0.03 280));
    font-size: 0.95rem;
  }
</style>
