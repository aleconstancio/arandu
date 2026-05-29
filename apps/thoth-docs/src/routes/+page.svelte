<script lang="ts">
  import {
    AppProvider, Button, Card, Input, Badge, EmptyState, Dialog, Progress,
    ThemeToggle, StatusChip, MetricCard, Alert, SectionHeader, RuleFootnote,
    Kbd, Select, Switch, Checkbox, Tabs, TabsList, TabsTrigger, TabsContent,
    Spinner, PageLoading, DataTable, Pagination, Tooltip, ErrorBoundary
  } from '@thoth/ui';
  import { Github } from 'lucide-svelte';

  let dialogOpen = $state(false);
  let tab = $state('tab1');
  let selectVal = $state('');
  let switchVal = $state(false);
</script>

<svelte:head><title>@thoth/ui — Component Library</title></svelte:head>

<div class="max-w-5xl mx-auto p-8">
  <header class="mb-12">
    <h1 class="text-3xl font-bold" style="color: var(--foreground)">@thoth/ui</h1>
    <p class="text-sm mt-2" style="color: var(--muted-foreground)">43 components · 4 utilities · Svelte 5 + Tailwind v4 + bits-ui</p>
  </header>

  <div class="space-y-12">
    {#snippet section(title)}
      <SectionHeader label={title} />
    {/snippet}

    {#snippet render(kind)}
      <Card variant="glass" class="p-6">
        <div class="flex flex-wrap items-center gap-3">
          {#if kind === 'Button'}
            <Button>Primary</Button>
            <Button variant="secondary">Secondary</Button>
            <Button variant="outline">Outline</Button>
            <Button variant="ghost">Ghost</Button>
            <Button variant="destructive">Destructive</Button>
            <Button disabled>Disabled</Button>
            <Button loading>Loading</Button>
            <Button size="sm">Small</Button>
            <Button size="lg">Large</Button>
          {:else if kind === 'Badge'}
            <Badge>Default</Badge>
            <Badge variant="primary">Primary</Badge>
            <Badge variant="secondary">Secondary</Badge>
            <Badge variant="success">Success</Badge>
            <Badge variant="warning">Warning</Badge>
            <Badge variant="destructive">Destructive</Badge>
          {:else if kind === 'StatusChip'}
            <StatusChip variant="success" label="CONECTADO" dot animate />
            <StatusChip variant="warning" label="ATENÇÃO" dot />
            <StatusChip variant="danger" label="ERRO" dot />
            <StatusChip variant="info" label="INFO" dot />
          {:else if kind === 'Input'}
            <div class="w-full max-w-xs space-y-4">
              <Input label="E-mail" placeholder="you@example.com" />
              <Input label="Erro" value="bad" error="Campo inválido" />
              <Input label="Com ícone" type="search" placeholder="Buscar...">
              </Input>
            </div>
          {:else if kind === 'Select'}
            <Select label="Opções" options={[{ value: '1', label: 'Opção 1' }, { value: '2', label: 'Opção 2' }]}
              bind:value={selectVal} placeholder="Selecione..." />
          {:else if kind === 'Switch'}
            <Switch bind:checked={switchVal} label="Ativar notificações" />
          {:else if kind === 'Kbd'}
            <Kbd>⌘K</Kbd>
            <Kbd>Esc</Kbd>
            <Kbd>J</Kbd>
            <Kbd>K</Kbd>
          {:else if kind === 'ThemeToggle'}
            <ThemeToggle />
          {:else if kind === 'Metrics'}
            <div class="grid grid-cols-2 gap-4 w-full">
              <MetricCard label="Total" value="1,234" detail="+12% este mês" variant="default" />
              <MetricCard label="Erros" value="23" detail="3% do total" variant="destructive" progress={23} />
            </div>
          {:else if kind === 'Alert'}
            <div class="space-y-3 w-full max-w-md">
              <Alert title="Informação" description="Operação concluída com sucesso." variant="info" />
              <Alert title="Aviso" description="Este prazo expira em 2 dias." variant="warning" />
              <Alert title="Erro" description="Falha na conexão com o servidor." variant="destructive" />
            </div>
          {:else if kind === 'DataTable'}
            <DataTable columns={[{ key: 'name', label: 'Nome', sortable: true }, { key: 'status', label: 'Status' }, { key: 'date', label: 'Data' }]}
              rows={[{ name: 'Processo 1', status: 'Ativo', date: '15/05' }, { name: 'Processo 2', status: 'Pendente', date: '12/05' }]}
              hoverable striped currentPage={1} totalPages={1} />
          {:else if kind === 'PageLoading'}
            <PageLoading type="text" lines={3} />
          {:else if kind === 'MetricCard'}
            <div class="flex gap-4 w-full">
              <MetricCard label="Total" value="1,234" detail="+12%" variant="success" />
              <MetricCard label="Pendentes" value="56" detail="4.5%" variant="warning" />
            </div>
          {/if}
        </div>
      </Card>
    {/snippet}

    <div>
      {@render section('Buttons & Actions')}
      {@render render('Button')}
    </div>

    <div>
      {@render section('Badges & Status')}
      {@render render('Badge')}
    </div>

    <div>
      {@render section('StatusChip')}
      {@render render('StatusChip')}
    </div>

    <div>
      {@render section('Keyboards (Kbd)')}
      {@render render('Kbd')}
    </div>

    <div>
      {@render section('Theme Toggle')}
      {@render render('ThemeToggle')}
    </div>

    <div>
      {@render section('Inputs & Forms')}
      {@render render('Input')}
    </div>

    <div>
      {@render section('Select')}
      {@render render('Select')}
    </div>

    <div>
      {@render section('Switch / Toggle')}
      {@render render('Switch')}
    </div>

    <div>
      {@render section('Metrics Cards')}
      {@render render('Metrics')}
    </div>

    <div>
      {@render section('Alerts')}
      {@render render('Alert')}
    </div>

    <div>
      {@render section('Data Table')}
      {@render render('DataTable')}
    </div>

    <div>
      {@render section('Page Loading (Skeleton)')}
      {@render render('PageLoading')}
    </div>
  </div>

  <footer class="mt-16 py-8 border-t text-center text-xs" style="border-color: var(--border); color: var(--muted-foreground)">
    @thoth/ui — MIT License
  </footer>
</div>
