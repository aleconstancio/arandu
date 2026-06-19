---
name: sentry-svelte-sdk
description: Full Sentry SDK setup for Svelte and SvelteKit. Use when asked to "add Sentry to Svelte", "add Sentry to SvelteKit", "install @sentry/sveltekit", or configure error monitoring, tracing, session replay, or logging for Svelte or SvelteKit applications.
license: Apache-2.0
compatibility: opencode
---

# Sentry Svelte SDK

Opinionated wizard that scans your project and guides you through complete Sentry setup for Svelte and SvelteKit.

## Phase 1: Detect

```bash
cat package.json | grep -E '"svelte"|"@sveltejs/kit"|"@sentry/svelte"|"@sentry/sveltekit"'
ls svelte.config.js svelte.config.ts vite.config.ts vite.config.js 2>/dev/null
```

## Phase 2: Install

```bash
npm install @sentry/sveltekit --save
```

## Phase 3: Configure

### Client-side init (`src/hooks.client.ts`)

```typescript
import * as Sentry from "@sentry/sveltekit";

Sentry.init({
  dsn: import.meta.env.PUBLIC_SENTRY_DSN,
  environment: import.meta.env.MODE,
  tracesSampleRate: 1.0,
  integrations: [Sentry.replayIntegration()],
  replaysSessionSampleRate: 0.1,
  replaysOnErrorSampleRate: 1.0,
});

export const handleError = Sentry.handleErrorWithSentry();
```

### Server-side init (`src/hooks.server.ts`)

```typescript
import * as Sentry from "@sentry/sveltekit";

export const handleError = Sentry.handleErrorWithSentry();
export const handle = Sentry.sentryHandle();
```

## Verification

```svelte
<button onclick={() => { throw new Error("Sentry test"); }}>
  Test Error
</button>
```
