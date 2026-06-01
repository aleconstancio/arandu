<script lang="ts">
  import { Card, SectionHeader, Badge } from '@thoth/@thoth/bindrunes';
</script>

<svelte:head><title>Architecture Guide — @thoth/bindrunes</title></svelte:head>

<div class="space-y-8">
  <header>
    <h1 class="text-3xl font-bold" style="color: var(--foreground);">Architecture Guide</h1>
    <p class="text-sm mt-2" style="color: var(--muted-foreground);">How @thoth/bindrunes structures data flow, state management, and component composition.</p>
  </header>

  <!-- Data Flow -->
  <div>
    <h2 class="text-xl font-semibold mb-4" style="color: var(--foreground);">Data Flow</h2>
    <Card variant="glass" class="p-6">
      <div class="space-y-4 text-sm" style="color: var(--muted-foreground);">
        <div class="flex items-start gap-3">
          <Badge variant="primary">1</Badge>
          <div>
            <p class="font-semibold" style="color: var(--foreground);">API Layer</p>
            <p><code class="mono text-xs">createApiClient</code> provides typed HTTP methods (get/post/put/delete) with Bearer auth.</p>
          </div>
        </div>
        <div class="flex items-start gap-3">
          <Badge variant="primary">2</Badge>
          <div>
            <p class="font-semibold" style="color: var(--foreground);">Query Layer</p>
            <p><code class="mono text-xs">createQuery</code> manages fetching, caching, dedup, and background refetch. Returns reactive loading/error/data states.</p>
          </div>
        </div>
        <div class="flex items-start gap-3">
          <Badge variant="primary">3</Badge>
          <div>
            <p class="font-semibold" style="color: var(--foreground);">Component Layer</p>
            <p>Components receive data via props. <code class="mono text-xs">DataTable</code>, <code class="mono text-xs">MetricCard</code>, <code class="mono text-xs">Alert</code> render the data. <code class="mono text-xs">PageLoading</code> handles loading states.</p>
          </div>
        </div>
        <div class="flex items-start gap-3">
          <Badge variant="primary">4</Badge>
          <div>
            <p class="font-semibold" style="color: var(--foreground);">Mutation Layer</p>
            <p><code class="mono text-xs">createMutation</code> handles create/update/delete with optimistic updates. Calls <code class="mono text-xs">invalidateQuery</code> to refresh cached data.</p>
          </div>
        </div>
      </div>
    </Card>
  </div>

  <!-- Auth Pattern -->
  <div>
    <h2 class="text-xl font-semibold mb-4" style="color: var(--foreground);">Auth Pattern</h2>
    <Card variant="glass" class="p-6">
      <pre class="p-4 rounded text-xs overflow-x-auto mono" style="background: var(--muted); color: var(--foreground);"><code>{`// lib/api.ts — centralized auth + API
import { createApiClient, createAuth } from '@thoth/@thoth/bindrunes';

export const auth = createAuth();
export const api = createApiClient({
  baseUrl: import.meta.env.VITE_API_URL,
  getToken: () => auth.token,
});

// +layout.svelte — route guard
<AuthGuard>
  {@render children()}
</AuthGuard>

// Any page — reactive auth state
const auth = createAuth();
if (auth.isAuthenticated) { ... }`}</code></pre>
    </Card>
  </div>

  <!-- Theme Architecture -->
  <div>
    <h2 class="text-xl font-semibold mb-4" style="color: var(--foreground);">Theme Architecture</h2>
    <Card variant="glass" class="p-6">
      <div class="space-y-3 text-sm" style="color: var(--muted-foreground);">
        <p><strong style="color: var(--foreground);">Token layers:</strong></p>
        <ul class="list-disc list-inside space-y-1 ml-4">
          <li><code class="mono text-xs">tokens.base</code> — Required: surfaces, accents, borders</li>
          <li><code class="mono text-xs">tokens.variants</code> — Derived: hover/glow states via OKLCH</li>
          <li><code class="mono text-xs">tokens.motion</code> — Animation duration and easing</li>
          <li><code class="mono text-xs">tokens.sidebar</code> — Sidebar-specific tokens</li>
          <li><code class="mono text-xs">tokens.context</code> — Z-index scale</li>
        </ul>
        <p class="mt-3"><strong style="color: var(--foreground);">Runtime switching:</strong> <code class="mono text-xs">createTheme</code> writes <code class="mono text-xs">data-theme</code> on <code class="mono text-xs">&lt;html&gt;</code>. Each preset CSS file scopes tokens under <code class="mono text-xs">[data-theme="name"]</code>.</p>
        <p><strong style="color: var(--foreground);">Custom themes:</strong> Use <code class="mono text-xs">createThemeBuilder</code> to generate from a palette, or <code class="mono text-xs">extendTheme</code> to inherit from a preset.</p>
      </div>
    </Card>
  </div>

  <!-- Composable Pattern -->
  <div>
    <h2 class="text-xl font-semibold mb-4" style="color: var(--foreground);">Composable Pattern (createX)</h2>
    <Card variant="glass" class="p-6">
      <pre class="p-4 rounded text-xs overflow-x-auto mono" style="background: var(--muted); color: var(--foreground);"><code>{`// Every composable follows this pattern:
export function createMyThing(options: Options): Result {
  let state = $state(initial);        // reactive state
  let derived = $derived(expr);       // computed values

  $effect(() => {
    // setup: subscribe, addEventListener, etc.
    return () => cleanup;             // teardown
  });

  return {
    get state() { return state; },    // getter for $state
    get derived() { return derived; },
    action() { /* modify state */ },
  };
}`}</code></pre>
    </Card>
  </div>
</div>
