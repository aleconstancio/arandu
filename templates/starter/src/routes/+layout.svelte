<script lang="ts">
  import '../app.css';
  import { AppProvider, ErrorBoundary } from '@thoth/bindrunes';
  import { onNavigate } from '$app/navigation';
  let { children } = $props();

  onNavigate((navigation) => {
    if (!document.startViewTransition) return;
    return new Promise((resolve) => {
      document.startViewTransition(async () => {
        resolve();
        await navigation.complete;
      });
    });
  });
</script>

<AppProvider>
  <ErrorBoundary>
    <div class="app-root">
      <div class="ambient-glow bg-primary/10 top-[-10%] left-[15%] w-[45vw] h-[45vw] animate-float-1"></div>
      <div class="ambient-glow bottom-[-10%] right-[10%] w-[50vw] h-[50vw] animate-float-2" style="background: oklch(from var(--accent) l c h / 0.05);"></div>
      <div class="ambient-grid"></div>
      <div class="relative z-1 flex flex-col flex-1">
        {@render children()}
      </div>
    </div>
  </ErrorBoundary>
</AppProvider>

<style>
  .app-root {
    min-height: 100vh;
    display: flex;
    flex-direction: column;
    background: var(--background);
    position: relative;
    overflow-x: hidden;
  }

  :global(.ambient-glow) {
    position: fixed;
    border-radius: 9999px;
    filter: blur(140px);
    pointer-events: none;
    z-index: 0;
    opacity: 0.25;
    mix-blend-mode: plus-lighter;
    transform: translate3d(0, 0, 0);
    will-change: transform;
  }

  :global(.ambient-grid) {
    position: fixed;
    inset: 0;
    background-image:
      linear-gradient(to right, oklch(from var(--primary) l c h / 0.03) 1px, transparent 1px),
      linear-gradient(to bottom, oklch(from var(--primary) l c h / 0.03) 1px, transparent 1px);
    background-size: 48px 48px;
    pointer-events: none;
    z-index: 0;
  }

  :global(.ambient-grid::after) {
    content: "";
    position: absolute;
    inset: 0;
    background: radial-gradient(circle at 50% 30%, transparent 20%, var(--background) 80%);
  }

  @keyframes float-slow-1 {
    0%, 100% { transform: translate(0, 0) scale(1); }
    50% { transform: translate(15px, -30px) scale(1.05); }
  }

  @keyframes float-slow-2 {
    0%, 100% { transform: translate(0, 0) scale(1); }
    50% { transform: translate(-25px, 20px) scale(0.95); }
  }

  :global(.animate-float-1) {
    animation: float-slow-1 12s infinite ease-in-out;
  }

  :global(.animate-float-2) {
    animation: float-slow-2 15s infinite ease-in-out;
  }
</style>
