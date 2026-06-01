<script lang="ts">
  import { Card, Input, Button } from '@thoth/bindrunes';
  import { api } from '$lib/api';
  import { toast } from 'svelte-sonner';

  let email = $state('');
  let loading = $state(false);
  let sent = $state(false);

  async function handleSubmit(e: SubmitEvent) {
    e.preventDefault();
    loading = true;
    try {
      await api.post('/api/auth/forgot-password', { email });
      sent = true;
      toast.success('Check your email for reset instructions.');
    } catch (err) {
      toast.error(err instanceof Error ? err.message : 'Failed to send email.');
    } finally { loading = false; }
  }
</script>

<div class="flex min-h-screen items-center justify-center p-4">
  <Card variant="glass" class="!p-10 max-w-[420px] w-full">
    <div class="text-center mb-8">
      <h1 class="text-2xl font-bold m-0" style="color: var(--foreground);">Forgot Password</h1>
      <p class="text-sm mt-1" style="color: var(--muted-foreground);">
        {sent ? 'Check your email for reset instructions.' : "Enter your email and we'll send you a reset link."}
      </p>
    </div>
    {#if !sent}
      <form onsubmit={handleSubmit} class="flex flex-col gap-5">
        <Input name="email" type="email" label="Email" placeholder="you@example.com" bind:value={email} />
        <Button type="submit" fullWidth class="mt-2" {loading}>Send Reset Link</Button>
      </form>
    {:else}
      <Button href="/" fullWidth>Back to Sign In</Button>
    {/if}
    <p class="text-center text-sm mt-6" style="color: var(--muted-foreground);">
      <a href="/" style="color: var(--primary);">Back to Sign In</a>
    </p>
  </Card>
</div>
