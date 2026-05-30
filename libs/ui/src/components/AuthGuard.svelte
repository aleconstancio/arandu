<script lang="ts">
  import { createAuth, type AuthStorage } from '../utils/createAuth.svelte.ts';
  import Button from './Button.svelte';

  let {
    storage = undefined as AuthStorage | undefined,
    redirectTo = '/login',
    children,
  }: {
    storage?: AuthStorage;
    redirectTo?: string;
    children?: import('svelte').Snippet;
  } = $props();

  const auth = createAuth({ storage });

  // Redirect on mount if not authenticated
  $effect(() => {
    if (!auth.isAuthenticated && typeof window !== 'undefined') {
      window.location.href = redirectTo;
    }
  });
</script>

{#if auth.isAuthenticated}
  {@render children?.()}
{/if}
