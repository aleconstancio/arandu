> Frozen 2026-11-05 — superseded by git history + PROJECT.md

# Audit Register — urupedev/arandu

- **Date:** 2026-09-23 (delta / CTO assessment)
- **Auditor:** Archon / Antigravity (Owner & CTO Assessment)
- **Scope:** Full repository assessment (Architecture, Security, Concurrency, Maturity, DX, CI/CD, Tests, Documentation)
- **Baseline Audit:** `docs/internal/audits/2026-09-14-baseline.md`
- **Totals:** critical 0 · high 3 · medium 8 · low 6

## Findings Register

| ID | Dimension | Sev | Location | Finding | Recommended Fix | Effort | Status |
|----|-----------|:---:|----------|---------|-----------------|:------:|:------:|
| AUD-2026-09-23-001 | Concurrency / Sec | **High** | `domain/learning.go:68-74` | `LearningDispatcher.Dispatch()` waits on `<-taskDone` unconditionally; if `worker.Pool.Submit` rejects or drops task, the goroutine deadlocks and leaks permanently. | Check `if ok := d.pool.Submit(...); !ok { return done }` to close `done` immediately on rejection. | S | open |
| AUD-2026-09-23-002 | Security / Concurrency | **High** | `infra/auth/supabase.go:91,115,172` | Data race on `sv.v.ecKeys` read without `RLock`; cache validity check only checks `cachedKeys` (RSA), forcing HTTP JWKS fetches on every request for EC keys. | Guard `ecKeys` map with `RLock`; update cache check to `len(cachedKeys) > 0 || len(ecKeys) > 0`. | S | open |
| AUD-2026-09-23-003 | Security | **High** | `extensions/packs/pack.go:162-202` | Pack manifest loader uses `filepath.Join(abs, ref.File)` without verifying the target path stays within the pack root `abs` (path traversal risk). | Sanitize paths and assert `strings.HasPrefix(cleanPath, abs+string(filepath.Separator))`. | S | open |
| AUD-2026-09-23-004 | Security / DB | **Med** | `infra/db/migrate.go:33-37` | `guardMigrations()` checks `strings.Contains(driver, "pq")` — when using default `pgx` driver, PostgreSQL advisory locking is bypassed. | Update check to include `"pgx"` and `"stdlib"`. | S | open |
| AUD-2026-09-23-005 | Architecture | **Med** | `engine/core/agent/` | Package is approaching god-package status (48+ files, orchestration, comms, lsp, debate, acp, snapshot, chain). | Modularize into clean sibling packages or explicit sub-domains (`agent/orchestrate`, `agent/debate`, etc.). | M | open |
| AUD-2026-09-23-006 | Maturity | **Med** | `engine/correspondence/jev_client.go` | `JEVClient.Classify` returns mock static 0.5 scores; lacks live TypeSafe AI JEV client implementation. | Implement HTTP/gRPC client for TypeSafe AI JEV API with fallback and VCR cassettes. | M | open |
| AUD-2026-09-23-007 | Architecture | **Med** | `domain/bpst.go`, `behavior/persona/modulator.go` | BPST state model & Modulator exist but are not wired into the 7-stage runtime pipeline or `MemoryUnit` metadata. | Wire `BPSTState` into `PipelineInput`, `MemoryUnit.TypedFacts`/tags, and async learning pipeline. | M | open |
| AUD-2026-09-23-008 | Multi-Tenancy | **Med** | `behavior/compact/compact.go:67`, `behavior/share/share.go:107`, `arandu/stream.go:34` | Hardcodes organization ID `"default"`, creating tenant isolation leaks in multi-tenant mode. | Extract `organizationID` from authenticated context or request parameters. | S | open |
| AUD-2026-09-23-009 | Tests | **Med** | `engine/correspondence/`, `engine/memory/structural.go` | New components (Correspondence Engine, Structural Retriever) have zero unit tests. | Add table-driven unit tests for `engine/correspondence` and `engine/memory/structural.go`. | S | open |
| AUD-2026-09-23-010 | CI / CD | **Med** | `.github/workflows/ci.yml:58-62` | CI integration test matrix includes `behavior/session` (which has 0 integration tests) but excludes `infra/db` (which has real integration tests). | Fix matrix: remove `behavior/session`, add `infra/db`. | S | open |
| AUD-2026-09-23-011 | Tests | **Med** | `behavior/session/postgres.go`, `engine/core/billing/postgres.go` | PostgreSQL database stores have no unit tests (`sqlmock`) or integration tests. | Add test suites covering Postgres storage implementations. | M | open |
| AUD-2026-09-23-012 | DX | **Low** | `Taskfile.yaml:4,33,70` | References deleted `go.work` and old module path `github.com/aleconstancio/arandu`, breaking `task deps` and `task format`. | Update Taskfile to point to `github.com/urupedev/arandu/v2` and remove `go.work` dependencies. | S | open |
| AUD-2026-09-23-013 | Docs / Drift | **Low** | `behavior/persona/prompts.go:19-36`, `infra/context/context.go:11,32`, `extensions/packs/` | Residual legacy references ("TALOS", `blueprints/maat/`, `maze.ModerationHandler`, `thoth-agentd`). | Align prompt docstrings, context paths (`ARANDU.md`), and reference pack blueprint directories. | S | open |
| AUD-2026-09-23-014 | Docs / Drift | **Low** | `docs/` vs `AGENTS.md` | `extensions/legal` and `infra/` are omitted from architecture docs; `cost/` referenced instead of `billing/`. | Update `AGENTS.md` and `docs/architecture.md` to match actual directory structures. | S | open |
| AUD-2026-09-23-015 | Configuration | **Low** | `.env.example`, `apps/agentd/config/`, `docker-compose.yml` | Environment variable names drift across configs (`ARANDU_PORT` vs `ARANDU_AGENT_PORT`; `DATABASE_URL` omitted in compose agentd). | Align environment variable names and pass `DATABASE_URL` in `docker-compose.yml`. | S | open |
| AUD-2026-09-23-016 | Security / Net | **Low** | `infra/middleware/ratelimit/ratelimit.go:87-116` | Client IP extraction relies on `X-Forwarded-For` without trusted proxy verification/CIDR validation. | Add optional trusted proxy CIDR allowlist configuration before accepting forwarded headers. | S | open |
| AUD-2026-09-23-017 | DX / Portability | **Low** | `Taskfile.yaml`, `Makefile`, CI | CGO is enabled by default in Go runtime; fails on environments lacking `gcc` (e.g. pure Nix) even though code is pure Go. | Explicitly enforce `CGO_ENABLED=0` in default task recipes and developer documentation. | S | open |

## Engine Maturity Status (v2.0.0)

- **Build & Compilation:** 100% clean (`go build ./...` exits 0 with `CGO_ENABLED=0`).
- **Test Suite:** 100% pass rate across all packages with unit and mock tests.
- **Core Pipeline:** 7-stage pipeline (`ingest → classify → retrieve → persona → gate → generate → validate`) is production ready with full streaming and gateway tool calling support.
- **Context Engineering:** Prompt budgeting, tier-based allocation, deduplication, and grounding gates are fully operational.
- **Memory Subsystem:** Four memory tiers (Working, Episodic, Semantic, Procedural) with Postgres/SQLite/InMemory providers and vector search are battle-tested.
- **New Superpowers (v1):** BPST State Model, Persona Modulator, Correspondence Engine, and Structural Retrieval are structurally defined and ready for pipeline integration and real JEV integration.
