<script lang="ts">
  import '@thoth/ui/styles/tokens.css';
  let { children } = $props();
</script>

<svelte:head>
  <title>Talos Agent | Cognitive Gateway</title>
</svelte:head>

<div class="app-root">
  {@render children()}
</div>

<style>
  :global(body) {
    background-color: var(--bg-primary);
    color: var(--text-primary);
    font-family: var(--font-sans);
    margin: 0;
    padding: 0;
  }

  .app-root {
    min-height: 100vh;
    display: flex;
    flex-direction: column;
    background: radial-gradient(circle at 50% 0%, hsla(263, 70%, 50%, 0.05), transparent 70%);
  }
</style>
