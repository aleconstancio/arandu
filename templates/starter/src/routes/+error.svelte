<script lang="ts">
  import { Button, Card } from '@thoth/ui';
  import { page } from '$app/stores';

  let status = $derived($page.status);
  let message = $derived(
    status === 404 ? 'Page not found.' : 'An unexpected error occurred.'
  );
</script>

<div class="flex min-h-screen items-center justify-center p-4">
  <Card variant="glass" class="!p-10 max-w-[420px] w-full text-center">
    <h1 class="text-4xl font-bold">{status}</h1>
    <p class="text-muted-foreground mt-2">{message}</p>
    <div class="mt-6">
      <a href="/"><Button>Go Home</Button></a>
    </div>
  </Card>
</div>
