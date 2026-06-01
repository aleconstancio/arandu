# Thoth - Agentic Intelligence Handler

Thoth is a modular Go + Svelte platform for building LLM-powered agents. It provides shared libraries and components consumed by [Maze](https://github.com/aleconstancio/maze) (Discord cognitive bot) and [Vico](https://github.com/aleconstancio/vico) (legal automation).

## Prerequisites

- [Go](https://go.dev/dl/) 1.24+
- [Bun](https://bun.sh/) (JavaScript runtime & package manager)
- [Nix](https://nixos.org/) with [direnv](https://direnv.net/) (optional, for dev shell)
- [Docker](https://docs.docker.com/get-docker/) (optional, for containerized deployment)

## Quick Start

```bash
# Clone
git clone https://github.com/aleconstancio/thoth.git
cd thoth

# Install JS dependencies
bun install

# Run the dashboard
bun run dev:web

# Run the component docs
bun run dev:docs
```

If using Nix + direnv, the dev shell provides Go, Bun, and Node.js automatically.

## Repository Structure

```
thoth/
├── go.work                    # Go workspace
│
├── go-libs/                   # Go back-end libraries
│   ├── agent/                 Unified agentic pipeline orchestrator
│   ├── gateway/               Cognitive engine interfaces + types
│   ├── identity/              Event-sourced participant identity
│   ├── intelligence/          Content classifier (27 categories)
│   ├── maat/                  MMU / context engineering engine
│   ├── persona/               Identity + overlay + adaptive memory
│   └── util/                  Shared Go utilities
│       ├── timeutil/          Brasilia timezone helpers
│       ├── env/               Env var loading + defaults
│       ├── idgen/             Prefixed UUID generation
│       ├── httperror/         Structured HTTP error responses
│       ├── ctxutil/           Typed context key-value helpers
│       ├── brformat/          Brazilian formatting + CNJ regex
│       └── middleware/        HTTP middleware (CORS, security headers)
│
├── libs/ui/                   bindrunes - Svelte 5 component library
│
└── apps/
    ├── thoth-web/             Dashboard SPA (SvelteKit)
    └── thoth-docs/            Component documentation catalog
```

## Go Libraries

| Library | Import Path | Description |
|---------|-------------|-------------|
| `agent` | `thoth/go-libs/agent` | Agentic pipeline orchestrator (ingest -> classify -> retrieve -> gate -> generate -> validate -> learn) |
| `gateway` | `thoth/go-libs/gateway` | `GatewayRepository`, `LLMClient`, `Messenger` interfaces + types |
| `identity` | `thoth/go-libs/identity` | Event-sourced `StanceEvent` projection -> `ParticipantProjection` |
| `intelligence` | `thoth/go-libs/intelligence` | `ClassifyDetailed()` + `AnalyzeTone()` - zero-dependency classification |
| `maat` | `thoth/go-libs/maat` | Budgeted context assembly: retrieve -> dedup -> allocate -> gate -> render |
| `persona` | `thoth/go-libs/persona` | Identity profiles, style overlays, adaptive memory, `Resolver` |
| `util/*` | `thoth/go-libs/util/*` | Shared utilities (timezone, env, ID gen, HTTP errors, middleware) |

## Frontend

`bindrunes` is a full-scaffold design system — 65 components + 22 utilities — organized into layers:

### Components
| Category | Components |
|----------|------------|
| Foundation | Button, Card, Input, Spinner, Skeleton, Badge, Progress, Kbd |
| Forms | Form, Select, Switch, Checkbox, Label |
| Feedback | Alert, StatusChip, MetricCard, EmptyState, ErrorBoundary, PageLoading, Suspense |
| Overlays | Dialog, DropdownMenu, Tooltip, Omnibar, Sheet, Popover, Popconfirm |
| Navigation | Tabs, DataTable, Pagination, SectionHeader, Accordion |
| Data | DataChart (Chart.js wrapper) |
| Input | FileUpload (drag-and-drop), RichTextEditor (ProseMirror markdown) |
| Dashboard | DashboardShell, DashboardShellRight, DashboardShellTopnav, DashboardShellSplit, NavMenu, Sidebar (13 components), ThemeToggle, ThemeBuilder |
| Auth | AppProvider, AuthGuard |

### Composables (Data Layer)
| Composable | Purpose |
|------------|---------|
| `createQuery` | Reactive data fetching with cache dedup, SWR, retry, polling, window focus refetch |
| `createMutation` | Mutation lifecycle (idle → loading → success/error) with callbacks |
| `createTable` | Reactive DataTable state: sorting, filtering, pagination, row selection |
| `invalidateQuery` | Mark cache stale, trigger background refetch |
| `setQueryData` | Direct cache injection for optimistic updates |

### Composables (Application)
| Composable | Purpose |
|------------|---------|
| `createForm` | Typesafe valibot form validation with touched/dirty tracking |
| `createWizard` | Multi-step form wizard with per-step validation |
| `createToast` | Typed svelte-sonner wrapper with action support |
| `createAuth` | Reactive token management with user/roles/permissions/tenantId |
| `createAccess` | RBAC access control with role/permission checking |
| `createI18n` | Reactive locale switching with interpolation |
| `createTheme` | Runtime theme switching with 7 built-in presets |
| `createThemeBuilder` | Generate full OKLCH theme from partial palette |
| `extendTheme` | Inherit from preset and override specific tokens |
| `createApiClient` | Typed fetch wrapper with Bearer auth |
| `createStorage` | Typed localStorage with prefix scoping |
| `createEnv` | Typed env var accessor |
| `useChartTheme` | Read CSS tokens for Chart.js theming |
| `RealtimeClient` | SSE client with reconnection + gap detection |

Full API reference: [`libs/ui/README.md`](libs/ui/README.md)

## Development

```bash
# Lint (JS + Go)
make lint

# Format (JS + Go)
make format

# Typecheck
make check

# Test (JS + Go)
make test

# Build all
make build
```

## Testing

```bash
# Run all tests
make test

# Go tests only
make test-go

# JS tests only
make test-js

# JS tests with filter
cd libs/ui && npx vitest run __tests__/queryCache.test.ts
```

## Docker

```bash
# Build and run with docker-compose
docker-compose up --build

# Or build individually
docker build -t thoth-api .
docker build -t thoth-web -f apps/thoth-web/Dockerfile .
```

## Consumers

- **Maze** (`/home/ale/Projects/maze`) - Discord cognitive bot. Imports: gateway, identity, intelligence, persona, util/timeutil
- **Vico** (`/home/ale/Projects/vico`) - Legal automation platform. Imports: maat, util/middleware

## License

MIT License - see [LICENSE](LICENSE) for details.
