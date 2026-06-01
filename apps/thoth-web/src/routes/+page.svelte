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
      error = 'Por favor, preencha todos os campos.';
      return;
    }

    loading = true;

    try {
      const resp = await api.post<{ token: string; user: { name: string }; tenant: { name: string } }>('/api/auth/login', { email, password });
      auth.login(resp.token);
      toast.success(`Bem-vindo, ${resp.user.name || resp.tenant.name}.`);
      goto('/dashboard/social');
    } catch (err) {
      const message = err instanceof Error ? err.message : 'Erro ao realizar login.';
      error = message;
      toast.error(message);
    } finally {
      loading = false;
    }
  }
</script>

<div class="login-container">
  <div class="glow-orb animate-pulse-glow"></div>
  <div class="glow-orb secondary-orb animate-pulse-glow"></div>

  <Card variant="glass" class="!p-10 max-w-[420px] w-full relative z-1 border-gradient-glow overflow-hidden login-card">
    <!-- Cybernetic Scan Layer -->
    <div class="scan-line"></div>
    
    <!-- Top Telemetry Bullet -->
    <div class="telemetry-bar mono text-[0.62rem] flex justify-between gap-2 text-muted-foreground uppercase mb-6 tracking-widest">
      <div class="flex items-center gap-1.5">
        <span class="w-1.5 h-1.5 rounded-full bg-success animate-pulse shadow-[0_0_6px_#10b981]"></span>
        <span>GATEWAY ACTIVE</span>
      </div>
      <span>SECURE SESSION</span>
    </div>

    <!-- Main Branding Header -->
    <div class="text-center mb-8">
      <div class="logo-aura text-4xl mb-3">🧠</div>
      <h1 class="text-[1.85rem] font-bold m-0 tracking-[0.14em] text-gradient-neon font-sans">TALOS AGENT</h1>
      <p class="text-muted-foreground text-xs uppercase tracking-[0.15em] mt-1.5">Cognitive Discord Gateway</p>
    </div>

    <!-- Login Form -->
    <form onsubmit={handleLogin} class="flex flex-col gap-5 relative z-2">
      <Input
        name="email"
        type="email"
        label="E-mail Operacional"
        placeholder="operator@talos.network"
        bind:value={email}
      />

      <Input
        name="password"
        type="password"
        label="Chave de Acesso"
        placeholder="••••••••"
        bind:value={password}
        {error}
      />

      <Button type="submit" fullWidth class="mt-2" {loading}>
        Entrar no Sistema
      </Button>
    </form>

    <!-- Operational System Status Telemetry -->
    <div class="text-center mt-8 pt-4 border-t border-border/40 mono text-[0.6rem] text-muted-foreground tracking-[0.08em] flex flex-col gap-1">
      <div class="flex justify-between">
        <span>SOVEREIGN RUNTIME:</span>
        <span class="text-primary font-bold">ONLINE</span>
      </div>
      <div class="flex justify-between">
        <span>CIPHER SECURITY:</span>
        <span class="text-success font-bold">STRICT_SHA256</span>
      </div>
    </div>
  </Card>
</div>

<style>
  .login-container {
    flex: 1;
    display: flex;
    justify-content: center;
    align-items: center;
    position: relative;
    padding: 1rem;
    overflow: hidden;
  }

  .glow-orb {
    position: absolute;
    width: 320px;
    height: 320px;
    background: radial-gradient(circle, oklch(from var(--primary) l 0.3 h / 0.16) 0%, transparent 70%);
    border-radius: var(--radius-full);
    z-index: 0;
    pointer-events: none;
  }

  .secondary-orb {
    width: 260px;
    height: 260px;
    background: radial-gradient(circle, oklch(from var(--accent-cyan) l 0.3 h / 0.1) 0%, transparent 70%);
    top: 30%;
    left: 45%;
  }

  :global(.login-card) {
    background: radial-gradient(circle at 50% 0%, oklch(from var(--primary) l c h / 0.05) 0%, transparent 75%), var(--glass-surface) !important;
    transition: transform var(--duration-fluid), box-shadow var(--duration-fluid) !important;
  }
  :global(.login-card:hover) {
    box-shadow: 
      0 20px 40px -15px oklch(from var(--primary) l c h / 0.12),
      0 0 25px -5px oklch(from var(--primary) l c h / 0.06) !important;
  }

  .logo-aura {
    display: inline-block;
    filter: drop-shadow(0 0 10px oklch(from var(--primary) l c h / 0.35));
    animation: pulse-aura 4s infinite ease-in-out;
  }

  .scan-line {
    position: absolute;
    left: 0;
    right: 0;
    height: 1px;
    background: linear-gradient(90deg, transparent, oklch(from var(--primary) l c h / 0.3), transparent);
    opacity: 0.45;
    animation: scan-sweep 6s infinite linear;
    pointer-events: none;
    z-index: 1;
  }

  @keyframes scan-sweep {
    0% { top: -5%; }
    100% { top: 105%; }
  }

  @keyframes pulse-aura {
    0%, 100% { transform: scale(1); filter: drop-shadow(0 0 10px oklch(from var(--primary) l c h / 0.25)); }
    50% { transform: scale(1.05); filter: drop-shadow(0 0 20px oklch(from var(--primary) l c h / 0.5)); }
  }

  @keyframes pulse-glow {
    0%, 100% {
      opacity: 0.85;
      transform: scale(1);
    }
    50% {
      opacity: 1;
      transform: scale(1.05);
    }
  }
  .animate-pulse-glow {
    animation: pulse-glow 4s infinite ease-in-out;
  }

  :global(.mono) {
    font-family: 'JetBrains Mono', monospace;
  }
</style>
