<script lang="ts">
  import '../app.css';
  import { AppProvider, ThemeToggle } from 'bindrunes';
  import { categories, type ComponentCategory } from './components';
  import { Menu, X } from 'lucide-svelte';

  let { children } = $props();
  let sidebarOpen = $state(false);

  function scrollTo(id: string) {
    sidebarOpen = false;
    const el = document.getElementById(id);
    if (el) el.scrollIntoView({ behavior: 'smooth' });
  }
</script>

<AppProvider>
  <div class="flex min-h-screen">
    <!-- Mobile overlay -->
    {#if sidebarOpen}
      <div
        class="fixed inset-0 z-40 bg-black/50 md:hidden"
        onclick={() => sidebarOpen = false}
      ></div>
    {/if}

    <!-- Sidebar -->
    <aside
      class="fixed md:sticky top-0 z-50 h-screen w-64 shrink-0 overflow-y-auto border-r p-4 transition-transform md:translate-x-0"
      class:-translate-x-full={!sidebarOpen}
      style="border-color: var(--border); background: var(--background);"
    >
      <div class="flex items-center justify-between mb-6">
        <a href="/" class="text-lg font-bold">bindrunes</a>
        <button
          class="md:hidden p-1 rounded cursor-pointer"
          onclick={() => sidebarOpen = false}
          style="color: var(--muted-foreground);"
        >
          <X size={18} />
        </button>
      </div>

      <nav class="space-y-6">
        {#each categories as category}
          <div>
            <p class="text-xs font-semibold uppercase tracking-wider mb-2" style="color: var(--muted-foreground);">
              {category.label}
            </p>
            <div class="space-y-1">
              {#each category.items as item}
                <button
                  onclick={() => scrollTo(item.id)}
                  class="block w-full text-left px-2 py-1.5 text-sm rounded transition-colors cursor-pointer"
                  style="color: var(--muted-foreground);"
                  onmouseenter={(e) => e.currentTarget.style.background = 'var(--muted)'}
                  onmouseleave={(e) => e.currentTarget.style.background = 'transparent'}
                >
                  {item.label}
                </button>
              {/each}
            </div>
          </div>
        {/each}
      </nav>

      <div class="mt-6 pt-4 border-t" style="border-color: var(--border);">
        <ThemeToggle />
      </div>
    </aside>

    <!-- Main -->
    <div class="flex-1 min-w-0">
      <!-- Mobile header -->
      <div class="sticky top-0 z-30 flex items-center gap-3 border-b px-4 py-3 md:hidden" style="border-color: var(--border); background: var(--background);">
        <button onclick={() => sidebarOpen = true} class="p-1 rounded cursor-pointer" style="color: var(--muted-foreground);">
          <Menu size={20} />
        </button>
        <span class="font-semibold">bindrunes</span>
      </div>

      <div class="p-4 md:p-8">
        {@render children()}
      </div>
    </div>
  </div>
</AppProvider>
