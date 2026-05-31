<script lang="ts">
  import { Button, Card } from 'bindrunes';
  import { page } from '$app/stores';
</script>

<div class="flex min-h-screen items-center justify-center p-4">
  <Card variant="glass" class="!p-10 max-w-[420px] w-full text-center">
    <div class="mb-6">
      <h1 class="text-4xl font-bold m-0" style="color: var(--foreground);">Oops</h1>
      <p class="text-sm mt-2" style="color: var(--muted-foreground);">
        Something went wrong. {$page.error?.message || 'An unexpected error occurred.'}
      </p>
    </div>
    <Button href="/" variant="primary">Go Home</Button>
  </Card>
</div>
