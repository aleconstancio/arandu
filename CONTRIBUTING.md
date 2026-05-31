# Contributing to Thoth

Thank you for your interest in contributing to Thoth!

## Development Setup

1. Clone the repository
2. Install dependencies: `bun install`
3. Start the dev server: `bun run dev:web`
4. Start the component docs: `bun run dev:docs`

### Using Nix

If you have Nix + direnv installed, the dev shell provides all required tools automatically.

## Code Style

### JavaScript/TypeScript

- Formatter/Linter: **Biome** — `make format` / `make lint`
- Tabs for indentation, double quotes, semicolons, 100-char width
- `strict: true` in TypeScript — no implicit any, no unchecked indexed access

### Svelte

- **Svelte 5 runes** — `$state`, `$derived`, `$effect`, `$props`, `$bindable`. No legacy `export let`, `$:`, or `on:click`.
- No traditional Svelte stores (`writable`, `readable`, `derived`) — use runes or `setContext`/`getContext`.
- `.svelte.ts` extension for TypeScript modules that contain runes.

### `createX()` Composable Pattern

All reactive utilities follow this pattern:

```ts
// libs/ui/src/utils/createMyThing.svelte.ts
export function createMyThing(options: Options): Result {
  let state = $state(initial);
  let derived = $derived(state > 0);

  $effect(() => {
    // setup: subscribe, addEventListener, etc.
    return () => cleanup;
  });

  return {
    get state() { return state; },    // getters for $state access
    get derived() { return derived; },
    action() { /* modify state */ },
  };
}
```

Key rules:
- All reactive state uses getters (not public fields) in the return object
- Export types alongside the function
- Keep state private — expose only what consumers need
- No JSDoc comments — use the library README for documentation

### Go

- Linter: **golangci-lint**
- Run `golangci-lint run ./...` from the `go-libs/` directory
- Follow standard Go conventions (`gofmt`, `goimports`)

## Front-end Architecture

```
libs/ui/src/
├── index.ts                     # barrel exports — update when adding utilities
├── components/                  # Svelte components (.svelte)
├── actions/                     # Svelte use: actions
├── i18n/                        # locale dictionaries
│   └── pt-BR.ts                 # default Portuguese dictionary
├── styles/                      # Tailwind presets, utilities, base reset
└── utils/                       # composables + utilities (.ts or .svelte.ts)
    ├── createAuth.svelte.ts
    ├── createForm.svelte.ts
    ├── createI18n.svelte.ts
    ├── createMutation.svelte.ts
    ├── createQuery.svelte.ts
    ├── queryCache.ts            # module-level cache (no runes, plain TS)
    └── ...
```

### Adding a new component

1. Create `.svelte` in `libs/ui/src/components/`
2. Export from `libs/ui/src/index.ts`
3. Add showcase to `apps/thoth-docs/src/routes/+page.svelte`
4. Write tests in `libs/ui/__tests__/` if the component has interactive behavior

### Adding a new composable

1. Create `.svelte.ts` in `libs/ui/src/utils/` (use .ts if no runes needed)
2. Follow the `createX()` pattern above
3. Add barrel export + type export in `index.ts`
4. Add showcase to `apps/thoth-docs`
5. Write tests — plain TypeScript tests go in `libs/ui/__tests__/`

### Adding a new theme preset

1. Create `{name}.css` in `libs/ui/src/styles/themes/`
2. Define all tokens under `[data-theme="{name}"]`
3. Add to the themes list in `createTheme.svelte.ts`
4. Add to docs and changelog

### Adding a new locale dictionary

1. Create `libs/ui/src/i18n/{locale}.ts` exporting a `Dict`
2. Keys follow `"domain.ComponentName.string_key"` convention
3. Add to `apps/thoth-docs` i18n showcase to demonstrate locale switching

## Dependencies

- `bits-ui` — headless primitives (Button, Dialog, Select, Tooltip, etc.)
- `valibot` — schema validation for `createForm`
- `lucide-svelte` — icons
- `mode-watcher` — dark/light mode
- `svelte-sonner` — toasts
- `chart.js` + `svelte-chartjs` — data visualization (peer dep)
- `prosemirror-*` — rich text editing (bundled)
- `@microsoft/fetch-event-source` — SSE (optional)
- `localforage` — IndexedDB (optional)

Prefer lightweight, tree-shakeable dependencies. Avoid adding runtime deps without strong justification.

## Testing

### JavaScript

```bash
# Run all JS tests
make test-js

# Run specific test file
cd libs/ui && npx vitest run __tests__/queryCache.test.ts

# Watch mode
cd libs/ui && npx vitest
```

Tests for pure utilities (`queryCache`, formatters, etc.) run as plain TypeScript. Tests for `createQuery`, `createMutation`, `createForm`, and `createI18n` require the Svelte compiler. Structure tests as `it.todo` stubs if the vitest config's Svelte plugin isn't set up yet.

### Go

```bash
make test-go
```

Tests use the standard `testing` package. Each Go module has its own `_test.go` files.

## Pull Requests

1. Create a feature branch from `main`
2. Make your changes
3. Run `make lint` and `make test` to verify
4. Update documentation (README, libs/ui/README.md, thoth-docs)
5. Submit a pull request

## Commit Messages

Use conventional commits. Examples:

- `feat(ui): add createQuery composable with cache dedup`
- `feat(ui): add createForm with valibot validation`
- `feat(web): wire auth into login and dashboard`
- `fix(ui): resolve stale-time check in createQuery`
- `docs: add bindrunes README with API reference`
- `chore: update dependencies`

## License

By contributing, you agree that your contributions will be licensed under the MIT License.
