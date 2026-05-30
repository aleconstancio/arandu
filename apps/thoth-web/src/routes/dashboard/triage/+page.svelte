<script lang="ts">
  import { Card, PageLoading } from '@thoth/ui';
</script>

<div class="triage-page">
  <Card variant="glass" class="triage-header">
    <div class="header-left">
      <div class="header-icon">🔍</div>
      <div>
        <h2 class="header-title">Painel de Triagem</h2>
        <p class="header-desc">Correções e reenvio de prazos processuais</p>
      </div>
    </div>
  </Card>

  <Card variant="glass" class="triage-content">
    <PageLoading type="text" lines={6} />
    <div class="under-construction">
      <span class="construction-icon">🏗️</span>
      <p class="construction-text">Esta seção está em desenvolvimento</p>
    </div>
  </Card>
</div>

<style>
  .triage-page {
    display: flex;
    flex-direction: column;
    gap: 1.5rem;
    height: 100%;
  }

  .triage-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
    padding: 1.5rem 2rem !important;
  }

  .header-left {
    display: flex;
    align-items: center;
    gap: 1.25rem;
  }

  .header-icon {
    font-size: 2.25rem;
    animation: pulse-glow 2s infinite ease-in-out;
  }

  .header-title {
    font-size: 1.15rem;
    font-weight: 600;
    margin: 0;
    color: var(--foreground);
  }

  .header-desc {
    font-size: 0.85rem;
    color: var(--muted-foreground);
    margin: 0.15rem 0 0 0;
  }

  .triage-content {
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    padding: 3rem 2rem !important;
    gap: 1.5rem;
    flex: 1;
  }

  .under-construction {
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 0.75rem;
    text-align: center;
  }

  .construction-icon {
    font-size: 3rem;
  }

  .construction-text {
    font-size: 0.9rem;
    color: var(--muted-foreground);
    margin: 0;
  }
</style>
