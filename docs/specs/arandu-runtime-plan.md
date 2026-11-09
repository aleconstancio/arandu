---
class: spec
status: living
updated: 2026-11-09
source_code: engine/, behavior/, apps/agentd/, docs/specs/
---

# Arandu — Runtime Evolution Plan

> Role: agent engine and harness runtime. Arandu owns execution semantics; it
> does not own tenancy, billing, product workflow or UI.

## 1. Current state (verified 2026-11-08)

- Go module `github.com/urupedev/arandu/v2`, 7-stage pipeline, providers,
  memory, tools, MCP, ACP, sessions, orchestration, checkpoints, skills, debate,
  human gates, policy, routing and evals.
- `apps/agentd` is the reference HTTP daemon with sessions, SSE streaming, rate
  limiting and Postgres session store.
- `behavior/session` persists turns; `engine/core/agent/checkpoint.go` has a
  pipeline-level checkpointer with a no-op default.
- `agent/orchestrate` has chain, fanout, swarm, supervisor and mailbox.
- `behavior/run` has the durable run contract, in-memory and Postgres stores,
  idempotent create/cancel, event sequencing, checkpoints, leases and resume.
- `behavior/goal` has the bounded goal loop: one goal per run, quiet-window
  auditor, deterministic gates, budget/continuation/blocked stop rules,
  pause/resume and user stop.
- `behavior/variants` has tenant/workspace-scoped fanout groups, structured
  variant comparison and multi-parent fusion provenance in memory.
- `behavior/walkthrough` builds anchored, ordered revision walkthroughs with
  descriptive observations, deterministic cache keys and outdated/not-covered
  staleness checks.
- `behavior/usage` aggregates per-run, per-tenant, per-model and per-period token
  and cost telemetry in integer micro-cents, with idempotent records and a quota
  hook.
- `apps/agentd/runs` exposes the Runtime API over HTTP/SSE with tenant scoping,
  idempotency keys, stable error envelopes and replay from `after_sequence`.
- `engine/core/agent/context` accounts token/cost usage, context breakdown and
  snapshot hashes, budget thresholds and declarative compaction policy.
- `engine/core/agent/control` exposes bounded self-management tools with policy,
  audit and tenant enforcement.
- `apps/agentd/runs` also exposes goal read/pause/resume, tenant usage
  aggregation and the provider inventory/auth lifecycle.
- Missing: provider adapters registered in `agentd` at startup, usage recording
  from live runner calls, and goal creation by the host runner.
- Tests are deterministic; VCR only, no real LLM calls.

## 2. Target state

Arandu exposes a **standard Runtime API** and remains embeddable as a Go library.

```
behavior/run         durable run, events, checkpoints, lease, resume, cancel
behavior/goal        objective, auditor, budget, continuations, stop rules
behavior/variants    fanout, comparison, fusion
behavior/usage       token/cost aggregation, budget hooks
behavior/walkthrough anchored explanation of revision diffs
behavior/packs       versioned prompt packs, overrides, evals
engine/core/agent/provider  lifecycle, capabilities, auth, usage
engine/core/agent/router    task category → model/thinking/agent
engine/core/agent/context   token accounting, compaction, budgets
engine/core/agent/policy    permission hooks and gates
engine/core/agent/control   self-management tools with limits
apps/agentd          reference Runtime API service
```

Modes:

- **Embedded**: vertical imports Arandu and injects stores/tools.
- **Daemon**: vertical calls the Runtime API over HTTP/SSE/WS.
- **Remote**: a client controls an Arandu environment; the server owns files,
  credentials and state.

## 3. Runtime API

```
POST   /v1/runs
GET    /v1/runs/{id}
GET    /v1/runs/{id}/events       (SSE or cursor)
POST   /v1/runs/{id}/cancel
POST   /v1/runs/{id}/resume
POST   /v1/runs/{id}/steer
GET    /v1/runs/{id}/checkpoints
POST   /v1/runs/{id}/fork
GET    /v1/goals/{run_id}
POST   /v1/goals/{run_id}/pause
POST   /v1/goals/{run_id}/resume
GET    /v1/providers
POST   /v1/providers/{id}/auth/start
POST   /v1/providers/{id}/auth/complete
GET    /v1/usage
```

Contracts:

```go
type Run struct {
    ID, TenantID, WorkID, Kind string
    Status                     RunStatus
    Input, State               json.RawMessage
    CheckpointID               string
    Attempts, MaxAttempts      int
    LeaseOwner                 string
    LeaseUntil                 time.Time
    CostCents                  int64
    CreatedAt, UpdatedAt       time.Time
}

type RunEvent struct {
    ID, RunID    string
    Sequence     int64
    Type         string
    Payload      json.RawMessage
    CreatedAt    time.Time
}

type Checkpoint struct {
    ID, RunID, SnapshotID string
    Sequence              int64
    State                 json.RawMessage
    ArtifactRevisions     map[string]string
    CreatedAt             time.Time
}
```

Run status: `queued`, `running`, `waiting`, `blocked`, `done`, `failed`,
`canceled`, `expired`.

Invariants:

1. Intent commits before side effects.
2. Every side effect is idempotent.
3. A run survives process restart.
4. Resume refuses if the work snapshot changed, unless explicit rebase.
5. Cancel is idempotent and stops subagents.
6. A run never approves, signs or files; it emits proposals and checkpoints.
7. Provider capabilities are declared, not assumed.

## 4. Goal engine

- Objective + acceptance criteria.
- Auditor after a quiet window; verdict `continue | done | blocked`.
- Three consecutive `blocked` verdicts stop the goal.
- Token budget, max continuations, stop on error.
- Pause/resume; user stop always wins.
- Server-side; survives client disconnect.
- Deterministic gates outrank the auditor.
- One goal per run; a goal may not cross a human approval gate.

