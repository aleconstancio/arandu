<script lang="ts">
  import { AppProvider, ErrorBoundary } from '@thoth/ui';
  let { children } = $props();
</script>

<AppProvider>
  <ErrorBoundary>
    <div class="flex min-h-screen flex-col">
      {@render children()}
    </div>
  </ErrorBoundary>
</AppProvider>
