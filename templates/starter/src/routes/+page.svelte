<script lang="ts">
  import { Card, Input, Button } from '@thoth/bindrunes';
  import { api, auth } from '$lib/api';
  import { goto } from '$app/navigation';
  import { toast } from 'svelte-sonner';

  let email = $state('');
  let password = $state('');
  let error = $state('');
  let loading = $state(false);

  async function handleLogin(e: SubmitEvent) {
    e.preventDefault();
    error = '';

    if (!email || !password) {
      error = 'Please fill in all fields.';
      return;
    }

    loading = true;

    try {
      const resp = await api.post<{ token: string }>('/api/auth/login', { email, password });
      auth.login(resp.token);
      toast.success('Login successful.');
      goto('/dashboard');
    } catch (err) {
      const message = err instanceof Error ? err.message : 'Login failed.';
      error = message;
      toast.error(message);
    } finally {
      loading = false;
    }
  }
</script>

<div class="flex min-h-screen items-center justify-center p-4">
  <Card variant="glass" class="!p-10 max-w-[420px] w-full">
    <div class="text-center mb-8">
      <h1 class="text-2xl font-bold m-0" style="color: var(--foreground);">Welcome</h1>
      <p class="text-sm mt-1" style="color: var(--muted-foreground);">Sign in to your account</p>
    </div>

    <form onsubmit={handleLogin} class="flex flex-col gap-5">
      <Input
        name="email"
        type="email"
        label="Email"
        placeholder="you@example.com"
        bind:value={email}
      />

      <Input
        name="password"
        type="password"
        label="Password"
        placeholder="••••••••"
        bind:value={password}
        {error}
      />

      <Button type="submit" fullWidth class="mt-2" {loading}>
        Sign In
      </Button>
    </form>

    <p class="text-center text-sm mt-4" style="color: var(--muted-foreground);">
      Don't have an account? <a href="/register" style="color: var(--primary);">Sign up</a>
    </p>
    <p class="text-center text-sm mt-2" style="color: var(--muted-foreground);">
      <a href="/forgot-password" style="color: var(--primary);">Forgot password?</a>
    </p>
  </Card>
</div>
