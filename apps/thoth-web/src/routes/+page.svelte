<script lang="ts">
  import { GlassCard, Input } from '@thoth/ui';

  let email = $state('');
  let password = $state('');
  let error = $state('');

  function handleLogin(e: SubmitEvent) {
    e.preventDefault();
    if (email && password) {
      // Simulate login
      window.location.href = '/dashboard/social';
    } else {
      error = 'Por favor, preencha todos os campos.';
    }
  }
</script>

<div class="login-container">
  <div class="glow-orb animate-pulse-glow"></div>
  
  <GlassCard class="login-card">
    <div class="header">
      <div class="logo">🧠</div>
      <h1 class="text-gradient-violet">TALOS AGENT</h1>
      <p class="subtitle">Cognitive Discord Gateway</p>
    </div>

    <form onsubmit={handleLogin} class="login-form">
      <Input 
        id="email"
        type="email" 
        label="E-mail Operacional" 
        placeholder="operator@talos.network" 
        bind:value={email}
      />

      <Input 
        id="password"
        type="password" 
        label="Chave de Acesso" 
        placeholder="••••••••" 
        bind:value={password}
        {error}
      />

      <button type="submit" class="submit-btn glass-interactive">
        Entrar no Sistema
      </button>
    </form>

    <div class="footer mono">
      <span>SOVEREIGN RUNTIME ACTIVE</span>
    </div>
  </GlassCard>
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
    background: radial-gradient(circle, var(--accent-violet-glow) 0%, transparent 70%);
    border-radius: var(--radius-full);
    z-index: 0;
  }

  :global(.login-card) {
    width: 100%;
    max-width: 420px;
    padding: 2.5rem !important;
    position: relative;
    z-index: 1;
  }

  .header {
    text-align: center;
    margin-bottom: 2rem;
  }

  .logo {
    font-size: 2.5rem;
    margin-bottom: 0.5rem;
  }

  .header h1 {
    font-size: 1.75rem;
    font-weight: 700;
    margin: 0;
    letter-spacing: 0.1em;
  }

  .subtitle {
    color: var(--text-secondary);
    font-size: 0.875rem;
    margin-top: 0.25rem;
  }

  .login-form {
    display: flex;
    flex-direction: column;
    gap: 1.25rem;
  }

  .submit-btn {
    background: linear-gradient(135deg, var(--accent-violet) 0%, hsla(263, 70%, 40%, 0.8) 100%);
    border: 1px solid rgba(255, 255, 255, 0.1);
    color: var(--text-primary);
    padding: 0.75rem;
    border-radius: var(--radius-md);
    font-weight: 600;
    font-size: 0.95rem;
    cursor: pointer;
    transition: transform var(--transition-fast), box-shadow var(--transition-fast);
    margin-top: 0.5rem;
  }

  .submit-btn:hover {
    box-shadow: 0 0 15px var(--accent-violet-glow);
  }

  .footer {
    text-align: center;
    margin-top: 2rem;
    font-size: 0.7rem;
    color: var(--text-muted);
    letter-spacing: 0.05em;
  }
</style>
