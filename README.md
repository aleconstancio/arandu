# Thoth — Agentic Intelligence Handler

Thoth is a modular Go + Svelte platform for building LLM-powered agents. It provides the shared libraries and components consumed by Maze (Discord cognitive bot) and Vico (legal automation).

## Repository Structure

```
thoth/
├── go.work                    # Go workspace (part of /home/ale/Projects/go.work)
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
├── libs/ui/                   @thoth/ui — Svelte 5 component library (44 components)
│
└── apps/
    ├── thoth-web/             Thoth dashboard SPA
    └── thoth-docs/            Component documentation catalog
```

## Go Libraries Overview

| Library | Import Path | Description | Used By |
|---------|-------------|-------------|---------|
| `agent` | `thoth/go-libs/agent` | Agentic pipeline orchestrator (ingest → classify → retrieve → gate → generate → validate → learn) | Future consumers |
| `gateway` | `thoth/go-libs/gateway` | `GatewayRepository`, `LLMClient`, `Messenger` interfaces + `MemoryCapsule`, `Message`, `GateResponse` types | Maze (via type aliases) |
| `identity` | `thoth/go-libs/identity` | Event-sourced `StanceEvent` projection → `ParticipantProjection` | Maze |
| `intelligence` | `thoth/go-libs/intelligence` | `ClassifyDetailed()` + `AnalyzeTone()` — zero-dependency keyword classification | Maze |
| `maat` | `thoth/go-libs/maat` | Budgeted context assembly: retrieve → dedup → allocate → gate → render | Vico |
| `persona` | `thoth/go-libs/persona` | Identity profiles, style overlays, adaptive memory, `Resolver` | Maze |
| `util/*` | `thoth/go-libs/util/*` | Shared utilities (timezone, env, ID gen, HTTP errors, middleware) | Both |

## Consumers

- **Maze** (`/home/ale/Projects/maze`) — Discord cognitive bot. Imports: gateway, identity, intelligence, persona, util/timeutil
- **Vico** (`/home/ale/Projects/vico`) — Legal automation platform. Imports: maat, util/middleware
