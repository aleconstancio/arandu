<script lang="ts">
  import { Button, Card, Badge } from '@thoth/@thoth/bindrunes';
  import { components, categories } from '$lib/data/components';
  import { ArrowRight, Palette, Layers, Zap } from 'lucide-svelte';
</script>

<svelte:head><title>@thoth/bindrunes — Component Library & Scaffold</title></svelte:head>

<div class="space-y-12">
  <header class="space-y-4">
    <h1 class="text-4xl font-bold tracking-tight" style="color: var(--foreground);">@thoth/bindrunes</h1>
    <p class="text-lg max-w-2xl" style="color: var(--muted-foreground);">
      A full-scaffold design system for building B2B AI-agent dashboards. 60 components, 18 composables, 7 theme presets.
    </p>
    <div class="flex flex-wrap gap-2">
      <Badge variant="primary">Svelte 5</Badge>
      <Badge variant="primary">Tailwind v4</Badge>
      <Badge variant="primary">OKLCH tokens</Badge>
      <Badge variant="primary">Glassmorphism</Badge>
    </div>
  </header>

  <div class="grid grid-cols-1 md:grid-cols-3 gap-4">
    <Card variant="glass" class="p-6">
      <Layers size={24} style="color: var(--primary);" />
      <h3 class="text-lg font-semibold mt-3" style="color: var(--foreground);">Components</h3>
      <p class="text-sm mt-1" style="color: var(--muted-foreground);">{components.length} components across foundation, forms, feedback, overlays, navigation, and data visualization.</p>
      <a href="/components/button" class="inline-flex items-center gap-1 text-sm mt-3" style="color: var(--primary);">
        Browse components <ArrowRight size={14} />
      </a>
    </Card>

    <Card variant="glass" class="p-6">
      <Zap size={24} style="color: var(--accent);" />
      <h3 class="text-lg font-semibold mt-3" style="color: var(--foreground);">Composables</h3>
      <p class="text-sm mt-1" style="color: var(--muted-foreground);">Data fetching, form validation, table state, wizard flows, toast notifications, theme switching — all reactive via Svelte 5 runes.</p>
      <a href="/components/create-query" class="inline-flex items-center gap-1 text-sm mt-3" style="color: var(--accent);">
        Explore composables <ArrowRight size={14} />
      </a>
    </Card>

    <Card variant="glass" class="p-6">
      <Palette size={24} style="color: var(--success);" />
      <h3 class="text-lg font-semibold mt-3" style="color: var(--foreground);">Themes</h3>
      <p class="text-sm mt-1" style="color: var(--muted-foreground);">7 built-in OKLCH presets with runtime switching, theme builder API, and high-contrast accessibility mode.</p>
      <a href="/components/create-theme" class="inline-flex items-center gap-1 text-sm mt-3" style="color: var(--success);">
        View themes <ArrowRight size={14} />
      </a>
    </Card>
  </div>

  <div>
    <h2 class="text-2xl font-bold mb-4" style="color: var(--foreground);">Quick Start</h2>
    <Card variant="glass" class="p-6">
      <div class="space-y-4 text-sm" style="color: var(--muted-foreground);">
        <div>
          <p class="font-semibold mb-1" style="color: var(--foreground);">1. Install</p>
          <code class="block px-3 py-2 rounded text-xs mono" style="background: var(--muted);">bun add @thoth/bindrunes</code>
        </div>
        <div>
          <p class="font-semibold mb-1" style="color: var(--foreground);">2. Add to app.css</p>
          <code class="block px-3 py-2 rounded text-xs mono whitespace-pre" style="background: var(--muted);">@import "tailwindcss";
@import "@thoth/@thoth/bindrunes/styles/global.css";
@import "@thoth/@thoth/bindrunes/styles/themes/dracula.css";</code>
        </div>
        <div>
          <p class="font-semibold mb-1" style="color: var(--foreground);">3. Wrap your app</p>
          <code class="block px-3 py-2 rounded text-xs mono whitespace-pre" style="background: var(--muted);">{`<script lang="ts">
  import { AppProvider } from '@thoth/@thoth/bindrunes';
</script>

<AppProvider>
  {@render children()}
</AppProvider>`}</code>
        </div>
      </div>
    </Card>
  </div>

  <div>
    <h2 class="text-2xl font-bold mb-4" style="color: var(--foreground);">All Components</h2>
    <div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-3">
      {#each components as comp}
        <a href="/components/{comp.slug}" class="block p-4 rounded-[--radius] border transition-colors hover:border-[--primary]/20" style="border-color: var(--border); background: var(--card);">
          <p class="font-medium text-sm" style="color: var(--foreground);">{comp.label}</p>
          <p class="text-xs mt-1 line-clamp-2" style="color: var(--muted-foreground);">{comp.description}</p>
          <Badge class="mt-2" variant="secondary">{comp.category}</Badge>
        </a>
      {/each}
    </div>
  </div>
</div>
