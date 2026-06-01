<script lang="ts">
  import { page } from '$app/stores';
  import { Badge, Card, Button } from '@thoth/@thoth/bindrunes';
  import { getComponentBySlug, components } from '$lib/data/components';
  import { ArrowLeft, ArrowRight, Copy, Check } from 'lucide-svelte';

  let slug = $derived($page.params.slug);
  let comp = $derived(getComponentBySlug(slug));
  let copiedIndex = $state<number | null>(null);

  function copyCode(code: string, index: number) {
    navigator.clipboard.writeText(code);
    copiedIndex = index;
    setTimeout(() => { copiedIndex = null; }, 2000);
  }

  let currentIndex = $derived(components.findIndex(c => c.slug === slug));
  let prevComp = $derived(currentIndex > 0 ? components[currentIndex - 1] : null);
  let nextComp = $derived(currentIndex < components.length - 1 ? components[currentIndex + 1] : null);
</script>

<svelte:head>
  <title>{comp?.label ?? 'Not found'} — @thoth/bindrunes</title>
</svelte:head>

{#if comp}
  <div class="space-y-8">
    <!-- Header -->
    <div>
      <div class="flex items-center gap-2 mb-2">
        <Badge variant="secondary">{comp.category}</Badge>
      </div>
      <h1 class="text-3xl font-bold" style="color: var(--foreground);">{comp.label}</h1>
      <p class="text-sm mt-2" style="color: var(--muted-foreground);">{comp.description}</p>
      <code class="inline-block mt-2 px-2 py-1 rounded text-xs mono" style="background: var(--muted); color: var(--muted-foreground);">
        import { '{' }{ comp.label }{'}' } from '{comp.importPath}';
      </code>
    </div>

    <!-- Examples -->
    <div class="space-y-6">
      <h2 class="text-xl font-semibold" style="color: var(--foreground);">Examples</h2>
      {#each comp.examples as example, i}
        <Card variant="glass" class="p-6">
          <h3 class="text-sm font-semibold mb-4" style="color: var(--foreground);">{example.title}</h3>
          <div class="relative">
            <pre class="p-4 rounded text-xs overflow-x-auto mono" style="background: var(--muted); color: var(--foreground);"><code>{example.code}</code></pre>
            <button
              onclick={() => copyCode(example.code, i)}
              class="absolute top-2 right-2 p-1.5 rounded transition-colors cursor-pointer"
              style="color: var(--muted-foreground); background: var(--background);"
            >
              {#if copiedIndex === i}
                <Check size={14} style="color: var(--success);" />
              {:else}
                <Copy size={14} />
              {/if}
            </button>
          </div>
        </Card>
      {/each}
    </div>

    <!-- Props -->
    {#if comp.props.length > 0}
      <div>
        <h2 class="text-xl font-semibold mb-4" style="color: var(--foreground);">Props</h2>
        <div class="overflow-x-auto">
          <table class="w-full text-sm" style="color: var(--foreground);">
            <thead>
              <tr class="border-b" style="border-color: var(--border);">
                <th class="text-left py-2 pr-4 font-semibold">Name</th>
                <th class="text-left py-2 pr-4 font-semibold">Type</th>
                <th class="text-left py-2 pr-4 font-semibold">Default</th>
                <th class="text-left py-2 font-semibold">Description</th>
              </tr>
            </thead>
            <tbody>
              {#each comp.props as prop}
                <tr class="border-b" style="border-color: var(--border);">
                  <td class="py-2 pr-4 mono text-xs" style="color: var(--primary);">{prop.name}</td>
                  <td class="py-2 pr-4 mono text-xs" style="color: var(--muted-foreground);">{prop.type}</td>
                  <td class="py-2 pr-4 mono text-xs" style="color: var(--muted-foreground);">{prop.default ?? '—'}</td>
                  <td class="py-2 text-xs" style="color: var(--muted-foreground);">{prop.description}</td>
                </tr>
              {/each}
            </tbody>
          </table>
        </div>
      </div>
    {/if}

    <!-- Navigation -->
    <div class="flex justify-between pt-4 border-t" style="border-color: var(--border);">
      {#if prevComp}
        <a href="/components/{prevComp.slug}" class="flex items-center gap-1 text-sm" style="color: var(--muted-foreground);">
          <ArrowLeft size={14} /> {prevComp.label}
        </a>
      {:else}
        <div></div>
      {/if}
      {#if nextComp}
        <a href="/components/{nextComp.slug}" class="flex items-center gap-1 text-sm" style="color: var(--muted-foreground);">
          {nextComp.label} <ArrowRight size={14} />
        </a>
      {/if}
    </div>
  </div>
{:else}
  <div class="text-center py-20">
    <h1 class="text-2xl font-bold" style="color: var(--foreground);">Component not found</h1>
    <p class="mt-2" style="color: var(--muted-foreground);">No component matches "{slug}"</p>
    <Button href="/" class="mt-4">Go Home</Button>
  </div>
{/if}
