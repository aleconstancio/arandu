# Talos Library Platform Transformation

> Transform Talos from a full-stack platform into a Go library platform with reference applications.

## Goal

Make Talos a library-first project. The 23 Go packages in `go-libs/` are the product. `apps/talos-api`, `apps/talos-agentd`, and `cmd/talos-pack` are reference implementations showing how to consume the libraries. The Svelte frontend is removed — consumers build their own UIs.

## Scope

### Remove
- `apps/talos-web/` — Svelte dashboard (no library consumer)
- `apps/talos-docs/` — bindrunes component showcase (misaligned)
- All JS/TS tooling from build system (bun workspaces, vitest, svelte checks)

### Keep
- `go-libs/` — 23 packages (the core product)
- `apps/talos-api/` — reference REST API
- `apps/talos-agentd/` — reference agent runtime
- `cmd/talos-pack/` — Domain Pack CLI
- `domains/` — reference Domain Packs
- `templates/starter/` — starter template
- `biome.json` — Go code formatting via biome (optional, can be removed later)

---

## Phase 1: Remove Frontend Apps

### Files to delete
```
apps/talos-web/          (entire directory)
apps/talos-docs/         (entire directory)
```

### Files to modify

**`docker-compose.yml`**
- Remove `web` service (lines 61-70)

**`package.json`**
- Remove workspace config (`"workspaces": ["apps/*"]`)
- Remove all scripts except biome lint/format
- Keep `@biomejs/biome` devDependency for Go code formatting

**`.github/workflows/ci.yml`**
- Remove jobs: `lint-js`, `typecheck`, `test-js`, `build` (JS build)
- Remove `talos-web` from `docker-build` job
- Keep: `test-go`, `test-go-integration`, `lint-go`, `security-go`, `test-go-vcr`, `smoke-vico`, `build-go`, `docker-build` (api + agentd only)

**`Taskfile.yaml`**
- Remove tasks: `dev:web`, `dev:docs`, `test:js`, `lint:js`, `format:js`, `clean` (web-related paths)
- Keep: `build`, `lint:go`, `format:go`, `check`, `test:go`, `vet`, `deps`, `generate`, `sqlc`, `schema`, `pack:*`, `test:vcr*`

**`lefthook.yml`**
- Remove `lint:js` and `typecheck` from pre-commit
- Remove `lint:js` from pre-push
- Keep `lint:go`, `format:go`, `test:go`

**`flake.nix`**
- Remove `bun` and `nodejs_20` from buildInputs
- Keep `go` only

**`CONTRIBUTING.md`**
- Remove all Svelte/frontend sections (lines 23-78)
- Remove JS testing section
- Update dev setup to Go-only
- Update dependencies list to Go-only

**`README.md`**
- Remove frontend section (lines 244-288)
- Update quick start to Go-only
- Remove `bun run dev:web` and `bun run dev:docs`
- Update repository structure to reflect removal

**`.env.example`**
- Remove `VITE_API_URL` if present

---

## Phase 2: Reconcile Session Duplication

### Problem
Two divergent session packages exist:
- `go-libs/session/` — simple version (no status, basic turns, flat access)
- `apps/talos-agentd/session/` — rich version (Status, Role-based turns, tenant scoping, tool calls)

The app-local version is strictly superior and is what's actually used.

### Solution
1. Replace `go-libs/session/` contents with the app-local version (types, store interface, implementations)
2. Delete `apps/talos-agentd/session/` entirely
3. Update all imports in `apps/talos-agentd/` to use `github.com/aleconstancio/talos/go-libs/session`
4. Run `task test` to verify no breakage

### Canonical Session API
```go
type Session struct {
    ID        string
    TenantID  string
    Status    SessionStatus  // Active, Completed, Error
    Turns     []Turn
    CreatedAt time.Time
    UpdatedAt time.Time
}

type Turn struct {
    ID          string
    Role        string       // "user", "assistant", "tool"
    Content     string
    ToolCalls   []ToolCall
    ToolResults []ToolResult
    Timestamp   time.Time
}

type Store interface {
    Get(ctx context.Context, tenantID, sessionID string) (*Session, error)
    Create(ctx context.Context, session *Session) (*Session, error)
    AddTurn(ctx context.Context, tenantID, sessionID string, turn Turn, maxTurns int) error
    List(ctx context.Context, tenantID string, limit, offset int) ([]Session, error)
    Delete(ctx context.Context, tenantID, sessionID string) error
    UpdateStatus(ctx context.Context, tenantID, sessionID string, status SessionStatus) error
    CleanupExpired(ctx context.Context, maxAge time.Duration) (int, error)
}
```

---

## Phase 3: Wire Remaining agentd Features

### MCP Tool Registration
**File:** `apps/talos-agentd/service/agent.go:150`

Current state:
```go
// TODO: Wire MCP tool registration when MCP adapter is integrated
```

