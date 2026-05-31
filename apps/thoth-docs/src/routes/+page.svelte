<script lang="ts">
  import {
    AppProvider, Button, Card, Input, Badge, EmptyState, Dialog, Progress,
    ThemeToggle, StatusChip, MetricCard, Alert, SectionHeader, RuleFootnote,
    Kbd, Select, Switch, Checkbox, Tabs, TabsList, TabsTrigger, TabsContent,
    Spinner, PageLoading, DataTable, Pagination, Tooltip, ErrorBoundary,
    DropdownMenu, createQuery, createMutation, createForm, createI18n,
    invalidateQuery, setQueryData
  } from 'bindrunes';
  import { Github, Search, Globe, RefreshCw, UserPlus, Database } from 'lucide-svelte';
  import { string, email, minLength, pipe } from 'valibot';

  let dialogOpen = $state(false);
  let tab = $state('tab1');
  let selectVal = $state('');
  let switchVal = $state(false);
  let checkboxTerms = $state(false);
  let checkboxMarketing = $state(true);
  let currentPage = $state(1);
  let dropdownResult = $state('');

  const usersQuery = createQuery({
    key: 'thoth-docs-users',
    fetcher: () => new Promise<{ id: number; name: string; email: string }[]>(resolve =>
      setTimeout(() => resolve([
        { id: 1, name: 'Alice Silva', email: 'alice@exemplo.com' },
        { id: 2, name: 'Bob Santos', email: 'bob@exemplo.com' },
        { id: 3, name: 'Carla Oliveira', email: 'carla@exemplo.com' },
      ]), 1200)
    ),
    staleTime: 60000,
  });

  let mutationFeedback = $state('');
  const createUserMutation = createMutation<void, string>({
    mutator: async (name: string) => {
      await new Promise(r => setTimeout(r, 800));
    },
    onSuccess: (_data, name) => { mutationFeedback = `Usuário "${name}" criado com sucesso!`; },
    onError: (err) => { mutationFeedback = `Erro: ${err.message}`; },
  });

  const formSchema = {
    name: pipe(string(), minLength(3, 'Mínimo 3 caracteres')),
    email: pipe(string(), email('Email inválido')),
  };
  let formFeedback = $state('');
  const demoForm = createForm({
    schema: formSchema,
    initialValues: { name: '', email: '' },
    onSubmit: (values) => {
      formFeedback = `Formulário enviado: ${values.name} <${values.email}>`;
    },
  });

  const i18n = createI18n({
    default: 'pt',
    dicts: {
      pt: { greeting: 'Olá', farewell: 'Tchau', count: '{n} itens' },
      en: { greeting: 'Hello', farewell: 'Goodbye', count: '{n} items' },
    },
  });

  let cacheFeedback = $state('');
  function demoSetCache() {
    setQueryData('demo-key', { message: 'Atualizado em ' + new Date().toLocaleTimeString() });
    cacheFeedback = 'Dado armazenado no cache via setQueryData().';
  }
  function demoInvalidate() {
    invalidateQuery('demo-key');
    cacheFeedback = 'Cache invalidado via invalidateQuery().';
  }
</script>

<svelte:head><title>bindrunes — Component Library</title></svelte:head>

