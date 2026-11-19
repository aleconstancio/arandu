# Project Topology: Arandu

## 1. System Metadata & Stack
- **Domain:** Go framework for building production-ready AI agents — 7-stage pipeline (`ingest → classify → retrieve → persona → gate → generate → validate`) with context engineering, memory, tool execution, MCP, and social/LLM providers.
- **Core Languages & Runtimes:** Go 1.26.2 (single module `github.com/urupedev/arandu/v2`, `CGO_ENABLED=0`); YAML (Taskfile, Domain Packs).
- **Primary Dependencies/Frameworks:** chi, cobra, pgx/v5, telegram-bot-api, tiktoken-go, otel (OTLP/gRPC), sentry, testify + go-sqlmock + dockertest (dev), VCR cassettes for LLM tests.
- **Runtime Topology:** library (SDK HTTP server `arandu/`), CLIs (`cmd/arandu`, `cmd/arandu-pack`), daemon (`apps/agentd`); Postgres-backed session/billing/infra stores; Docker Compose for integration services.

## 2. Deterministic Verification Gateways
- **Test Runner:** `task test` (`CGO_ENABLED=0 go test ./...`); VCR replay: `task test:vcr`
- **Lint/Static Analysis:** `task lint` (golangci-lint ratchet on `origin/main`; full debt with `task lint:debt`) + `task check` (`go vet ./...`) + `task format:check` (gofmt)
- **Build:** `task build` (agentd, arandu, arandu-pack binaries)
- **Definition of Done:** `just verify` (MAGI range check → `task verify`: format:check → lint → vet → test → build)

## 3. Structural Map (Entry Points & Boundaries)
- `go.mod`, `Taskfile.yaml`: single module root; all verification recipes
- `cmd/arandu/`, `cmd/arandu-pack/`: CLI entry points (main binary, pack management)
- `apps/agentd/`: agent daemon — API, config, handlers, server
- `arandu/`: embeddable SDK — HTTP server, handlers, middleware, streaming, `StreamEvent` types
- `domain/`: pure domain types (classification, persona, tool, memory, learning); zero project imports
- `engine/core/`: `agent/` (pipeline orchestrator), `gateway/` (LLM + tools + MCP), `prompt/` (context engineering), `errors/`, `cost/`, `billing/`, `compliance/`
- `engine/intelligence/`, `engine/memory/`, `engine/correspondence/`: classification, multi-tier memory + structural retrieval, cross-domain isomorphism (JEV)
- `engine/providers/`: llmiface registry + gemini, openrouter, telegram, bluesky, twitter; VCR fixtures
- `behavior/`: learning dispatch, identity, session, persona, compact, share, run, goal, variants, walkthrough
- `extensions/`: compliance (PII/grounding), packs (YAML domain packs + eval harness), video
- `infra/`: db (pgx migrations), auth (Supabase), middleware (ratelimit), context
- `docs/specs/`: living technical contracts (architecture, backend, memory, mcp, packs, testing, deployment, learning, openapi/api yaml)
- `docs/adr/`: architecture decisions; `docs/agents/`: tracker and domain configuration; `docs/specs/agent-guide.md`: module map, anti-patterns and Go conventions
- `contracts/mycelium.md`: streaming contract with the Mycelium front-end

## 4. Non-Negotiable Invariants & Negative Space
1. 7-stage deterministic pipeline; explicit `context.Context` cancellation/timeout in every execution stage; zero reflection in hot loops.
2. Types flow as concrete structs from `domain/` — never `any`; `engine/core/` never imports `engine/providers/`.
3. VCR testing only — no real LLM API calls in tests or CI; never bypass the provider registry.
4. JEV access only through the `JEVClient` interface; no hardcoded endpoints.
5. Single `go.mod` at root; `CGO_ENABLED=0` for all test/build recipes; interface-driven design (consumer-defined, 1–3 methods).
6. Secrets never committed: only `.env.example` templates; no `.env`, keys, or `secrets/` in git.

## 5. Agent Configuration
- **Issue tracker:** GitHub (`urupedev/arandu`); conventions in `docs/agents/issue-tracker.md`.
- **Triage:** `needs-triage`, `needs-info`, `ready-for-agent`, `ready-for-human`, `wontfix`; see `docs/agents/triage-labels.md`.
- **Domain docs:** single-context; `GLOSSARY.md` + `docs/adr/`; see `docs/agents/domain.md`.

## Harness Profile

The harness block describes **consumption**; a producer declares `none` for the
layer it publishes. The repo gate is `just verify`.

```harness
shape: library
ai: none
kernel: none
ui: none
identity: none
```

`ai: none` means the engine does not consume itself. The façade is `arandu/`;
the deep tree is not part of the declared contract (REP-03).

Target: unchanged. Arandu consumes nothing; it is consumed.
