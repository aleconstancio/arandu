<script lang="ts">
  import type { Snippet } from 'svelte';

  interface Props {
    children?: Snippet;
    class?: string;
    interactive?: boolean;
    onclick?: (event: MouseEvent) => void;
    [key: string]: any;
  }

  let { children, class: className = '', interactive = false, onclick, ...rest }: Props = $props();
</script>

<div 
  class="glass-panel {interactive ? 'glass-interactive' : ''} {className}" 
  {onclick}
  role={interactive ? "button" : undefined}
  tabindex={interactive ? 0 : undefined}
  onkeydown={interactive && onclick ? (e) => { if (e.key === 'Enter' || e.key === ' ') { e.preventDefault(); onclick(e as any); } } : undefined}
  {...rest}
>
  {@render children?.()}
</div>

<style>
  div {
    padding: 1.5rem;
    box-sizing: border-box;
  }
</style>
