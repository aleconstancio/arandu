# Talos Go Agentic Framework

> Transform Talos from a collection of 44 Go modules into a cohesive Go Agentic Framework.

## Goal

Make Talos a production-focused Go Agentic Framework with a single import path, opinionated defaults, a full CLI, and a developer experience that gets from zero to working agent in 5 lines of code.

## Target Developer

Go developers building LLM-powered agents who want batteries-included tooling without the Python ecosystem.

## Competitive Positioning

Not "Go's LangChain" — Talos is a production-focused agentic framework with:
- Budgeted context assembly (context engine) — unique differentiator
- Domain Packs — declarative agent configuration as data
- Compliance built-in — LGPD, PII anonymization, grounding validation
- Multi-agent debate — built into the pipeline
- MCP support — first-class Model Context Protocol

---

## Phase 1: Module Consolidation

### Current State
44 separate `go.mod` files connected via `go.work`. Each package is independently versioned but tightly coupled via replace directives.

### Target State
Single module: `github.com/aleconstancio/talos`

### Action
1. Create single `go.mod` at project root with module path `github.com/aleconstancio/talos`
2. Delete all individual `go.mod` and `go.sum` files
3. Delete `go.work` and `go.work.sum`
4. Update all import paths across the codebase
5. Run `go mod tidy` to resolve dependencies

---

## Phase 2: Directory Restructuring

### Move Commands

**Core engine:**
```
go-libs/agent/          → core/agent/
go-libs/maat/           → core/context/
go-libs/gateway/        → core/gateway/
```

**Providers:**
```
go-libs/llmiface/       → providers/llmiface/
go-libs/llm/openrouter/ → providers/openrouter/
go-libs/llm/gemini/     → providers/gemini/
go-libs/llm/shared/     → providers/shared/
```

**Domain:**
```
go-libs/memory/         → memory/
go-libs/identity/       → identity/
go-libs/minotaur/       → persona/
go-libs/session/        → session/
go-libs/learning/       → learning/
go-libs/intelligence/   → classify/
go-libs/compliance/     → compliance/
go-libs/pack/           → packs/
go-libs/pack/eval/      → packs/eval/
domains/*               → packs/reference/
```

**Infrastructure:**
```
go-libs/db/             → infra/db/
go-libs/auth/           → infra/auth/
go-libs/worker/         → infra/worker/
go-libs/health/         → infra/health/
go-libs/budget/         → infra/budget/
go-libs/resilience/     → infra/resilience/
go-libs/streaming/      → infra/streaming/
```

**Utilities:**
```
go-libs/util/errors/       → util/errors/
go-libs/util/middleware/   → util/middleware/
go-libs/util/idgen/        → util/idgen/
go-libs/util/timeutil/     → util/timeutil/
go-libs/util/ctxutil/      → util/ctxutil/
go-libs/util/env/          → util/env/
go-libs/util/sse/          → util/sse/
go-libs/util/retry/        → util/retry/
go-libs/util/tracing/      → util/tracing/
go-libs/util/brformat/     → util/brformat/
go-libs/util/httperror/    → util/httperror/
go-libs/util/pagination/   → util/pagination/
go-libs/util/middleware/auth/    → util/middleware/auth/
go-libs/util/middleware/logging/ → util/middleware/logging/
go-libs/util/middleware/sentry/  → util/middleware/sentry/
go-libs/util/middleware/cors/    → util/middleware/cors/
go-libs/util/middleware/ratelimit/ → util/middleware/ratelimit/
go-libs/util/middleware/rbac/     → util/middleware/rbac/
go-libs/util/middleware/security/ → util/middleware/security/
```

**Standalone:**
```
go-libs/video/          → video/
go-libs/testing/vcr/    → util/vcr/
```

---

## Phase 3: Framework Facade (`talos/` package)

### Files to Create

**`talos/server.go`** — Main entry point:
```go
package talos

type Server struct {
    config    *Config
    logger    *slog.Logger
    session   session.Store
    memory    memory.MemoryProvider
    agent     *agent.Agent
    http      *http.Server
}

func NewServer(opts ...Option) *Server
func (s *Server) Run(ctx context.Context) error
func (s *Server) Chat(ctx context.Context, req ChatRequest) (*ChatResponse, error)
func (s *Server) Stream(ctx context.Context, sessionID string) <-chan Event
```

**`talos/options.go`** — Configuration options:
```go
type Option func(*Config)

func WithProvider(name string, cfg ProviderConfig) Option
func WithModel(model string) Option
func WithOpenRouter(apiKey string) Option
func WithGemini(apiKey string) Option
func WithPack(packPath string) Option
func WithSessionStore(store session.Store) Option
func WithMemoryStore(store memory.MemoryProvider) Option
func WithPersonaResolver(resolver *persona.Resolver) Option
func WithCompliance(profile ComplianceProfile) Option
func WithMCP(name string, cfg MCPConfig) Option
func WithPort(port int) Option
func WithJWTSecret(secret string) Option
func WithDatabase(url string) Option
func WithDefaults() Option
```

