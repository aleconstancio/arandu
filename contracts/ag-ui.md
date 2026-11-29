# Arandu Event Stream Contract (SSE + Bidirectional Actions)

**Status:** authoritative for the streaming surface (`arandu.Event` + `httpapi/`).

`arandu.Event` (`event.go`), `arandu.StatePatch` (`patch.go`), and `arandu.UISurface` (`ui.go`) define the unified SSE streaming envelope and control surface between `httpapi` (`GET /v1/runs/{id}/events` + `POST /v1/runs/{id}/actions`) and UI/CLI clients.

## 1. Wire Contract

| Field / Surface | Contract (`arandu` + `httpapi/`) |
|---|---|
| **Event envelope** | `arandu.Event` (`id`, `seq`, `run_id`, `step_id`, `type`, `payload`, `timestamp`) |
| **Delivery** | HTTP SSE (`GET /v1/runs/{id}/events` with `id: <seq>`, `after_sequence`, `Last-Event-ID`, optional `follow=true`, or `?format=json`) |
| **Event types** | `connected`, `run.started`, `step.started`, `step.finished`, `text.delta`, `reasoning.delta`, `tool.call_start`, `tool.call_delta`, `tool.call_end`, `tool.result`, `tool.approval_required`, `state.snapshot`, `state.delta`, `ui.surface`, `memory.ref`, `usage`, `done`, `error` |
| **Bidirectional actions** | `POST /v1/runs/{id}/actions` (`approve_tool`, `reject_tool`, `patch_state`, `steer`, `cancel`) |
| **UI validation** | Closed-catalog A2UI validation via `guard.Catalog` / `guard.CatalogVerifier` before emitting `ui.surface` |

## 2. SSE Frame Format

```text
id: 1
event: text.delta
data: {"id":"evt_...","seq":1,"run_id":"run_...","type":"text.delta","payload":{"content":"..."},"timestamp":"2026-11-29T18:00:00Z"}

```