<div class="max-w-5xl mx-auto p-8">
  <header class="mb-12">
    <h1 class="text-3xl font-bold" style="color: var(--foreground)">bindrunes</h1>
    <p class="text-sm mt-2" style="color: var(--muted-foreground)">52 components · 12 utilities · Svelte 5 + Tailwind v4 + bits-ui</p>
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
          {:else if kind === 'Checkbox'}
            <div class="flex flex-col gap-3">
              <Checkbox bind:checked={checkboxTerms} label="Aceitar termos de uso" />
              <Checkbox bind:checked={checkboxMarketing} label="Receber novidades" />
              <Checkbox checked disabled label="Opção bloqueada" />
            </div>
          {:else if kind === 'Spinner'}
            <Spinner size="sm" />
            <Spinner size="md" />
            <Spinner size="lg" />
          {:else if kind === 'Progress'}
            <div class="w-full space-y-3">
              <div class="space-y-1">
                <span class="text-xs text-muted-foreground">73% — Variant default</span>
                <Progress value={73} />
              </div>
              <div class="space-y-1">
                <span class="text-xs text-muted-foreground">100% — Variant success</span>
                <Progress value={100} variant="success" />
              </div>
              <div class="space-y-1">
                <span class="text-xs text-muted-foreground">45% — Variant warning</span>
                <Progress value={45} variant="warning" />
              </div>
              <div class="space-y-1">
                <span class="text-xs text-muted-foreground">25% — Variant destructive</span>
                <Progress value={25} variant="destructive" />
              </div>
            </div>
          {:else if kind === 'EmptyState'}
            <div class="w-full">
              <EmptyState title="Nenhum resultado" description="Nenhum registro encontrado para os filtros atuais.">
                {#snippet icon()}
                  <Search size={48} />
                {/snippet}
                {#snippet action()}
                  <Button variant="secondary">Limpar Filtros</Button>
                {/snippet}
              </EmptyState>
            </div>
          {:else if kind === 'Tooltip'}
            <Tooltip content="Tooltip posicionado no topo" side="top">
              <Button variant="outline">Hover (top)</Button>
            </Tooltip>
            <Tooltip content="Tooltip à direita" side="right">
              <Button variant="outline">Hover (right)</Button>
            </Tooltip>
            <Tooltip content="Tooltip à esquerda" side="left">
              <Button variant="outline">Hover (left)</Button>
            </Tooltip>
            <Tooltip content="Tooltip na parte inferior" side="bottom">
              <Button variant="outline">Hover (bottom)</Button>
            </Tooltip>
          {:else if kind === 'DropdownMenu'}
            <div class="flex items-center gap-4">
              <DropdownMenu
                items={[
                  { label: 'Editar', value: 'edit' },
                  { label: 'Duplicar', value: 'duplicate' },
                  { label: 'Excluir', value: 'delete', disabled: true },
                ]}
                onSelect={(v) => dropdownResult = v}
              >
                {#snippet trigger()}
                  <Button variant="outline">Ações</Button>
                {/snippet}
              </DropdownMenu>
              {#if dropdownResult}
                <span class="text-xs text-muted-foreground">Selecionado: {dropdownResult}</span>
              {/if}
            </div>
          {:else if kind === 'Dialog'}
            <div class="flex items-center gap-3">
              <Button onclick={() => dialogOpen = true}>
                Abrir Diálogo
              </Button>
              <span class="text-xs text-muted-foreground">Estado: {dialogOpen ? 'aberto' : 'fechado'}</span>
            </div>
            <Dialog bind:open={dialogOpen} title="Confirmação">
              {#snippet children()}
                <p>Deseja realmente excluir este item? Esta ação não pode ser desfeita.</p>
              {/snippet}
              {#snippet actions()}
                <Button variant="ghost" onclick={() => dialogOpen = false}>Cancelar</Button>
                <Button onclick={() => { dialogOpen = false; }}>Confirmar</Button>
              {/snippet}
            </Dialog>
          {:else if kind === 'ErrorBoundary'}
            <div class="w-full">
              <ErrorBoundary>
                {#snippet children()}
                  <p class="text-sm text-muted-foreground mb-2">Clique no botão para simular um erro capturado pelo ErrorBoundary.</p>
                  <Button onclick={() => { throw new Error('Erro simulado pelo usuário'); }}>Simular Erro</Button>
                {/snippet}
              </ErrorBoundary>
            </div>
          {:else if kind === 'Pagination'}
            <div class="flex flex-col items-center gap-3">
              <Pagination currentPage={currentPage} totalPages={10} onPageChange={(p) => currentPage = p} />
              <span class="text-xs text-muted-foreground">Página {currentPage} de 10</span>
            </div>
          {:else if kind === 'Tabs'}
            <div class="w-full">
              <Tabs bind:value={tab}>
                <TabsList>
                  <TabsTrigger value="tab1">Detalhes</TabsTrigger>
                  <TabsTrigger value="tab2">Configurações</TabsTrigger>
                  <TabsTrigger value="tab3" disabled>Bloqueado</TabsTrigger>
                </TabsList>
                <TabsContent value="tab1">
                  <p class="text-sm text-muted-foreground">Conteúdo da aba Detalhes. Informações detalhadas sobre o item selecionado.</p>
                </TabsContent>
                <TabsContent value="tab2">
                  <p class="text-sm text-muted-foreground">Aba de Configurações: ajuste as preferências do sistema.</p>
                </TabsContent>
                <TabsContent value="tab3">
                  <p class="text-sm text-muted-foreground">Esta aba está desabilitada por questões de permissão.</p>
                </TabsContent>
              </Tabs>
            </div>
          {/if}
        </div>
      </Card>
    {/snippet}

    <div id="Button">
      {@render section('Buttons & Actions')}
      {@render render('Button')}
    </div>

    <div id="Badge">
      {@render section('Badges & Status')}
      {@render render('Badge')}
    </div>

    <div id="StatusChip">
      {@render section('StatusChip')}
      {@render render('StatusChip')}
    </div>

    <div id="Kbd">
      {@render section('Keyboards (Kbd)')}
      {@render render('Kbd')}
    </div>

    <div id="ThemeToggle">
      {@render section('Theme Toggle')}
      {@render render('ThemeToggle')}
    </div>

    <div id="Input">
      {@render section('Inputs & Forms')}
      {@render render('Input')}
    </div>

    <div id="Select">
      {@render section('Select')}
      {@render render('Select')}
    </div>

    <div id="Switch">
      {@render section('Switch / Toggle')}
      {@render render('Switch')}
    </div>

    <div id="Checkbox">
      {@render section('Checkbox')}
      {@render render('Checkbox')}
    </div>

    <div id="Spinner">
      {@render section('Spinner')}
      {@render render('Spinner')}
    </div>

    <div id="Progress">
      {@render section('Progress Bar')}
      {@render render('Progress')}
    </div>

    <div id="EmptyState">
      {@render section('Empty State')}
      {@render render('EmptyState')}
    </div>

    <div id="Tooltip">
      {@render section('Tooltip')}
      {@render render('Tooltip')}
    </div>

    <div id="DropdownMenu">
      {@render section('Dropdown Menu')}
      {@render render('DropdownMenu')}
    </div>

    <div id="Dialog">
      {@render section('Dialog / Modal')}
      {@render render('Dialog')}
    </div>

    <div id="Tabs">
      {@render section('Tabs')}
      {@render render('Tabs')}
    </div>

    <div id="MetricCard">
      {@render section('Metrics Cards')}
      {@render render('Metrics')}
    </div>

    <div id="Alert">
      {@render section('Alerts')}
      {@render render('Alert')}
    </div>

    <div id="ErrorBoundary">
      {@render section('Error Boundary')}
      {@render render('ErrorBoundary')}
    </div>

    <div id="Pagination">
      {@render section('Pagination')}
      {@render render('Pagination')}
    </div>

    <div id="DataTable">
      {@render section('Data Table')}
      {@render render('DataTable')}
    </div>

    <div id="PageLoading">
      {@render section('Page Loading (Skeleton)')}
      {@render render('PageLoading')}
    </div>

    <div id="createQuery">
      {@render section('createQuery — Data Fetching')}
      <Card variant="glass" class="p-6">
        <p class="text-sm text-muted-foreground mb-4">Async data fetching com cache automático, stale-while-revalidate e refetch programático.</p>
        {#if usersQuery.isLoading}
          <div class="flex items-center gap-2 text-sm text-muted-foreground">
            <Spinner size="sm" /> Carregando usuários...
          </div>
        {:else if usersQuery.isError}
          <div class="text-sm text-destructive">Erro: {usersQuery.error?.message}</div>
        {:else if usersQuery.isSuccess}
          <div class="space-y-2">
            {#each usersQuery.data ?? [] as user}
              <div class="flex items-center justify-between rounded-md border bg-muted/30 px-3 py-2 text-sm">
                <span class="font-medium">{user.name}</span>
                <span class="text-muted-foreground">{user.email}</span>
              </div>
            {/each}
          </div>
          <div class="mt-3 flex items-center gap-3">
            <Button size="sm" variant="outline" onclick={() => usersQuery.refetch()}>
              <RefreshCw size={14} class="mr-1" /> Recarregar
            </Button>
            <span class="text-xs text-muted-foreground">
              {usersQuery.isFetching ? 'Atualizando...' : 'Pronto'} · Stale: {usersQuery.isStale ? 'sim' : 'não'}
            </span>
          </div>
        {/if}
      </Card>
    </div>

    <div id="createMutation">
      {@render section('createMutation — Mutations')}
      <Card variant="glass" class="p-6">
        <p class="text-sm text-muted-foreground mb-4">Mutations assíncronas com ciclo de vida idle → loading → success/error.</p>
        <div class="flex flex-wrap items-center gap-3">
          <Button size="sm" onclick={() => createUserMutation.mutate('Maria')} loading={createUserMutation.isLoading}>
            <UserPlus size={14} class="mr-1" /> Criar Maria
          </Button>
          <Button size="sm" variant="outline" onclick={() => createUserMutation.mutate('João')} loading={createUserMutation.isLoading}>
            Criar João
          </Button>
          {#if createUserMutation.isSuccess || mutationFeedback}
            <Button size="sm" variant="ghost" onclick={() => { createUserMutation.reset(); mutationFeedback = ''; }}>Limpar</Button>
          {/if}
        </div>
        {#if createUserMutation.isLoading}
          <p class="text-xs text-muted-foreground mt-3">Criando usuário...</p>
        {:else if createUserMutation.isSuccess}
          <p class="text-xs text-emerald-500 mt-3">{mutationFeedback}</p>
        {:else if createUserMutation.isError}
          <p class="text-xs text-destructive mt-3">{createUserMutation.error?.message}</p>
        {/if}
      </Card>
    </div>

    <div id="createForm">
      {@render section('createForm — Form Validation')}
      <Card variant="glass" class="p-6">
        <p class="text-sm text-muted-foreground mb-4">Gerenciamento de estado de formulário com validação por campo via valibot.</p>
        <form onsubmit={demoForm.handleSubmit} class="space-y-4 max-w-sm">
          <div class="space-y-1.5">
            <label class="block text-sm font-medium text-muted-foreground">Nome</label>
            <input type="text" placeholder="Seu nome"
              value={demoForm.values.name}
              oninput={(e) => demoForm.setFieldValue('name', (e.target as HTMLInputElement).value)}
              onblur={() => demoForm.setFieldTouched('name')}
              class="w-full rounded-[--radius] border bg-input px-3 py-2 text-sm text-foreground placeholder:text-muted-foreground focus:outline-none focus:ring-2 focus:ring-ring {demoForm.touched.name && demoForm.errors.name ? 'border-destructive' : 'border-border'}" />
            {#if demoForm.touched.name && demoForm.errors.name}
              <p class="text-xs text-destructive">{demoForm.errors.name}</p>
            {/if}
          </div>
          <div class="space-y-1.5">
            <label class="block text-sm font-medium text-muted-foreground">E-mail</label>
            <input type="email" placeholder="email@exemplo.com"
              value={demoForm.values.email}
              oninput={(e) => demoForm.setFieldValue('email', (e.target as HTMLInputElement).value)}
              onblur={() => demoForm.setFieldTouched('email')}
              class="w-full rounded-[--radius] border bg-input px-3 py-2 text-sm text-foreground placeholder:text-muted-foreground focus:outline-none focus:ring-2 focus:ring-ring {demoForm.touched.email && demoForm.errors.email ? 'border-destructive' : 'border-border'}" />
            {#if demoForm.touched.email && demoForm.errors.email}
              <p class="text-xs text-destructive">{demoForm.errors.email}</p>
            {/if}
          </div>
          <div class="flex items-center gap-3">
            <Button type="submit" loading={demoForm.isSubmitting} disabled={!demoForm.isDirty}>
              {demoForm.isSubmitting ? 'Enviando...' : 'Enviar'}
            </Button>
            {#if demoForm.isDirty}
              <span class="text-xs text-muted-foreground">Formulário modificado</span>
            {/if}
          </div>
          {#if formFeedback}
            <p class="text-xs text-emerald-500">{formFeedback}</p>
          {/if}
        </form>
      </Card>
    </div>

    <div id="createI18n">
      {@render section('createI18n — Internationalization')}
      <Card variant="glass" class="p-6">
        <p class="text-sm text-muted-foreground mb-4">Tradução reativa com troca de locale em tempo real e suporte a parâmetros.</p>
        <div class="flex flex-wrap items-center gap-3 mb-4">
          {#each i18n.locales as loc}
            <Button size="sm" variant={i18n.locale === loc ? 'default' : 'outline'} onclick={() => i18n.setLocale(loc)}>
              <Globe size={14} class="mr-1" /> {loc === 'pt' ? 'Português' : 'English'}
            </Button>
          {/each}
        </div>
        <div class="rounded-md border bg-muted/30 p-4 space-y-2">
          <p class="text-sm"><span class="font-medium">greeting:</span> {i18n.t('greeting')}</p>
          <p class="text-sm"><span class="font-medium">farewell:</span> {i18n.t('farewell')}</p>
          <p class="text-sm"><span class="font-medium">count(5):</span> {i18n.t('count', { n: 5 })}</p>
          <p class="text-xs text-muted-foreground mt-2">Locale ativo: <span class="font-mono">{i18n.locale}</span></p>
        </div>
      </Card>
    </div>

    <div id="queryCache">
      {@render section('queryCache — Cache Management')}
      <Card variant="glass" class="p-6">
        <p class="text-sm text-muted-foreground mb-4">Manipulação direta do cache de queries com <span class="font-mono text-xs">setQueryData()</span> e <span class="font-mono text-xs">invalidateQuery()</span>.</p>
        <div class="flex flex-wrap items-center gap-3">
          <Button size="sm" onclick={demoSetCache}>
            <Database size={14} class="mr-1" /> setQueryData
          </Button>
          <Button size="sm" variant="outline" onclick={demoInvalidate}>
            <RefreshCw size={14} class="mr-1" /> invalidateQuery
          </Button>
        </div>
        {#if cacheFeedback}
          <p class="text-xs text-muted-foreground mt-3">{cacheFeedback}</p>
        {/if}
      </Card>
    </div>
  </div>

  <footer class="mt-16 py-8 border-t text-center text-xs" style="border-color: var(--border); color: var(--muted-foreground)">
    bindrunes — MIT License
  </footer>
</div>
