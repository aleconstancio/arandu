<script lang="ts">
  import { page } from '$app/stores';
  import { goto } from '$app/navigation';
  import { Card, Button } from '@thoth/bindrunes';

  let status = $derived($page.status);
  let message = $derived($page.error?.message ?? '');
</script>

<div class="error-container">
  <Card variant="glass" class="error-card">
    <div class="error-icon">⚠️</div>
    <h1 class="error-code mono">{status}</h1>
    <h2 class="error-title">Erro Inesperado</h2>
    {#if message}
      <p class="error-message">{message}</p>
    {/if}
    <p class="error-description">
      Ocorreu um erro ao processar sua requisição. Tente novamente ou entre em contato com o suporte.
    </p>
    <Button onclick={() => goto('/')} variant="primary">
      Voltar para o início
    </Button>
  </Card>
</div>

<style>
  .error-container {
    flex: 1;
    display: flex;
    justify-content: center;
    align-items: center;
    padding: 2rem;
  }

  .error-card {
    max-width: 420px;
    width: 100%;
    display: flex;
    flex-direction: column;
    align-items: center;
    text-align: center;
    padding: 3rem 2.5rem !important;
    gap: 0.75rem;
  }

  .error-icon {
    font-size: 3rem;
    margin-bottom: 0.5rem;
  }

  .error-code {
    font-size: 3.5rem;
    font-weight: 800;
    color: var(--destructive);
    margin: 0;
    line-height: 1;
  }

  .error-title {
    font-size: 1.25rem;
    font-weight: 600;
    margin: 0;
    color: var(--foreground);
  }

  .error-message {
    font-size: 0.85rem;
    color: var(--muted-foreground);
    background: rgba(255, 255, 255, 0.03);
    border: 1px solid var(--glass-border);
    border-radius: var(--radius-sm);
    padding: 0.75rem 1rem;
    margin: 0.5rem 0;
    width: 100%;
    word-break: break-word;
  }

  .error-description {
    font-size: 0.85rem;
    color: var(--muted-foreground);
    margin: 0 0 1rem 0;
    line-height: 1.5;
  }
</style>
