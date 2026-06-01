<script lang="ts">
  import { page } from '$app/stores';
  import { Button, Card } from '@thoth/bindrunes';

  let is404 = $derived($page.status === 404);
</script>

<div class="flex min-h-screen items-center justify-center p-4">
  <Card variant="glass" class="!p-10 max-w-[420px] w-full text-center">
    <div class="mb-6">
      {#if is404}
        <p class="text-6xl font-bold" style="color: var(--primary);">404</p>
        <h1 class="text-2xl font-bold mt-2" style="color: var(--foreground);">Page Not Found</h1>
        <p class="text-sm mt-2" style="color: var(--muted-foreground);">
          The page you're looking for doesn't exist or has been moved.
        </p>
      {:else}
        <h1 class="text-2xl font-bold" style="color: var(--foreground);">Oops</h1>
        <p class="text-sm mt-2" style="color: var(--muted-foreground);">
          {$page.error?.message || 'An unexpected error occurred.'}
        </p>
      {/if}
    </div>
    <Button href="/dashboard">Go to Dashboard</Button>
  </Card>
</div>
