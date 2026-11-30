---
class: spec
status: living
updated: 2026-11-29
source_code: run/, run/runpg/, flow/, httpapi/, cmd/arandud/
---

# Arandu Runtime API — HTTP/SSE contract

> **Legacy (pre-Probat rebrand).** The `flow/` and `AG-UI` routes described here were removed. The
> current surface is `/v1/works/{id}/evidence`, `/artifacts`, `/proposals`, `/decisions/{id}`,
> `/decisions/{id}/approve`, `/works/{id}/audit`, and the `run/` endpoints. Prefer
> [`PROJECT.md`](../../PROJECT.md) and [`docs/reassessment.md`](../reassessment.md).

Reference HTTP surface (`httpapi/`) for durable runs, forks, HITL approvals,
shared-state patches, versioned artifacts, cryptographic audit dossiers, and epistemic revocation.
Arandu owns execution semantics; the host supplies tenant/actor identity via
`httpapi.ScopeResolver`.

## 1. Authentication and tenancy

Every `/v1` route uses `httpapi.ScopeResolver` (hosts mount `httpapi.NewServer`
behind their own JWT/session middleware; nil or failing resolver fails closed with `401 UNAUTHORIZED`):

- `ScopeResolver` injects `TenantID`, `SpaceID`, `AgentID`, and `ActorID`.
- `POST /v1/runs` rejects a body `tenant_id` that differs from `scope.TenantID` with `403 TENANT_MISMATCH`.
- Run, checkpoint, artifact, and audit reads/mutations for another tenant's run return `404 NOT_FOUND`.

## 2. Endpoints

| Method | Path | Success |
|---|---|---|
| GET | `/healthz` | `200` `{"status":"ok"}` |
| POST | `/v1/runs` | `201` new run, `200` idempotent replay |
| GET | `/v1/runs/{id}` | `200` run |
| GET | `/v1/runs/{id}/events` | `200` SSE stream (`id: <seq>`) or JSON cursor page |
| POST | `/v1/runs/{id}/actions` | `200` (`approve_tool`, `reject_tool`, `patch_state`, `cancel`) / `202` (`steer`) |
| POST | `/v1/runs/{id}/fork` | `201` forked child run from checkpoint |
| POST | `/v1/runs/{id}/cancel` | `200` canceled run (idempotent) |
| POST | `/v1/runs/{id}/resume` | `200` queued run |
| GET | `/v1/runs/{id}/checkpoints` | `200` array in save order |
| GET | `/v1/runs/{id}/artifacts` | `200` versioned artifacts list |
| GET | `/v1/runs/{id}/artifacts/{artifact_id}` | `200` artifact metadata & body |
| GET | `/v1/runs/{id}/audit` | `200` verifiable `AuditBundle` (`bundle_sha256`, verify via `httpapi.VerifyAuditBundle`) |
| GET | `/v1/memory/digest` | `200` human arbitration digest |
| POST | `/v1/memory/evidence/{id}/revoke` | `200` revoked evidence report |

Run statuses: `queued`, `running`, `waiting`, `blocked`, `done`, `failed`, `canceled`, `expired`.

## 3. SSE & Bidirectional Actions

- `GET /v1/runs/{id}/events` honors `after_sequence` and `Last-Event-ID`.
- Each SSE frame emits `id: <seq>`, `event: <type>`, and `data: <arandu.Event JSON with seq>`.
- Send `Accept: application/json` or `format=json` for a JSON cursor response (`run_id`, `events`, `next_sequence`, `has_more`).
- `POST /v1/runs/{id}/actions` dispatches `approve_tool`, `reject_tool`, `patch_state` (RFC 6902 optimistic concurrency), `steer` (appends `run.steer` event), and `cancel`.
