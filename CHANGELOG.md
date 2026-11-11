# Changelog

All notable changes to Arandu will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [2.6.0] - 2026-11-11

### Fixed

- **Panic on the default path.** `Server.complianceAnonymizer` was a
  `*compliance.PipelineAnonymizer`; with compliance disabled that is a nil
  pointer, and storing it in the assembler's `Anonymizer` interface field
  produced a non-nil interface holding nil. The assembler's nil check passed and
  `Anonymize` dereferenced nil, so `Chat` panicked for any host that used
  neither `WithMemoryStore` nor `WithPromptEngine`. Introduced in v2.5.0; the
  field is now the `corecompliance.Anonymizer` interface, so disabled is a real
  nil. Regression test fails on v2.5.0 with `nil pointer dereference`.
- `WithCompliance("lgpd")` now redacts CPF and CNPJ, not only email and phone.

### Changed

- **`WithLearning` refuses at wire time.** The pipeline never produces
  observations: `convertToObservations` reads only `StanceUpdates`,
  `PersonaAdjust` and `LearningSummary`, and `GatewayGenerator` sets none of
  them because no classifier stage is wired. A dispatcher would run and discard
  every result, which is why the option logged `"learning system enabled"` and
  did nothing. It now returns an error naming the limitation.
- `Server.learningDispatcher` and `Server.learningExecutor` removed; they were
  written and never read.

### Note

The same structural gap makes `apps/agentd`'s learning inert: its dispatcher is
called, but it receives the same empty result. Fixing it needs a classifier
stage that emits stances or persona adjustments, tracked separately.

## [2.5.0] - 2026-11-11

### Fixed

- `WithCompliance` was accepted, logged `"compliance enabled"` and never attached
  the anonymizer: hosts got zero redaction. The anonymizer now reaches the
  context assembler, and the streaming path (`Server.Stream` and `handleStream`)
  redacts the outbound prompt and history as well.
- `WithPromptEngine` is rejected at wire time when the supplied engine carries no
  anonymizer, instead of silently no-opping under a compliance profile.

### Changed

- `WithCompliance("vico")` is removed from the engine core: product profiles
  belong to the product pack (ADR 0002). Unknown profiles fail with an
  actionable error naming the real path.
- `WithVectorStore`, `WithMCP` and `WithPack` are documented as deprecated and
  log a wire-time warning naming the replacement (`engine/memory/vector` used
  directly, `apps/agentd`). They are removed in v3.

### Added

- `boundary/boundary_test.go` enforces the engine boundary: no product import
  from `engine/`, `domain/`, `behavior/` or `infra/`; no façade import of
  `extensions/legal`; no import of `extensions/legal` outside itself.
- `prompt.Engine.Anonymizer()` read-only accessor, so wiring and hosts can verify
  redaction without mutating the engine.

## [2.4.0] - 2026-11-09

### Added
- Runtime API goals surface: `GET /v1/goals/{run_id}`, pause and resume, with
  tenant scoping, terminal-state conflicts and disabled-mode 503.
- Runtime API usage surface: `GET /v1/usage` with period/grouping filters and
  integer micro-cent, token and model breakdowns.
- Runtime API provider surface: inventory plus auth start/complete/cancel/logout;
  reads never start an auth flow.
- Optional `control.Service` injection into the agent runtime, exposing bounded
  self-management tools without an HTTP surface.

## [2.3.0] - 2026-11-09

### Security
- **Dependency vulnerabilities resolved** (govulncheck actionable findings 8 → 0): `mapstructure/v2` v2.3.0, `runc` v1.3.6, `x/text` v0.39.0, `grpc` v1.83.1, `docker` v28.5.2 (+ selinux/urfave/cli/netlink/netns)
- govulncheck in CI scoped to shipping packages (test-only `infra/db/dbtest` helper has an unfixed `docker/docker` finding that never reaches release binaries)

### Added
- Durable run runtime (`behavior/run`) with in-memory and PostgreSQL stores,
  events, checkpoints, leases, cancel/resume and a standard HTTP/SSE Runtime API
  in `apps/agentd`.
- Bounded goals (`behavior/goal`), variant fanout/comparison/fusion
  (`behavior/variants`), anchored revision walkthrough (`behavior/walkthrough`),
  context accounting (`engine/core/agent/context`) and integer usage/cost
  aggregation (`behavior/usage`).
- Provider adapter protocol/registry, task-category router, agent permission
  hooks, bounded control tools, versioned prompt packs and portable
  session/ACP import.

### Fixed
- Postgres memory provider: `TEXT[]` columns (`participants`, `tags`) are parsed from the driver's `{a,b}` literal via `parsePGArray` — `Recall` no longer crashes on scan
- Integration tests: `StartPostgres` two-value signature, `scheduled_for` column in the outbox test schema
- Outbox backoff shift clamped (G115) and retry-jitter randomness annotated (G404) — gosec HIGH findings cleared

### Changed
- CI: golangci-lint v2.14 config schema migrated (`local-prefixes` array, `linters.exclusions.rules`), incremental lint via `--new-from-rev` with full history checkout, gosec gate at `-severity=high`, git identity configured for snapshot tests
- Runtime plan and backend contracts document the new runtime seams.

