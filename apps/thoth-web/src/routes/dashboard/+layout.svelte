<script lang="ts">
  import { page } from '$app/stores';
  import { GlassCard, Omnibar } from '@thoth/ui';

  let { children } = $props();

  let isOmnibarOpen = $state(false);

  const navigationGroups = [
    {
      label: 'Fluxo Operacional',
      items: [
        {
          title: 'Ingestão',
          to: '/dashboard/ingestion',
          description: 'Caixas de entrada e saúde de captura',
          icon: '📥'
        },
        {
          title: 'Contexto',
          to: '/dashboard/context',
          description: 'Dossiês e dependências locais',
          icon: '📁'
        },
        {
          title: 'Triagem',
          to: '/dashboard/triage',
          description: 'Correções e reenvio de prazos',
          icon: '🔍'
        },
        {
          title: 'Auditoria',
          to: '/dashboard/audit',
          description: 'Eventos e rastreabilidade',
          icon: '📜'
        }
      ]
    }
  ];

  const omnibarOptions = [
    { id: 'triage', label: 'Mesa de Triagem', description: 'Verificar prazos pendentes', category: 'Fluxo', action: () => window.location.href = '/dashboard/triage' },
    { id: 'ingestion', label: 'Monitor de Ingestão', description: 'Visualizar logs de e-mail e sync', category: 'Fluxo', action: () => window.location.href = '/dashboard/ingestion' },
    { id: 'context', label: 'Explorador de Contexto', description: 'Gerenciar dossiês jurídicos', category: 'Fluxo', action: () => window.location.href = '/dashboard/context' },
    { id: 'audit', label: 'Trilha de Auditoria', description: 'Visualizar logs de execução', category: 'Segurança', action: () => window.location.href = '/dashboard/audit' },
    { id: 'logout', label: 'Encerrar Sessão', description: 'Log out da plataforma', category: 'Sistema', action: () => window.location.href = '/' }
  ];

  // Helper to extract path title
  let currentTitle = $derived.by(() => {
    const path = $page.url.pathname;
    if (path.includes('triage')) return 'Mesa de Triagem';
    if (path.includes('ingestion')) return 'Monitor de Ingestão';
    if (path.includes('context')) return 'Dossiê de Contexto';
    if (path.includes('audit')) return 'Trilha de Auditoria';
    return 'Centro Operacional';
  });

  let currentDescription = $derived.by(() => {
    const path = $page.url.pathname;
    if (path.includes('triage')) return 'Resolução de conflitos de prazos e baixa confiança.';
    if (path.includes('ingestion')) return 'Logs de captura de e-mails do TJSP em tempo real.';
    if (path.includes('context')) return 'Mapeamento de dependências e estado de memória Cogitum.';
    if (path.includes('audit')) return 'Rastreabilidade total das decisões do assistente.';
    return 'Visão geral do fluxo controlado.';
  });
</script>