**`talos/config.go`** — Configuration loading:
```go
type Config struct {
    Port            int                        `yaml:"port" env:"TALOS_PORT"`
    DefaultModel    string                     `yaml:"default_model" env:"TALOS_DEFAULT_MODEL"`
    Providers       map[string]ProviderConfig  `yaml:"providers"`
    MCP             map[string]MCPConfig       `yaml:"mcp"`
    PackPath        string                     `yaml:"pack" env:"TALOS_PACK"`
    DatabaseURL     string                     `yaml:"database_url" env:"DATABASE_URL"`
    JWTSecret       string                     `yaml:"jwt_secret" env:"TALOS_JWT_SECRET"`
    SessionMaxAge   time.Duration              `yaml:"session_max_age"`
    SessionMaxTurns int                        `yaml:"session_max_turns"`
}

func Load(path string) (*Config, error)
func LoadFromEnv() *Config
```

**`talos/defaults.go`** — Sensible defaults:
```go
func defaultConfig() *Config {
    return &Config{
        Port:            8081,
        DefaultModel:    "openai/gpt-4o",
        DefaultProvider: "openrouter",
        SessionMaxAge:   24 * time.Hour,
        SessionMaxTurns: 100,
    }
}
```

---

## Phase 4: CLI

### Files to Create

**`cmd/talos/main.go`** — CLI entry point:
```go
package main

func main() {
    app := &cli.App{
        Name:  "talos",
        Usage: "Go Agentic Framework",
        Commands: []*cli.Command{
            newCommand(),
            runCommand(),
            packCommand(),
        },
    }
    app.Run(os.Args)
}
```

**`cmd/talos/new.go`** — Scaffold new project

**`cmd/talos/run.go`** — Start agent daemon

**`cmd/talos/pack.go`** — Pack management (move from cmd/talos-pack)

---

## Phase 5: Defaults & Developer Experience

### What `WithDefaults()` Provides

- Session store: In-memory (100 turns max, 24h expiry)
- Memory store: In-memory
- LLM gateway: Single-provider, default model
- Pipeline: Full 7-stage with permissive gater and no-op validator
- Context engine: Default blueprint with 4000 token budget
- SSE broker: In-memory
- Rate limiter: 100 req/min
- Health checks: Shallow + deep

### What Requires Explicit Config

- Database URL (for persistent sessions/memory)
- Domain Pack path
- MCP servers
- Compliance profiles
- Custom persona resolver
- JWT secret (for multi-tenant)

---

## Phase 6: Starter Template

### Rewrite `templates/starter/`

**`main.go`:**
```go
package main

import (
    "context"
    "log"
    "os"

    "github.com/aleconstancio/talos"
)

func main() {
    s := talos.NewServer(
        talos.WithOpenRouter(os.Getenv("OPENROUTER_API_KEY")),
        talos.WithPack("./pack"),
        talos.WithDefaults(),
    )
    if err := s.Run(context.Background()); err != nil {
        log.Fatal(err)
    }
}
```

---

## Phase 7: Documentation

### README.md Rewrite

Position as a framework:
- Quick start with `talos new` and `talos run`
- Feature list emphasizing unique capabilities
- Import paths showing the clean API
- Architecture diagram

---

## Key Renames

| Old | New | Why |
|-----|-----|-----|
| `go-libs/maat/` | `core/context/` | "maat" is Egyptian mythology — not self-documenting |
| `go-libs/minotaur/` | `persona/` | "minotaur" is mythology — not self-documenting |
| `go-libs/intelligence/` | `classify/` | More descriptive of what it does |
| `go-libs/pack/` | `packs/` | Plural for consistency |
| `domains/` | `packs/reference/` | Packs belong with the pack system |
| `go-libs/llm/` | `providers/` | More descriptive |

---

## Success Criteria

1. Single `go.mod` at project root
2. `talos/` package with `NewServer()`, `Run()`, `With*()` options
3. `talos.yaml` config file support
4. `talos new`, `talos run`, `talos pack` CLI commands
5. All imports use `github.com/aleconstancio/talos/...` paths
6. `WithDefaults()` provides working agent with zero config
7. Starter template is agent-first (10-line main.go)
8. README positions Talos as a framework
9. All tests pass
10. Both reference apps (talos-api, talos-agentd) still work

---

## Risk

High. This is a full restructuring of the codebase. The main risks are:
1. Import path migration is mechanical but touches every file
2. Module dependency resolution after consolidation
3. Breaking changes for external consumers (Maze, Vico)

Mitigation: Phase the work carefully, test after each phase.
