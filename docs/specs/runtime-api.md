---
class: spec
status: living
updated: 2026-11-09
source_code: behavior/run/, behavior/goal/, behavior/usage/, engine/core/agent/provider/, engine/core/agent/control/, apps/agentd/runs/, apps/agentd/server/
---

# Arandu Runtime API — HTTP/SSE contract

Reference daemon surface for durable runs, bounded goals, usage telemetry and
provider setup. Arandu owns execution semantics; the tenant comes from the
caller's JWT and the store enforces lifecycle rules.

## 1. Authentication and tenancy

Every `/v1` route below uses the existing `agentd` auth middleware:

- `Authorization: Bearer <jwt>` (or the `token` query parameter for EventSource).
- The `organization_id` claim is the tenant. `POST /v1/runs` rejects a body
  `tenant_id` that differs from the claim with `403 TENANT_MISMATCH`.
- Run reads and mutations for a run owned by another tenant return
  `404 RUN_NOT_FOUND`, never a cross-tenant object.
- Goal reads and mutations for another tenant's run return `404 GOAL_NOT_FOUND`.
- Usage is always scoped to the claim; there is no tenant query parameter.
- Provider instances are process-wide configuration, not tenant records, but
  every provider endpoint still requires a valid token. Credentials and auth
  state are owned per instance.

## 2. Endpoints

| Method | Path | Success |
|---|---|---|
| POST | `/v1/runs` | `201` new run, `200` idempotent replay |
| GET | `/v1/runs/{id}` | `200` run |
| GET | `/v1/runs/{id}/events` | `200` SSE stream or cursor page |
| POST | `/v1/runs/{id}/cancel` | `200` canceled run (idempotent) |
| POST | `/v1/runs/{id}/resume` | `200` queued run |
| POST | `/v1/runs/{id}/steer` | `501 NOT_IMPLEMENTED` (contract below) |
| GET | `/v1/runs/{id}/checkpoints` | `200` array in save order |
| GET | `/v1/goals/{run_id}` | `200` goal |
| POST | `/v1/goals/{run_id}/pause` | `200` paused goal (idempotent) |
| POST | `/v1/goals/{run_id}/resume` | `200` active goal (idempotent) |
| GET | `/v1/usage` | `200` grouped usage report |
| GET | `/v1/providers` | `200` provider inventory |
| POST | `/v1/providers/{instance}/auth/start` | `200` auth challenge |
| POST | `/v1/providers/{instance}/auth/complete` | `200` auth status |
| POST | `/v1/providers/{instance}/auth/cancel` | `200` auth status |
| POST | `/v1/providers/{instance}/logout` | `200` auth status |

Run objects and statuses match `behavior/run`: `queued`, `running`, `waiting`,
`blocked`, `done`, `failed`, `canceled`, `expired`.

## 3. Create and idempotency

```json
{
  "work_id": "optional",
  "kind": "goal",
  "input": {"prompt": "..."},
  "state": {"optional": true},
  "max_attempts": 3,
  "idempotency_key": "optional, or use the Idempotency-Key header"
}
```

- The body must be a JSON object of at most 1 MiB.
- `max_attempts` below zero is rejected.
- The header and body key must agree when both are present.
- Keys are scoped per tenant. The same key with the same request returns the
  original run with `200` and `Idempotency-Replayed: true`; different work under
  the same key returns `409 IDEMPOTENCY_CONFLICT`.
- A run with no runner configured stays `queued`; `agentd` does not call an LLM
  from the API layer.

## 4. Events and SSE

`GET /v1/runs/{id}/events` is SSE by default. Send `Accept: application/json` or
`format=json` for a cursor page.

SSE parameters:

- `after_sequence=<n>` or `Last-Event-ID: <n>` — replay strictly after `n`
  (the larger value wins when both are present).
- `follow=false` — replay and close; default `true`.
- Heartbeat comments (`: heartbeat`) are emitted at the configured interval.
- Each event is written as `id: <sequence>`, `event: <type>`, `data: <RunEvent
  JSON>`. Sequence numbers are assigned by the store and never repeated.
- A client disconnect stops the stream; it does not cancel the durable run.
- The stream closes when the run reaches a terminal status.

Cursor response:

```json
{
  "run_id": "run_...",
  "events": [],
  "next_sequence": 3,
  "has_more": false
}
```

`limit` is 1–1000 (default 100) and applies only to the cursor representation.

## 5. Resume and cancel

- Cancel is idempotent. Canceling an already canceled run succeeds; any other
  terminal run returns `409 RUN_TERMINAL`.