Implementation:
1. In `LoadConfig`, parse `MCP` field from config JSON
2. For each MCP server config, create adapter (stdio/http/sse)
3. Call `adapter.RefreshTools()` to discover tools
4. Register discovered tools with `gateway.DefaultToolRegistry`
5. Add config validation for MCP section

### Domain Pack Loading
**File:** `apps/talos-agentd/main.go`

Implementation:
1. Add `--pack` CLI flag and `TALOS_PACK` env var to config
2. If pack path is set, call `pack.Load(packPath)` at startup
3. Wire pack's persona into `PersonaSelector`
4. Wire pack's tools into tool registry
5. Wire pack's blueprint into maat engine
6. Log loaded pack name and components

---

## Phase 4: Library Quality Polish

### New Tests

**`go-libs/streaming/`** (0 → ~2 test files)
- `adapter_test.go` — test ChunkAdapter, StreamToSSE, PipelineStreamer
- `reconnection_test.go` — test ReconnectionHandler reconnect logic

**`go-libs/health/`** (0 → 1 test file)
- `health_test.go` — test Checker interface, DBChecker, composite checks

**`go-libs/budget/`** (0 → 2 test files)
- `memory_test.go` — test InMemoryTracker record/query/check
- `postgres_test.go` — test PostgresTracker with integration tag

### Architecture Fixes

**`go-libs/gateway/repositories.go`**
- Extract to `go-libs/gateway/repository/repository.go` subpackage
- Or delete if confirmed unused by external consumers

**`go-libs/agent/debate.go`**
- Replace Portuguese strings (`tipo_ato`, `evidencia`, `confianca`) with English equivalents
- Change to `act_type`, `evidence`, `confidence`

**`go-libs/video/client.go:StreamProgress`**
- Fix double-close: remove `resp.Body.Close()` on line 106, keep only the deferred close

### Documentation

Add `doc.go` to all 23+ packages:
```
go-libs/agent/doc.go
go-libs/auth/doc.go
go-libs/budget/doc.go
go-libs/compliance/doc.go
go-libs/db/doc.go
go-libs/gateway/doc.go
go-libs/health/doc.go
go-libs/identity/doc.go
go-libs/intelligence/doc.go
go-libs/learning/doc.go
go-libs/llm/gemini/doc.go
go-libs/llm/openrouter/doc.go
go-libs/llm/shared/doc.go
go-libs/llmiface/doc.go
go-libs/maat/doc.go
go-libs/memory/doc.go
go-libs/pack/doc.go
go-libs/pack/eval/doc.go
go-libs/persona/doc.go
go-libs/resilience/doc.go
go-libs/session/doc.go
go-libs/streaming/doc.go
go-libs/testing/vcr/doc.go
go-libs/video/doc.go
go-libs/worker/doc.go
go-libs/util/brformat/doc.go
go-libs/util/ctxutil/doc.go
go-libs/util/env/doc.go
go-libs/util/errors/doc.go
go-libs/util/httperror/doc.go
go-libs/util/idgen/doc.go
go-libs/util/middleware/doc.go
go-libs/util/middleware/auth/doc.go
go-libs/util/middleware/logging/doc.go
go-libs/util/middleware/sentry/doc.go
go-libs/util/pagination/doc.go
go-libs/util/retry/doc.go
go-libs/util/sse/doc.go
go-libs/util/timeutil/doc.go
go-libs/util/tracing/doc.go
```

---

## Phase 5: Build System Cleanup

### `Taskfile.yaml` — Final State
```yaml
tasks:
  build:        # Build all Go apps
  lint:         # golangci-lint
  format:       # gofmt + goimports
  check:        # go vet
  test:         # Go tests
  vet:          # go vet
  deps:         # go work sync
  generate:     # sqlc
  schema:       # JSON schema for agentd
  pack:validate: # Validate domain packs
  pack:dump:    # Dump pack summary
  pack:schema:  # Print pack JSON schema
  pack:eval:    # Run pack evals
  test:vcr:     # VCR tests
```

### `package.json` — Final State
```json
{
  "name": "talos-monorepo",
  "private": true,
  "scripts": {
    "lint": "biome check .",
    "lint:fix": "biome check --write .",
    "format": "biome check --write ."
  },
  "devDependencies": {
    "@biomejs/biome": "^2.0.0"
  }
}
```

---

## Success Criteria

1. `apps/talos-web/` and `apps/talos-docs/` are deleted
2. `go-libs/session` is the canonical session package (app-local removed)
3. agentd wires MCP tools at startup (TODO resolved)
4. agentd loads Domain Packs at startup
5. `go-libs/streaming`, `go-libs/health`, `go-libs/budget` have tests
6. All 23+ packages have `doc.go` files
7. `gateway/repositories.go` is extracted or removed
8. CI runs without JS jobs
9. `task test` passes
10. `task lint` passes

---

## Dependencies

None — this is a standalone refactoring effort. No external API changes.

## Risk

Low. The libraries are already well-structured. The main risk is breaking imports when reconciling the session package — mitigated by running `task test` after each phase.