## [1.1.0] - 2026-06-27

### Changed

- **Architecture refactor** — Moved all shared types to `domain/` (zero project imports)
- **Decomposed god packages** — Split `engine/core/agent/`, `engine/core/gateway/`, `engine/core/prompt/` into focused sub-packages
- **Unified type system** — `domain.*`, `llmiface.*`, `memory.*` consolidated into single canonical types
- **Unified SDK/agentd wiring** — Agentd now uses SDK as base wiring path
- **Removed siren/arandu-domain dependency** — Arandu is now independent of its consumers
- **Removed backward-compatibility shims** — Deleted `engine/core/classification/`, `engine/core/persona/` alias packages
- **Added internal packages** — `engine/providers/internal/shared/`, `engine/memory/internal/recall/`

### Fixed

- TOCTOU race condition in `wire()` using `CompareAndSwap`
- `handleGetSession` masking DB errors as 404
- `GaterResult` renamed to `GateResult` (with backward-compat alias)
- `ApprovalGate` typed (was `interface{}`)
- `snapshot.Service.Track` takes `context.Context` (was `interface{}`)
- Session ID collision risk (now uses UUID)
- `trimMessages` respects tool call boundaries
- Request ID collision (now uses UUID)
- Discarded errors in session persistence now logged
- Error string matching in health check now uses `errors.Is`

### Added

- OpenRouter retry with exponential backoff
- SDK options: `WithMCPRegistry`, `WithPromptEngine`, `WithPersonaResolver`
- `Server` accessor methods: `SessionStore()`, `MemoryProvider()`, `DB()`, `ToolRegistry()`
- Go best practices documentation in AGENTS.md
- `doc.go` files for all new sub-packages

### Removed

- `apps/arandu-api/` — Moved to siren repository (boundary violation)
- `siren/arandu-domain` dependency
- `arandu/infra/errors` dependency from engine core (local replacement)
- `arandu/infra/cost` dependency from gateway (local interface)
- Front-end config files (package.json, biome.json, tsconfig.base.json)
- `.skills/` folder
- Stale spec/plan files

## [1.0.0] - 2026-06-25

### Added

- **7-Stage Agent Pipeline** — Ingest → Classify → Retrieve → Persona → Gate → Generate → Validate
- **Context Engineering Engine** — Budgeted assembly with deduplication, compliance gates, and Blueprint DSL
- **Memory System** — Episodic and semantic memory with consolidation, decay, and vector recall
- **LLM Provider Registry** — OpenRouter, Gemini, and extensible provider interface
- **MCP Support** — stdio, HTTP, and SSE transports for external tool integration
- **Learning Pipeline** — Background learning with stance events and persona adaptation
- **Domain Packs** — YAML-based agent configuration for verticals
- **Multi-Agent Orchestration** — Swarm-based orchestration with voting merge strategies
- **Compliance System** — PII anonymization and grounding validation
- **Content Classification** — 27-category classifier with tone analysis
- **Session Management** — In-memory and PostgreSQL session stores
- **Identity System** — Event-sourced participant identity
- **Persona System** — Style overlays and adaptive persona memory
- **HTTP Server** — REST API with JWT auth, RBAC, and SSE streaming
- **Go Library** — Direct `Chat()` and `Stream()` methods for in-process use
- **CLI Tools** — Main CLI and Pack CLI for agent management
- **Examples** — Simple agent, streaming agent, and MCP server examples
- **OpenAPI Specification** — Complete API documentation

### Changed

- Renamed `engine/classify` to `engine/intelligence` for package name consistency
- Renamed `engine/core/context` to `engine/core/prompt` for package name consistency
- Renamed `behavior/persona` to `behavior/persona` for package name consistency
- Extracted compliance interface to `engine/core/compliance/` to resolve core→extension dependency
- Extracted persona interface to `engine/core/persona/` to resolve core→behavior dependency
- Moved `util/vcr` to `engine/providers/internal/shared/vcr` for logical grouping
- Standardized API routes with `/v1/agents/{agent_id}/` prefix
- Unified version to Arandu v1.0.0 (removed per-module versions)

### Removed

- Empty `util/middleware/` directory (all code in minos)
- Duplicate pack CLI code (consolidated to `extensions/packs/cli/`)
- Dead `api.ChatResponse` and `api.ToolCallResult` types
- Decorative `validate:"required"` tags without backing validation library
- Stale `util/errors` reference in AGENTS.md
- Stale `go.work` reference in AGENTS.md
- TypeScript anti-pattern in AGENTS.md (no TypeScript code)

### Fixed

- Documentation drift between README, architecture.md, and actual codebase
- Package name mismatches (directory name ≠ package name)
- Architectural boundary violations (core depending on extensions/behavior)
- Missing OpenAPI specification
- Inconsistent error responses across API endpoints

## [0.1.0] - 2026-05-30

### Added

- Initial release with core packages
- Agent pipeline with stage composition
- LLM providers (OpenRouter, Gemini)
- MCP adapter (stdio, HTTP, SSE)
- Memory system (episodic, semantic)
- Learning pipeline
- Compliance system
- Domain Pack loader
- Session management
- Identity system
- Persona system
