---
class: spec
status: living
updated: 2026-11-08
source_code: behavior/run/, apps/agentd/runs/, apps/agentd/server/
---

# Arandu Runtime API — HTTP/SSE contract

Reference daemon surface for durable runs. Arandu owns execution semantics; the
tenant comes from the caller's JWT and the store enforces lifecycle rules.

## 1. Authentication and tenancy

Every `/v1/runs` route uses the existing `agentd` auth middleware:

- `Authorization: Bearer <jwt>` (or the `token` query parameter for EventSource).
- The `organization_id` claim is the run tenant. `POST /v1/runs` rejects a body
  `tenant_id` that differs from the claim with `403 TENANT_MISMATCH`.
- Reads and mutations for a run owned by another tenant return
  `404 RUN_NOT_FOUND`, never a cross-tenant object.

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

## 6. Error envelope

All `/v1/runs` errors use `infra/httperror`:

```json
{"code": "RUN_NOT_FOUND", "message": "run not found", "request_id": "..."}
```

Stable codes: `INVALID_JSON`, `REQUEST_TOO_LARGE`, `VALIDATION_ERROR`,
`TENANT_MISMATCH`, `ORGANIZATION_REQUIRED`, `IDEMPOTENCY_KEY_CONFLICT`,
`IDEMPOTENCY_CONFLICT`, `RUN_NOT_FOUND`, `CHECKPOINT_NOT_FOUND`,
`RUN_TERMINAL`, `INVALID_TRANSITION`, `SNAPSHOT_CHANGED`, `LEASE_HELD`,
`ATTEMPTS_EXHAUSTED`, `NOT_IMPLEMENTED`, `NOT_FOUND`,
`METHOD_NOT_ALLOWED`, `INTERNAL_ERROR`.

Unknown paths and unsupported methods under `/v1/runs` return the same envelope
with `404 NOT_FOUND` and `405 METHOD_NOT_ALLOWED`.

## 7. Store and runner wiring

- `behavior/run.MemoryStore` is the default; `agentd` swaps to
  `behavior/run.PostgresStore` when `DATABASE_URL` is set and applies the
  idempotent run schema at startup.
- `runs.Service` takes an optional `runs.Runner`. Tests use `RunnerFunc` or a
  fake runner and never call providers. A runner receives a claimed `Task`,
  emits progress through `Task.Emit`, and may return a state snapshot that the
  service saves as a checkpoint before marking the run done.