Prompts and thresholds are versioned packs and covered by evals.

`behavior/goal` implements this contract. A host calls `Step` after each
attempt; the engine answers `wait`, `continue`, `done`, `blocked`, `ask`,
`paused`, `stopped`, `exhausted` or `failed`. Auditor and gates are injected,
so tests use fakes and no provider is called. Engine state is in-process and
keyed by run; the Runtime API exposes read, pause and resume through
`runs.GoalStore`.

## 5. Variants and fusion

- Fan out N variants with model/prompt/tool differences.
- Each variant is its own run and its own artifact branch.
- Partial failure does not cancel successful variants.
- Comparison is structured; fusion creates a multi-parent revision with
  provenance.
- Human selects/fuses; no automatic merge.
- Budget per variant and per group.

## 6. Walkthrough

- Input: `from_revision`, `to_revision`, content and metadata.
- Output: ordered stops with anchors, type (`key`, `context`), observations
  (`decision`, `cost`, `limitation`, `difference`, `untested`).
- Stale detection: anchor changed or missing → `outdated`; uncovered changes →
  `not_covered`.
- Cache key: revision hashes + prompt pack + model + language.
- No verdicts; review is a separate deterministic/human action.

`behavior/walkthrough` implements this contract. Build validates and orders
stops by anchor, computes anchor digests from target content and caches by
revision hashes + prompt pack + model + language. Check reports outdated anchors
and uncovered changes. Generator is injected, so tests use deterministic fakes
and no provider is called.

## 7. Providers

Provider adapter protocol:

- Driver kind vs instance ID.
- Capabilities: streaming, tools, images, files, goals, rewind, checkpoints,
  compaction, usage limits, auth modes.
- Lifecycle: install, auth start/complete/cancel, logout, refresh, status.
- Setup must not run as a health-check side effect.
- Per-instance credentials and isolation.
- Usage/quota reporting where available.
- ACP as one provider protocol; native providers as adapters.

## 8. Model router

- Categories: trivial, research, implement, hard (default), product-defined.
- Per-category model, thinking level, agent.
- Classifier confidence threshold and timeout; fallback model.
- Budget/cost constraints from the product.
- Router never bypasses permissions or gates.

## 9. Context accounting

- Per-run token usage and cost.
- Breakdown by messages, tool output, schemas, skills, retrieved context.
- Compaction policy and thresholds.
- Budget warnings and hard stops.
- Context snapshot hash recorded in revisions/checkpoints.

## 10. Permission hooks

- Arandu exposes policy hooks; products supply allow/ask/deny rules.
- Classifier may route routine vs risky, but never overrides deny.
- Timeout/error falls back to ask.
- Permissions persist server-side per run/session.
- Audit every decision.

## 11. Control tools

Agent-callable tools for self-management:

- list/start/follow-up runs
- schedule/cancel routines
- inspect usage/limits
- read project knowledge
- cannot delete runs, approve/sign/file, run arbitrary URLs or shell.

## 12. Prompt packs and evals

- Packs are versioned; each run records pack version and prompt IDs.
- Tenant/workspace overrides with reset.
- Placeholders and structured output schemas.
- Evals cover routing, goals, walkthrough, provider text and legal packs.
- A prompt change requires an eval result.

## 13. Tickets

| ID | Ticket | Depends on | Acceptance |
|---|---|---|---|
| AR-01 | Run contract + in-memory store | — | Create/get/cancel/idempotent tests |
| AR-02 | Postgres run/event/checkpoint store | AR-01 | Restart/resume; no duplicate effects |
| AR-03 | Runtime API over HTTP/SSE | AR-02 | API contract + client |
| AR-04 | Goal engine + auditor | AR-03 | Continue/done/blocked; budget; pause |
| AR-05 | Variants/fanout/fusion | AR-03 | Partial failure; multi-parent revision |
| AR-06 | Walkthrough + staleness | AR-05 | Anchors; cache; outdated/not covered |
| AR-07 | Provider adapter protocol | — | Capability matrix; auth lifecycle |
| AR-08 | Model router | AR-07 | Categories; fallback; timeout |
| AR-09 | Context accounting | AR-03 | Usage/cost; compaction |
| AR-10 | Permission hooks | AR-03 | deny > ask > allow; audit |
| AR-11 | Control tools | AR-03 | Start/schedule/status only |
| AR-12 | Pack registry + evals | — | Versioning/overrides/evals |
| AR-13 | Usage/cost telemetry | AR-09 | Per-run/tenant aggregation |
| AR-14 | ACP/session import | AR-07 | Import/scan without provider coupling |

## 14. Verification

- `task verify` after every ticket.
- Deterministic tests; VCR only for providers.
- Event-driven tests: drain worker/deferred, no sleeps or polling.
- Restart simulation for resume.
- Fault injection for duplicate side effects.
- Cold review for runtime changes.

## 15. Non-goals

- No tenancy, billing, entitlements or product workflow.
- No UI or Svelte components.
- No legal/commercial/civic rules.
- No mandatory central daemon.
- No real LLM calls in tests/CI.

## 16. Risks

| Risk | Mitigation |
|---|---|
| Runtime becomes a second product backend | Keep tenancy/product data behind injected interfaces |
| Event log grows unbounded | Retention/pruning after projections; snapshots |
| Provider behavior leaks into orchestration | Adapter boundary + capability matrix |
| Goal loop oversteps legal authority | Product gates; no approve/sign/file |
| Run store duplicates product ledgers | Product adapter maps to HIVE Work Graph; Arandu owns execution only |