- Resume accepts `checkpoint_id`, `artifact_revisions` and `rebase`. A missing or
  changed checkpoint returns `409 SNAPSHOT_CHANGED`; a live lease returns
  `409 LEASE_HELD`; an exhausted attempt budget returns `409 ATTEMPTS_EXHAUSTED`.
- Steering is declared, not implemented:

```json
{"instruction": "focus on the failing test", "payload": {}}
```

  The endpoint validates JSON and the run, then returns `501 NOT_IMPLEMENTED`.

## 6. Goals

Goals are the `behavior/goal` bounded objective attached to one run. The host
starts a goal when it dispatches a goal run; the Runtime API does not create a
goal. One run has at most one goal.

`GET /v1/goals/{run_id}` returns the goal:

```json
{
  "id": "goal_...",
  "tenant_id": "tenant-a",
  "run_id": "run_...",
  "objective": {"statement": "ship the runtime", "acceptance": ["tests pass"]},
  "status": "active",
  "budget": {"max_tokens": 100000, "max_cost_cents": 500, "max_continuations": 3},
  "policy": {"quiet_window": 0, "max_blocked": 3, "stop_on_error": false},
  "continuations": 0,
  "consecutive_blocked": 0,
  "tokens_used": 0,
  "cost_cents": 0,
  "awaiting_approval": false,
  "created_at": "...",
  "updated_at": "...",
  "last_activity": "..."
}
```

Status values are `active`, `paused`, `blocked`, `done`, `stopped`, `failed`
and `exhausted`. `done`, `stopped`, `failed` and `exhausted` are terminal.

- `POST /v1/goals/{run_id}/pause` pauses an active or blocked goal. Pausing a
  paused goal is idempotent. A terminal goal returns `409 GOAL_TERMINAL`.
- `POST /v1/goals/{run_id}/resume` returns a paused or blocked goal to active,
  clears any pending gate approval and is idempotent for an active goal. A
  terminal goal returns `409 GOAL_TERMINAL`.
- An unknown run, a run without a goal, or another tenant's run returns
  `404 GOAL_NOT_FOUND`.
- With no goal engine injected the routes return `503 GOALS_DISABLED`.

Malformed JSON bodies on pause/resume return `400 INVALID_JSON`.

## 7. Usage

`GET /v1/usage` aggregates `behavior/usage` records for the authenticated tenant.

| Parameter | Meaning |
|---|---|
| `run_id` | optional run filter |
| `model` | optional model filter |
| `from` | optional inclusive lower bound, RFC 3339 or `YYYY-MM-DD` (UTC) |
| `to` | optional exclusive upper bound, RFC 3339 or `YYYY-MM-DD` (UTC) |
| `group_by` | comma-separated or repeated `run`, `model`, `period` |
| `period` | `hour`, `day`, `week` or `month`; implies period grouping |

Rules:

- `from` is inclusive and `to` is exclusive; both buckets are UTC.
- `period` adds `period` to `group_by` if it is not already present.
- `group_by=period` without `period` uses daily buckets.
- Unknown, duplicate or repeated-unsupported dimensions are `400
  VALIDATION_ERROR`.
- An ungrouped query returns exactly one tenant total, even with no records.
  A grouped query returns an empty `rows` array when nothing matches.
- Cost is always an integer number of micro-cents (`1,000,000` per cent). Token
  buckets are independent: input, output, reasoning, cache read and cache write.
- With no aggregator injected the route returns `503 USAGE_DISABLED`.

```json
{
  "tenant_id": "tenant-a",
  "period": {
    "bucket": "day",
    "from": "2026-11-09T00:00:00Z",
    "to": "2026-11-10T00:00:00Z"
  },
  "group_by": ["model", "period"],
  "rows": [
    {
      "tenant_id": "tenant-a",
      "model": "openai/gpt-4o",
      "period": {
        "start": "2026-11-09T00:00:00Z",
        "end": "2026-11-10T00:00:00Z"
      },
      "records": 2,
      "tokens": {
        "input_tokens": 100,
        "output_tokens": 50,
        "reasoning_tokens": 10,
        "cache_read_tokens": 5,
        "cache_write_tokens": 2
      },
      "cost_micro_cents": 1234
    }
  ]
}
```

The top-level `period` echoes the requested bucket and filter window; each row
carries its own concrete period when period grouping is requested.

## 8. Providers

Provider instances come from `engine/core/agent/provider`. `GET /v1/providers`
returns descriptors, declared capabilities and an auth snapshot:

```json
{
  "providers": [
    {
      "id": "openrouter-primary",
      "kind": "openrouter",
      "name": "Primary OpenRouter",
      "capabilities": {
        "streaming": "supported",
        "tools": "supported",
        "auth_modes": ["api_key"]
      },
      "auth": {"instance": "openrouter-primary", "kind": "openrouter", "state": "required", "mode": "", "updated_at": "..."}
    }
  ]
}
```