<div class="dashboard-shell">
  <aside class="sidebar glass-panel">
    <div class="brand">
      <div class="logo">⚖️</div>
      <div>
        <span class="logo-sub mono">TALOS</span>
        <h1 class="logo-main">Controle</h1>
      </div>
    </div>

    <div class="scope-box">
      <span class="scope-label mono">ESCOPO V1</span>
      <h3 class="scope-title">TJSP Cível de 1º Grau</h3>
      <p class="scope-text">Revisão humana obrigatória ativa no agente.</p>
    </div>

    <nav class="nav-menu">
      {#each navigationGroups as group}
        <div class="nav-group">
          <span class="group-label mono">{group.label}</span>
          <div class="group-items">
            {#each group.items as item}
              {@const isActive = $page.url.pathname === item.to}
              <a 
                href={item.to} 
                class="nav-item glass-panel {isActive ? 'active' : ''}"
              >
                <div class="item-icon">{item.icon}</div>
                <div class="item-details">
                  <span class="item-title">{item.title}</span>
                  <span class="item-desc">{item.description}</span>
                </div>
              </a>
            {/each}
          </div>
        </div>
      {/each}
    </nav>

    <div class="rule-box">
      <span class="rule-label mono">REGRA CRÍTICA</span>
      <h4 class="rule-title">Prazo correto acima de estética</h4>
      <p class="rule-text">O assistente destaca dados do tribunal, mas a validação final é de responsabilidade do advogado.</p>
    </div>
  </aside>

  <div class="main-content">
    <header class="top-header glass-panel">
      <div class="header-left">
        <span class="header-pre mono">PAINEL OPERACIONAL</span>
        <h2 class="header-title">{currentTitle}</h2>
        <p class="header-desc">{currentDescription}</p>
      </div>

      <div class="header-right">
        <button class="search-trigger glass-panel glass-interactive" onclick={() => isOmnibarOpen = true}>
          <span class="mono">Press ⌘K or Ctrl+K to search</span>
          <kbd class="kbd-badge">⌘K</kbd>
        </button>
        
        <div class="status-chip glass-panel">
          <div class="pulse-dot"></div>
          <span class="status-text mono">REALTIME CONNECTED</span>
        </div>
      </div>
    </header>

    <main class="viewport">
      {@render children()}
    </main>
  </div>
</div>

<Omnibar 
  bind:isOpen={isOmnibarOpen}
  options={omnibarOptions}
/>

<style>
  .dashboard-shell {
    display: flex;
    min-height: 100vh;
    width: 100vw;
  }

  .sidebar {
    width: 320px;
    height: 100vh;
    position: sticky;
    top: 0;
    display: flex;
    flex-direction: column;
    padding: 1.5rem;
    border-radius: 0 !important;
    border: none !important;
    border-right: 1px solid var(--glass-border) !important;
    background: rgba(8, 8, 10, 0.6) !important;
    z-index: 10;
  }

  .brand {
    display: flex;
    align-items: center;
    gap: 0.75rem;
    padding-bottom: 1.5rem;
    border-bottom: 1px solid var(--glass-border);
  }

  .logo {
    font-size: 2rem;
  }

  .logo-sub {
    font-size: 0.65rem;
    color: var(--accent-violet);
    font-weight: 700;
    letter-spacing: 0.25em;
  }

  .logo-main {
    font-size: 1.15rem;
    font-weight: 600;
    margin: 0;
    color: var(--text-primary);
  }

  .scope-box {
    margin-top: 1.25rem;
    background: rgba(255, 255, 255, 0.03);
    border: 1px solid var(--glass-border);
    border-radius: var(--radius-md);
    padding: 1rem;
  }

  .scope-label {
    font-size: 0.65rem;
    color: var(--text-muted);
    letter-spacing: 0.1em;
  }

  .scope-title {
    font-size: 0.9rem;
    font-weight: 600;
    margin: 0.25rem 0 0.15rem 0;
    color: var(--text-primary);
  }

  .scope-text {
    font-size: 0.75rem;
    color: var(--text-secondary);
    margin: 0;
    line-height: 1.35;
  }

  .nav-menu {
    flex: 1;
    margin-top: 1.75rem;
    display: flex;
    flex-direction: column;
    gap: 1.5rem;
    overflow-y: auto;
  }

  .group-label {
    font-size: 0.65rem;
    color: var(--text-muted);
    letter-spacing: 0.15em;
    text-transform: uppercase;
  }

  .group-items {
    margin-top: 0.75rem;
    display: flex;
    flex-direction: column;
    gap: 0.5rem;
  }

  .nav-item {
    display: flex;
    align-items: center;
    gap: 0.75rem;
    padding: 0.75rem 1rem !important;
    text-decoration: none;
    background: rgba(255, 255, 255, 0.01) !important;
    border-radius: var(--radius-md) !important;
    transition: transform var(--transition-fast), background var(--transition-fast) !important;
  }

  .nav-item:hover {
    background: rgba(255, 255, 255, 0.04) !important;
    transform: translateX(3px);
  }

  .nav-item.active {
    background: linear-gradient(135deg, rgba(138, 43, 226, 0.15) 0%, rgba(138, 43, 226, 0.05) 100%) !important;
    border-color: rgba(138, 43, 226, 0.3) !important;
  }

  .item-icon {
    font-size: 1.25rem;
  }

  .item-details {
    display: flex;
    flex-direction: column;
  }

  .item-title {
    font-size: 0.875rem;
    font-weight: 500;
    color: var(--text-primary);
  }

  .item-desc {
    font-size: 0.7rem;
    color: var(--text-secondary);
    margin-top: 0.1rem;
  }

  .rule-box {
    margin-top: auto;
    background: hsla(38, 92%, 50%, 0.05);
    border: 1px solid hsla(38, 92%, 50%, 0.15);
    border-radius: var(--radius-md);
    padding: 1rem;
  }

  .rule-label {
    font-size: 0.65rem;
    color: var(--accent-gold);
    letter-spacing: 0.1em;
    font-weight: 600;
  }

  .rule-title {
    font-size: 0.85rem;
    font-weight: 600;
    margin: 0.25rem 0 0.15rem 0;
    color: var(--text-primary);
  }

  .rule-text {
    font-size: 0.72rem;
    color: var(--text-secondary);
    margin: 0;
    line-height: 1.4;
  }

  .main-content {
    flex: 1;
    display: flex;
    flex-direction: column;
    height: 100vh;
    overflow: hidden;
  }

  .top-header {
    height: 90px;
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: 0 2rem !important;
    border-radius: 0 !important;
    border: none !important;
    border-bottom: 1px solid var(--glass-border) !important;
    background: rgba(10, 10, 12, 0.4) !important;
    flex-shrink: 0;
  }

  .header-pre {
    font-size: 0.65rem;
    color: var(--accent-violet);
    letter-spacing: 0.15em;
  }

  .header-title {
    font-size: 1.25rem;
    font-weight: 600;
    margin: 0.15rem 0 0 0;
    color: var(--text-primary);
  }

  .header-desc {
    font-size: 0.8rem;
    color: var(--text-secondary);
    margin: 0.15rem 0 0 0;
  }

  .header-right {
    display: flex;
    align-items: center;
    gap: 1rem;
  }

  .search-trigger {
    display: flex;
    align-items: center;
    gap: 1.5rem;
    padding: 0.5rem 1rem !important;
    background: rgba(255, 255, 255, 0.02) !important;
    border-radius: var(--radius-md) !important;
    font-size: 0.8rem;
    color: var(--text-muted);
    border: 1px solid var(--glass-border);
    cursor: pointer;
  }

  .kbd-badge {
    background: rgba(255, 255, 255, 0.06);
    border: 1px solid var(--glass-border);
    padding: 0.1rem 0.35rem;
    border-radius: var(--radius-sm);
    font-size: 0.7rem;
    color: var(--text-secondary);
  }

  .status-chip {
    display: flex;
    align-items: center;
    gap: 0.5rem;
    padding: 0.5rem 0.75rem !important;
    background: rgba(16, 185, 129, 0.05) !important;
    border: 1px solid rgba(16, 185, 129, 0.15) !important;
    border-radius: var(--radius-full) !important;
  }

  .pulse-dot {
    width: 6px;
    height: 6px;
    background: var(--state-success);
    border-radius: var(--radius-full);
    box-shadow: 0 0 8px var(--state-success);
    animation: pulse-glow 2s infinite ease-in-out;
  }

  .status-text {
    font-size: 0.65rem;
    color: var(--state-success);
    font-weight: 600;
    letter-spacing: 0.05em;
  }

  .viewport {
    flex: 1;
    padding: 2rem;
    overflow-y: auto;
  }

  @keyframes pulse-glow {
    0%, 100% {
      opacity: 0.5;
    }
    50% {
      opacity: 1;
    }
  }
</style>
