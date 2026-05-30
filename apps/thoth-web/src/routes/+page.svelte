<script lang="ts">
  import { Card, Input, Button, createAuth } from '@thoth/ui';
  import { goto } from '$app/navigation';

  const auth = createAuth();

  let email = $state('');
  let password = $state('');
  let error = $state('');

  function handleLogin(e: SubmitEvent) {
    e.preventDefault();
    if (email && password) {
      auth.login('mock-token');
      goto('/dashboard/social');
    } else {
      error = 'Por favor, preencha todos os campos.';
    }
  }
</script>

<div class="login-container">
  <div class="glow-orb animate-pulse-glow"></div>

  <Card variant="glass" class="!p-10 max-w-[420px] w-full relative z-1">
    <div class="text-center mb-8">
      <div class="text-4xl mb-2">🧠</div>
      <h1 class="text-[1.75rem] font-bold m-0 tracking-[0.1em] text-gradient-violet">TALOS AGENT</h1>
      <p class="text-muted-foreground text-sm mt-1">Cognitive Discord Gateway</p>
    </div>

    <form onsubmit={handleLogin} class="flex flex-col gap-5">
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

      <Button type="submit" fullWidth class="mt-2">
        Entrar no Sistema
      </Button>
    </form>

    <div class="text-center mt-8 mono text-[0.7rem] text-muted-foreground tracking-[0.05em]">
      <span>SOVEREIGN RUNTIME ACTIVE</span>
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
    width: 300px;
    height: 300px;
    background: radial-gradient(circle, oklch(from var(--primary) l 0.3 h / 0.2) 0%, transparent 70%);
    border-radius: var(--radius-full);
    z-index: 0;
  }

  .submit-btn {
    background: linear-gradient(135deg, var(--primary) 0%, oklch(from var(--primary) calc(l - 0.2) c h) 100%);
    border: 1px solid oklch(1 0 0 / 0.1);
    color: var(--primary-foreground);
    padding: 0.75rem;
    border-radius: var(--radius-md);
    font-weight: 600;
    font-size: 0.95rem;
    cursor: pointer;
    transition: transform var(--duration-snappy), box-shadow var(--duration-snappy);
    margin-top: 0.5rem;
  }

  .submit-btn:hover {
    box-shadow: 0 0 15px oklch(from var(--primary) l 0.3 h / 0.2);
  }

  @keyframes pulse-glow {
    0%, 100% {
      box-shadow: 0 0 15px oklch(from var(--primary) l 0.3 h / 0.15);
    }
    50% {
      box-shadow: 0 0 30px oklch(from var(--primary) l 0.3 h / 0.25);
    }
  }
  .animate-pulse-glow {
    animation: pulse-glow 3s infinite ease-in-out;
  }

  .glass-interactive {
    cursor: pointer;
  }
  .glass-interactive:hover {
    box-shadow: 0 0 30px oklch(from var(--primary) l c h / 0.2);
    transform: translateY(-2px);
  }

  :global(.mono) {
    font-family: 'JetBrains Mono', monospace;
  }
</style>
