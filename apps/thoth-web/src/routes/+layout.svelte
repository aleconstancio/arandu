<script lang="ts">
  import '../app.css';
  import { AppProvider, ErrorBoundary } from '@thoth/bindrunes';
  let { children } = $props();
</script>

<svelte:head>
  <title>Talos Agent | Cognitive Gateway</title>
</svelte:head>

<AppProvider>
  <ErrorBoundary>
    <div class="app-root">
      {@render children()}
    </div>
  </ErrorBoundary>
</AppProvider>

<style>
  .app-root {
    min-height: 100vh;
    display: flex;
    flex-direction: column;
    background: var(--background);
    position: relative;
    overflow-x: hidden;
  }
</style>
