<script lang="ts">
  import '../app.css';
  import { AppProvider, ErrorBoundary } from '@thoth/ui';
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
    background: radial-gradient(circle at 50% 0%, oklch(from var(--primary) l 0.3 h / 0.05), transparent 70%);
  }
</style>