**Reading the inventory never starts authentication.** Descriptor,
capabilities and auth status are observation-only. Only
`POST /v1/providers/{instance}/auth/start` begins a setup flow.

- `auth/start` accepts `{"mode": "api_key", "params": {...}}` and returns an
  `AuthChallenge` with `state: "pending"`. The mode must be declared by the
  instance; an absent mode returns `400 INVALID_AUTH_MODE` and an undeclared
  mode returns `400 AUTH_MODE_UNSUPPORTED`.
- `auth/complete` accepts `{"params": {...}}` and returns the resulting
  `AuthStatus` (`authorized`, or `failed` if the adapter records failure).
- `auth/cancel` aborts a pending flow, is idempotent, and never logs out an
  authorized instance.
- `logout` clears the instance credentials and is idempotent.
- Credential parameters are never echoed in responses.
- Unknown instances return `404 PROVIDER_NOT_FOUND`.
- Invalid lifecycle transitions return `409`: `AUTH_PENDING`,
  `AUTH_ALREADY_AUTHORIZED`, `AUTH_NOT_PENDING`, `AUTH_REQUIRED`,
  `AUTH_STATE_INVALID`.
- With no registry injected the routes return `503 PROVIDERS_DISABLED`.

## 9. Control tools

`engine/core/agent/control` tools are **not** exposed over HTTP. There is no
`/v1/control` route. When a `*control.Service` is configured, the server injects
it into the agent service so the tools are available to the model only. Tenant
scope for every control call comes from the authenticated execution context, and
mutating tools fail closed without an authorizer and auditor.

## 10. Error envelope

All Runtime API errors use `infra/httperror`:

```json
{"code": "RUN_NOT_FOUND", "message": "run not found", "request_id": "..."}
```

Stable run codes: `INVALID_JSON`, `REQUEST_TOO_LARGE`, `VALIDATION_ERROR`,
`TENANT_MISMATCH`, `ORGANIZATION_REQUIRED`, `IDEMPOTENCY_KEY_CONFLICT`,
`IDEMPOTENCY_CONFLICT`, `RUN_NOT_FOUND`, `CHECKPOINT_NOT_FOUND`,
`RUN_TERMINAL`, `INVALID_TRANSITION`, `SNAPSHOT_CHANGED`, `LEASE_HELD`,
`ATTEMPTS_EXHAUSTED`, `NOT_IMPLEMENTED`, `NOT_FOUND`,
`METHOD_NOT_ALLOWED`, `INTERNAL_ERROR`.

Goal codes: `GOAL_NOT_FOUND`, `GOAL_TERMINAL`, `GOALS_DISABLED`.

Usage codes: `USAGE_DISABLED`; malformed queries reuse `VALIDATION_ERROR`.

Provider codes: `PROVIDER_NOT_FOUND`, `PROVIDERS_DISABLED`, `AUTH_PENDING`,
`AUTH_ALREADY_AUTHORIZED`, `AUTH_NOT_PENDING`, `AUTH_REQUIRED`,
`AUTH_STATE_INVALID`, `AUTH_MODE_UNSUPPORTED`, `INVALID_AUTH_MODE`,
`CAPABILITY_UNSUPPORTED`, `PROVIDER_STATUS_FAILED`,
`PROVIDER_OPERATION_FAILED`.

Unknown paths and unsupported methods under a Runtime API route return the same
envelope with `404 NOT_FOUND` and `405 METHOD_NOT_ALLOWED`.

## 11. Store and runner wiring

- `behavior/run.MemoryStore` is the default run store; `agentd` swaps to
  `behavior/run.PostgresStore` when `DATABASE_URL` is set and applies the
  idempotent run schema at startup.
- `runs.Service` takes an optional `runs.Runner`. Tests use `RunnerFunc` or a
  fake runner and never call providers. A runner receives a claimed `Task`,
  emits progress through `Task.Emit`, and may return a state snapshot that the
  service saves as a checkpoint before marking the run done.
- `runs.GoalStore` is the consumer-side goal surface; `*goal.Engine` is the
  default implementation passed to `server.Config.GoalStore`.
- `runs.UsageQuerier` is the consumer-side usage surface; a
  `*usage.Aggregator` over `usage.MemoryStore` is the default passed to
  `server.Config.Usage`.
- `server.Config.Providers` takes a `*provider.Registry`. Registration is the
  install step: it reads the descriptor and capabilities only and never starts
  auth or probes the network.
- `server.Config.Control` optionally injects a `*control.Service`. It adds
  agent-callable tools only and mounts no HTTP route.
- Each disabled dependency answers `503` with its own code instead of silently
  returning an empty success.
