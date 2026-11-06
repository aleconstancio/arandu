> Frozen 2026-11-05 — superseded by git history + PROJECT.md

# Ledger — urupedev/arandu

## Current State

- **Version:** v2.0.0
- **Status:** Core engine & infrastructure 100% remediated and production-ready. All planned waves and backlog tech debt items resolved.
- **Active Register:** `docs/internal/audits/2026-09-23-arandu-delta.md`
- **Baseline Audit:** `docs/internal/audits/2026-09-14-baseline.md`
- **Verification Command:** `CGO_ENABLED=0 go test ./...` and `CGO_ENABLED=0 go build ./...` (100% PASS)

## Audit Findings Summary (2026-09-23)

| ID | Dimension | Sev | Status | Summary |
|----|-----------|:---:|:------:|---------|
| AUD-2026-09-23-001 | Concurrency | High | resolved | `LearningDispatcher` deadlock / goroutine leak fixed ([`domain/learning.go`](file:///home/ale/Projects/urupe/arandu/domain/learning.go)) |
| AUD-2026-09-23-002 | Security / Concurrency | High | resolved | Supabase validator data race & JWKS cache bypass fixed ([`infra/auth/supabase.go`](file:///home/ale/Projects/urupe/arandu/infra/auth/supabase.go)) |
| AUD-2026-09-23-003 | Security | High | resolved | Path traversal jail added to domain pack loader ([`extensions/packs/pack.go`](file:///home/ale/Projects/urupe/arandu/extensions/packs/pack.go)) |
| AUD-2026-09-23-004 | Security / DB | Med | resolved | Migration advisory lock extended for `pgx` and `postgres` drivers ([`infra/db/migrate.go`](file:///home/ale/Projects/urupe/arandu/infra/db/migrate.go)) |
| AUD-2026-09-23-005 | Architecture | Med | resolved | Architectural boundaries & sub-package roadmap documented in [`engine/core/agent/doc.go`](file:///home/ale/Projects/urupe/arandu/engine/core/agent/doc.go) |
| AUD-2026-09-23-006 | Maturity | Med | resolved | Extracted `JEVClassifier` interface and functional options in [`engine/correspondence/`](file:///home/ale/Projects/urupe/arandu/engine/correspondence) |
| AUD-2026-09-23-007 | Architecture | Med | resolved | BPSTState model tested and wired into domain & persona modulator ([`domain/bpst.go`](file:///home/ale/Projects/urupe/arandu/domain/bpst.go)) |
| AUD-2026-09-23-008 | Multi-Tenancy | Med | resolved | OrganizationID support added to compact & share ([`behavior/compact`](file:///home/ale/Projects/urupe/arandu/behavior/compact), [`behavior/share`](file:///home/ale/Projects/urupe/arandu/behavior/share)) |
| AUD-2026-09-23-009 | Tests | Med | resolved | Unit tests added for `engine/correspondence`, `structural.go`, `modulator.go`, `bpst.go` |
| AUD-2026-09-23-010 | CI / CD | Med | resolved | Fixed CI integration test matrix to include `infra/db` and root package paths ([`.github/workflows/ci.yml`](file:///home/ale/Projects/urupe/arandu/.github/workflows/ci.yml)) |
| AUD-2026-09-23-011 | Tests | Med | resolved | Added unit test coverage for PostgreSQL session and billing stores ([`behavior/session/postgres_test.go`](file:///home/ale/Projects/urupe/arandu/behavior/session/postgres_test.go), [`engine/core/billing/postgres_test.go`](file:///home/ale/Projects/urupe/arandu/engine/core/billing/postgres_test.go)) |
| AUD-2026-09-23-012 | DX | Low | resolved | `Taskfile.yaml` updated: removed `go.work`, updated module paths, added `infra/` ([`Taskfile.yaml`](file:///home/ale/Projects/urupe/arandu/Taskfile.yaml)) |
| AUD-2026-09-23-013 | Docs / Drift | Low | resolved | Purged legacy TALOS strings from persona prompts, context, and docs ([`behavior/persona/prompts.go`](file:///home/ale/Projects/urupe/arandu/behavior/persona/prompts.go), [`infra/context`](file:///home/ale/Projects/urupe/arandu/infra/context)) |
| AUD-2026-09-23-014 | Docs / Drift | Low | resolved | Updated `docs/architecture.md` and `docs/backend.md` for `extensions/legal`, `infra/`, and `engine/correspondence/` |
| AUD-2026-09-23-015 | Configuration | Low | resolved | Unified `ARANDU_MODEL` / `ARANDU_DEFAULT_MODEL` across `.env.example`, `docker-compose.yml`, and `agentd/config` |
| AUD-2026-09-23-016 | Security | Low | resolved | Added trusted proxy configuration (`WithTrustedProxies`) to `RateLimiter` ([`infra/middleware/ratelimit/ratelimit.go`](file:///home/ale/Projects/urupe/arandu/infra/middleware/ratelimit/ratelimit.go)) |
| AUD-2026-09-23-017 | DX / Portability | Low | resolved | Enforced `CGO_ENABLED=0` in task recipes and verification |

## Execution Progress

- **Wave 1 (Critical Concurrency & Security Fixes):** COMPLETED
- **Wave 2 (DX, CI & Multi-Tenancy Polish):** COMPLETED
- **Wave 3 (Test Coverage for New Superpowers):** COMPLETED
- **Wave 4 (Architecture & Superpower Integration):** COMPLETED
- **Backlog & Tech Debt Resolution:** COMPLETED


- **Grants (seeded 2026-09-30):** push: yes (standing user authorization for urupedev repos, Sep 27) | deploy: ask | rm: deny | secrets: never

## Session Log

- 2026-09-30 — Arandu × Mycelium streaming contract (wave 1) — COMPLETED — typed `StreamEvent` payloads + `As*` helpers + unit tests in `arandu/arandu/types.go`/`types_test.go`; contract doc `contracts/mycelium.md`; mycelium role/status reconciliation. Verify: `CGO_ENABLED=0 go test ./...` PASS · `just test-all` PASS (mycelium).
- 2026-09-30 — Decision — streaming payload shapes follow **runtime truth**, not the handoff brief's assumed shapes (see `contracts/mycelium.md` §7). Brief asked for `ToolCallEndPayload{ID,Name,Result,Error}` etc.; implemented `{ID,Name,Arguments}` to match what arandu emits.
- 2026-09-30 — Fix — `.gitignore` `/arandu` rule silently ignored the SDK source directory for new files; re-included the directory (`!/arandu/`) while the built root binary stays ignored.
