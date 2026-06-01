<script lang="ts">
  import { Card, Input, Button } from '@thoth/bindrunes';
  import { api, auth } from '$lib/api';
  import { goto } from '$app/navigation';
  import { toast } from 'svelte-sonner';

  let name = $state('');
  let email = $state('');
  let password = $state('');
  let confirmPassword = $state('');
  let error = $state('');
  let loading = $state(false);

  async function handleRegister(e: SubmitEvent) {
    e.preventDefault();
    error = '';
    if (!name || !email || !password) { error = 'Please fill in all fields.'; return; }
    if (password !== confirmPassword) { error = 'Passwords do not match.'; return; }
    loading = true;
    try {
      const resp = await api.post<{ token: string }>('/api/auth/register', { name, email, password });
      auth.login(resp.token);
      toast.success('Account created successfully.');
      goto('/dashboard');
    } catch (err) {
      const message = err instanceof Error ? err.message : 'Registration failed.';
      error = message;
      toast.error(message);
    } finally { loading = false; }
  }
</script>

<div class="flex min-h-screen items-center justify-center p-4">
  <Card variant="glass" class="!p-10 max-w-[420px] w-full">
    <div class="text-center mb-8">
      <h1 class="text-2xl font-bold m-0" style="color: var(--foreground);">Create Account</h1>
      <p class="text-sm mt-1" style="color: var(--muted-foreground);">Sign up to get started</p>
    </div>
    <form onsubmit={handleRegister} class="flex flex-col gap-5">
      <Input name="name" label="Name" placeholder="Your name" bind:value={name} />
      <Input name="email" type="email" label="Email" placeholder="you@example.com" bind:value={email} />
      <Input name="password" type="password" label="Password" placeholder="••••••••" bind:value={password} />
      <Input name="confirmPassword" type="password" label="Confirm Password" placeholder="••••••••" bind:value={confirmPassword} {error} />
      <Button type="submit" fullWidth class="mt-2" {loading}>Create Account</Button>
    </form>
    <p class="text-center text-sm mt-6" style="color: var(--muted-foreground);">
      Already have an account? <a href="/" style="color: var(--primary);">Sign in</a>
    </p>
  </Card>
</div>
