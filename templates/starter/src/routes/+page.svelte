<script lang="ts">
  import { Card, Input, Button, createApiClient, createAuth } from '@thoth/ui';
  import { goto } from '$app/navigation';
  import { toast } from 'svelte-sonner';

  const auth = createAuth();
  const api = createApiClient({
    baseUrl: import.meta.env.VITE_API_URL || 'http://localhost:8080',
    getToken: () => auth.token,
  });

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
      <h1 class="text-2xl font-bold m-0">Welcome</h1>
      <p class="text-muted-foreground text-sm mt-1">Sign in to your account</p>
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
  </Card>
</div>
