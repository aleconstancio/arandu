# Thoth Frontend

> Svelte 5 components, bindrunes library consumption, dashboard.

## Stack
- Svelte 5 with runes (`$state`, `$derived`, `$effect`, `$props`, `$bindable`)
- bindrunes component library (published npm package)
- Biome: tabs, double quotes, semicolons, 100-char width
- TypeScript strict mode

## Rules
- **Svelte 5 runes only** — no legacy stores, no `export let`, no `$:`, no `on:click`
- No traditional Svelte stores (`writable`, `readable`, `derived`)
- `.svelte.ts` extension for TypeScript modules containing runes

## `createX()` Composable Pattern

```ts
export function createMyThing(options: Options): Result {
  let state = $state(initial);
  let derived = $derived(state > 0);

  $effect(() => {
    return () => cleanup;
  });

  return {
    get state() { return state; },
    get derived() { return derived; },
    action() { /* modify state */ },
  };
}
```

All reactive state uses getters in return object. Export types alongside function.
Keep state private — expose only what consumers need.

## Adding Components
1. Create `.svelte` in `apps/thoth-web/src/lib/components/`
2. Export from `apps/thoth-web/src/lib/index.ts`
3. Add showcase to `apps/thoth-docs/src/routes/+page.svelte`
4. Write tests if interactive

## Adding Composables
1. Create `.svelte.ts` in `libs/ui/src/utils/`
2. Follow `createX()` pattern
3. Add barrel export + type export in `index.ts`
4. Write tests

## Dependencies
bindrunes (component library — provides bits-ui primitives, valibot validation, createX composables),
lucide-svelte (icons), mode-watcher (dark/light), svelte-sonner (toasts)

Note: bindrunes provides bits-ui, valibot, and createX() composables as transitive dependencies.
Thoth-web wraps bindrunes' createX() with `useX()` naming convention.
