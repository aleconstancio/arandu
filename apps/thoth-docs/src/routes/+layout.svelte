<script lang="ts">
  import '../app.css';
  import { AppProvider } from '@thoth/ui';
  let { children } = $props();
</script>

<AppProvider>
  {@render children()}
</AppProvider>
