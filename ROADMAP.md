# Thoth Platform Roadmap

> Status dashboard consolidating all plans and specs.

## Current Status

### Completed

| Component | Status | Notes |
|-----------|--------|-------|
| Memory System | ✅ Done | Types, providers, compilers, decay strategies |
| LLM Providers | ✅ Done | Gemini and OpenRouter with VCR testing |
| MCP Adapter | ✅ Done | stdio, HTTP, SSE transports |
| Agent Pipeline | ✅ Done | Stage interface + Pipeline struct |
| Learning System | ✅ Done | LearningDispatcher + LearningExecutor |
| Worker Pattern | ✅ Done | Event-driven with routing and backlog |
| Compliance | ✅ Done | PII anonymization + grounding validation |
| Domain Packs | ✅ Done | YAML-based declarative agent config |
| Video Client | ✅ Done | Async task creation with progress streaming |
| Middleware | ✅ Done | auth, cors, ratelimit, rbac, security, sentry |
| Cost Tracking | ✅ Done | Token usage tracking and budget limits |

### In Progress

| Component | Status | Notes |
|-----------|--------|-------|
| thoth-agentd | 🔄 Active | Agent daemon with SSE streaming |
| thoth-api | 🔄 Active | CRUD API with JWT auth |
| thoth-web | 🔄 Active | Svelte 5 frontend |

## Architecture

```
Layer 3: Consumer Orchestration (Maze workers, Vico API, Polaris tickets)
   ↓ uses
Layer 2: Thoth Modules (gateway, memory, intelligence, persona, agent, worker)
   ↓ uses
Layer 1: Foundation Types (gateway types, memory types, tool types)
```

## Module Map

```
core/
├── agent/            # Pipeline runner with stage composition
├── context/          # Budgeted context assembly engine (Blueprint DSL)
└── gateway/          # Tool system, registry, MCP adapter

providers/
├── llmiface/         # LLM provider interfaces
├── openrouter/       # OpenRouter (OpenAI-compat) implementation
├── gemini/           # Gemini implementation
└── shared/           # Shared HTTP utils + VCR framework

infra/
├── auth/             # JWT + bcrypt
├── budget/           # Token budget management
├── cost/             # Token cost tracking and budget limits
├── db/               # Database connectivity and migrations
├── health/           # Health check handlers
├── resilience/       # Circuit breaker, retry, rate limiting
├── streaming/        # SSE streaming infrastructure
└── worker/           # Event-driven worker pattern

memory/               # Memory compilation, providers, decay
learning/             # Learning executor with observation pipeline
compliance/           # PII anonymization and grounding validation
identity/             # Event-sourced participant tracking
classify/             # Classifier engine (27 categories)
persona/              # Identity, overlays, policy
session/              # Session management (memory + Postgres)
packs/                # Domain pack loader + reference packs
video/                # Video generation client
util/                 # Shared utilities (errors, sse, tracing, middleware)
```

## Completed Specs

| Spec | Date | Status |
|------|------|--------|
| Thoth v0.2 Architecture | 2026-05-30 | ✅ Implemented |
| Agentic Runtime Design | 2026-06-01 | ✅ Implemented |
| Learning System Wiring | 2026-06-06 | ✅ Implemented |
| Compliance + Playwright | 2026-06-19 | ✅ Implemented |

## Future Phases

### Phase 1: Tool Calling Enhancement
- Enhanced tool registry with dynamic registration
- Tool execution loop with retry logic
- Cost tracking per tool call

### Phase 2: Pluggable Intelligence
- Generic classifier interface
- Custom scoring strategies
- Consumer-defined taxonomies

### Phase 3: Platform-Agnostic Messenger
- Remove Discord coupling from core types
- Composable messenger interfaces
- Multi-platform adapters

### Phase 4: Flexible Persona
- Overlay stacking with priority
- Team-based identity
- Dynamic overlay injection

### Phase 5: Operational Hardening
- Observability across all modules
- Rate limiting per provider/channel

## Related Plans

- `docs/superpowers/plans/2026-05-30-thoth-v0.2-architecture-implementation.md`
- `docs/superpowers/plans/2026-06-06-learning-system-wiring.md`
- `docs/superpowers/plans/2026-06-19-compliance-playwright-grounding.md`
- `.opencode/plans/thoth-platform-evolution.md`
