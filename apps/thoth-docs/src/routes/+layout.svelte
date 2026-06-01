<script lang="ts">
  import '../app.css';
  import { AppProvider, ThemeToggle } from '@thoth/@thoth/bindrunes';
  import { categories, components } from '$lib/data/components';
  import { Menu, X, BookOpen, Layers } from 'lucide-svelte';

  let { children } = $props();
  let sidebarOpen = $state(false);
  let expandedCategory = $state('');

  function toggleCategory(cat: string) {
    expandedCategory = expandedCategory === cat ? '' : cat;
  }
</script>

<svelte:head>
  <title>@thoth/bindrunes — Documentation</title>
  <meta name="description" content="Svelte 5 component library & scaffold for B2B AI-agent dashboards" />
</svelte:head>

<AppProvider>
  <div class="flex min-h-screen">
    <!-- Mobile overlay -->
    {#if sidebarOpen}
      <div class="fixed inset-0 z-40 bg-black/50 md:hidden" onclick={() => sidebarOpen = false}></div>
    {/if}

    <!-- Sidebar -->
    <aside
      class="fixed md:sticky top-0 z-50 h-screen w-64 shrink-0 overflow-y-auto border-r p-4 transition-transform md:translate-x-0"
      class:-translate-x-full={!sidebarOpen}
      style="border-color: var(--border); background: var(--background);"
    >
      <div class="flex items-center justify-between mb-6">
        <a href="/" class="text-lg font-bold" style="color: var(--foreground);">@thoth/bindrunes</a>
        <button class="md:hidden p-1 rounded cursor-pointer" onclick={() => sidebarOpen = false} style="color: var(--muted-foreground);">
          <X size={18} />
        </button>
      </div>

      <nav class="space-y-1">
        <a href="/" class="flex items-center gap-2 px-2 py-1.5 text-sm rounded transition-colors" style="color: var(--muted-foreground);">
          <BookOpen size={16} /> Home
        </a>
        <a href="/guides" class="flex items-center gap-2 px-2 py-1.5 text-sm rounded transition-colors" style="color: var(--muted-foreground);">
          <Layers size={16} /> Architecture Guide
        </a>

        <div class="pt-4">
          <p class="text-xs font-semibold uppercase tracking-wider px-2 mb-2" style="color: var(--muted-foreground);">Components</p>
          {#each categories as cat}
            <div>
              <button
                onclick={() => toggleCategory(cat)}
                class="flex items-center justify-between w-full px-2 py-1.5 text-sm rounded transition-colors cursor-pointer"
                style="color: var(--muted-foreground);"
              >
                {cat}
                <svg class="h-3 w-3 transition-transform" class:rotate-90={expandedCategory === cat} fill="none" viewBox="0 0 24 24" stroke="currentColor">
                  <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 5l7 7-7 7" />
                </svg>
              </button>
              {#if expandedCategory === cat}
                <div class="ml-3 space-y-0.5">
                  {#each components.filter(c => c.category === cat) as comp}
                    <a
                      href="/components/{comp.slug}"
                      class="block px-2 py-1 text-sm rounded transition-colors"
                      style="color: var(--muted-foreground);"
                    >
                      {comp.label}
                    </a>
                  {/each}
                </div>
              {/if}
            </div>
          {/each}
        </div>
      </nav>

      <div class="mt-6 pt-4 border-t" style="border-color: var(--border);">
        <ThemeToggle />
      </div>
    </aside>

    <!-- Main -->
    <div class="flex-1 min-w-0">
      <div class="sticky top-0 z-30 flex items-center gap-3 border-b px-4 py-3 md:hidden" style="border-color: var(--border); background: var(--background);">
        <button onclick={() => sidebarOpen = true} class="p-1 rounded cursor-pointer" style="color: var(--muted-foreground);">
          <Menu size={20} />
        </button>
        <span class="font-semibold">@thoth/bindrunes</span>
      </div>

      <div class="p-4 md:p-8 max-w-4xl">
        {@render children()}
      </div>
    </div>
  </div>
</AppProvider>
