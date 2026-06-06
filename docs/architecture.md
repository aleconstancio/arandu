# Thoth Architecture

> Go workspace structure, shared libraries, applications.

## Top-Level

```
thoth/
├── go.work                    # Go workspace (30 modules)
├── go-libs/                   # Shared Go libraries
│   ├── agent/                 # 7-stage pipeline orchestrator + LearningDispatcher
│   ├── auth/                  # JWT + bcrypt
│   ├── db/                    # Database + migrations
│   ├── gateway/               # LLM gateway + tool system + MCP
│   │   └── mcp/               # Model Context Protocol adapter
│   ├── identity/              # Event-sourced participant identity
│   ├── intelligence/          # Content classifier (27 categories)
│   ├── llm/
│   │   ├── gemini/            # Google Gemini client
│   │   ├── openrouter/        # OpenRouter (OpenAI-compat) client
│   │   └── shared/            # Shared HTTP utils + retry + error sentinels
│   ├── llmiface/              # Platform-agnostic LLM interface + provider registry
│   ├── maat/                  # MMU / context engineering engine
│   ├── memory/                # Episodic/semantic memory
│   │   ├── compilers/
│   │   ├── providers/
│   │   └── recall/
│   ├── persona/               # Identity profiles + style overlays
│   ├── testing/
│   │   ├── dbtest/            # Test helpers
│   │   └── vcr/               # VCR test framework
│   ├── util/
│   │   ├── brformat/
│   │   ├── ctxutil/
│   │   ├── env/
│   │   ├── errors/            # Op + Msg + Err structured errors
│   │   ├── httperror/
│   │   ├── idgen/
│   │   ├── middleware/
│   │   ├── sse/
│   │   ├── timeutil/
│   │   └── tracing/
│   └── worker/                # Event-driven worker pattern
├── apps/
│   ├── thoth-agentd/          # Agentic runtime daemon
│   ├── thoth-api/             # REST API server
│   ├── thoth-docs/            # Component documentation site
│   └── thoth-web/             # Svelte 5 dashboard
├── cmd/
│   └── thoth-pack/            # Domain Pack CLI (validate, dump, schema)
├── domains/                   # Reference Domain Packs (discord, support, sales, marketing)
├── go-libs/pack/              # Domain Pack loader + validation
├── templates/starter/         # Starter project template
├── docs/superpowers/          # Design specs + implementation plans
├── Taskfile.yaml              # Canonical build system
├── docker-compose.yml         # 4 services
├── biome.json                 # JS/TS linting
└── flake.nix                  # Nix dev shell
```

## Module Dependency Chain

```
llmiface (foundation types)
  ↑
gateway (uses llmiface, adds tool system + MCP)
  ↑
agent (uses gateway, orchestrates pipeline)
  ↑
maat (context engineering, independent but used by agent)
  ↑
pack (Domain Pack loader — composes persona, tool, blueprint, eval YAML)

intelligence (independent classifier)
persona (independent identity)
identity (independent event sourcing)
memory (independent memory)
worker (independent event processing)
learning (DefaultLearningExecutor — composes memory, identity, persona)
auth (JWT + password hashing)
db (database + migrations)
util/* (foundation utilities)
llm/* (provider implementations implementing llmiface)
```

## Cross-Project Consumers

| Consumer | Imports |
|----------|---------|
| vico | auth, db, llmiface, maat, worker, util/middleware, llm/gemini, llm/openrouter |
| maze | db, gateway, identity, intelligence, persona, util/timeutil |
| thoth-web | bindrunes (npm) |
