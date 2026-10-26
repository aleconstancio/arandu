# Arandu × Mycelium Streaming Contract

**Status:** authoritative for the arandu streaming surface as of 2026-09-30.
**Owners:** arandu (Go, producer) · mycelium (TypeScript, consumer).
**Scope:** the typed streaming contract between arandu's streaming endpoint and
mycelium's agentic/chat UI components.

This document is the contract. The Go implementation in `arandu/arandu/types.go` and
the TypeScript types in mycelium validate it.

> **Note on the original brief.** The handoff brief assumed `StreamEvent.Payload`
> was untyped (`json.RawMessage`) and that no payload structs existed. That was
> partly stale: an internal, richer streaming surface already exists in
> `engine/core/gateway/stream.go` (typed `any` payloads, event names
> `text_delta` / `tool_call_delta` / …). What is genuinely untyped is the **SDK
> `arandu.StreamEvent`** on the SSE endpoint. This document treats the SSE
> endpoint as the contract and records every divergence from the brief in
> [§7](#7-brief-vs-reality-divergences).

---

## 1. The two streaming surfaces (do not conflate)

| | SDK SSE stream | Gateway event channel |
|---|---|---|
| **Type** | `arandu.StreamEvent` (`arandu/arandu/types.go`) | `gateway.StreamEvent` (`engine/core/gateway/stream.go`) |
| **Delivery** | HTTP SSE to the browser | in-process `<-chan StreamEvent` |
| **Payload type** | `json.RawMessage` (**the gap**) | `any` (already typed) |
| **Event names** | `connected`, `chunk`, `done`, `error`, `tool_call_start`, `tool_call_delta`, `tool_call_end`, `tool_result` | `text_delta`, `tool_call_start`, `tool_call_delta`, `tool_call_end`, `tool_result`, `done`, `error` |
| **Who consumes** | mycelium / harness (via `RealtimeClient` or `EventSource`) | in-process callers (`arandu/stream.go`, library users) |

`arandu/stream.go` bridges the two: it ranges over the gateway channel and
re-emits each event as an SSE frame. **The SSE event names are the contract**;
the gateway names are an implementation detail.

There is also a **third** surface: the agentd SSE broker
(`infra/sse`, `GET …/chat/{sessionID}/stream` in `apps/agentd`) which broadcasts
**pipeline stage events** (`stage.started` / `stage.completed` / `stage.failed`)
and a `turn_complete` event. That is progress telemetry, not model/tool deltas.
See [§6](#6-out-of-scope-findings).

---

## 2. SSE wire format

**Endpoint:** `GET /api/v1/agent/chat/{id}/stream`
(registered in `arandu/wire.go`; handler `arandu/stream.go: handleStream`).

`{id}` is the session ID. The handler requires a prior user turn in the session;
the last user message drives the completion.

**Response headers** (`arandu/session_helpers.go: writeSSEHeaders`):

```
Content-Type: text/event-stream
Cache-Control: no-cache
Connection: keep-alive
X-Accel-Buffering: no
```

**Framing** (`arandu/stream.go: writeSSE`): one event per block, terminated by a
blank line. No `id:` line is emitted on this endpoint.

```
event: <type>
data: <json>

```

`<type>` is one of the event names in §3. `<json>` is the marshalled payload for
that event.

**Lifecycle (in order):**

1. `connected` — always first.
2. zero or more of `chunk` / `tool_call_start` / `tool_call_delta` / `tool_call_end` / `tool_result`.
3. `done` — terminal on success.
4. `error` — terminal on failure (may occur at any point; e.g. session not found
   or no user message).

The stream is closed by the server when the gateway channel closes.

---

## 3. Event catalogue — typed payloads (Go) + TypeScript equivalents

Go payload structs live in `arandu/arandu/types.go`. TypeScript equivalents are the
canonical shapes mycelium should decode into.

### 3.1 `connected`

First event after the SSE connection is established.

| Go (`ConnectedPayload`) | TypeScript |
|---|---|
| `SessionID string` → `session_id` | `{ session_id: string }` |

### 3.2 `chunk`

Incremental model text. Concatenate `content` across chunks to form the reply.

| Go (`ChunkPayload`) | TypeScript |
|---|---|
| `Content string` → `content` | `{ content: string }` |

Maps to mycelium `CopilotMessageList.streamingContent` (append per chunk) and
`ChatMessage.content`.

### 3.3 `done`

Terminal success event; carries the full assembled text.

| Go (`DonePayload`) | TypeScript |
|---|---|
| `SessionID string` → `session_id` | `{ session_id: string; text: string }` |
| `Text string` → `text` | |

Maps to `CopilotMessageList.messages` (push final agent message) and
`AgentChatPage.onSendMessage` completion.

### 3.4 `error`

Terminal failure event.

| Go (`ErrorPayload`) | TypeScript |
|---|---|
| `Message string` → `message` | `{ message: string }` |

**mapping gap:** mycelium has no dedicated chat error prop. See §4.

### 3.5 `tool_call_start`

A new tool call began. (Tool arguments stream separately via `tool_call_delta`.)

| Go (`ToolCallStartPayload`) | TypeScript |
|---|---|
| `ID string` → `id` | `{ id: string; name: string }` |
| `Name string` → `name` | |

Maps to mycelium `CopilotToolCall` / `ToolCall` with `status: "executing"`.

### 3.6 `tool_call_delta`

Incremental fragment of the tool-call arguments. Fragments must be concatenated
to reconstruct the full JSON argument string.

| Go (`ToolCallDeltaPayload`) | TypeScript |
|---|---|
| `ID string` → `id` | `{ id: string; arguments: string }` |
| `Arguments string` → `arguments` | |

### 3.7 `tool_call_end`

Tool-call streaming finished; carries the fully reassembled arguments.

| Go (`ToolCallEndPayload`) | TypeScript |
|---|---|
| `ID string` → `id` | `{ id: string; name: string; arguments: string }` |
| `Name string` → `name` | |
| `Arguments string` → `arguments` | |

### 3.8 `tool_result`

Result of executing the tool.

| Go (`ToolResultPayload`) | TypeScript |
|---|---|
| `ID string` → `id` | `{ id: string; name: string; output: unknown; is_error?: boolean }` |
| `Name string` → `name` | |
| `Output json.RawMessage` → `output` | |
| `IsError bool` → `is_error` (omitempty) | |

Maps to mycelium `CopilotToolCall.output` / `isError` and to
`ToolCallDisplay.result` + error status.

### 3.9 `memory_ref` — **NOT EMITTED (arandu gap)**

Reserved event. Payload struct exists so consumers can code against the shape,
but arandu never emits it today.

| Go (`MemoryRefPayload`) | TypeScript (`ChatMemoryRef` / `MemoryRef`) |
|---|---|
| `ID string` → `id` | `{ id: string; preview: string; estimatedTokens: number; pinned: boolean }` |
| `Preview string` → `preview` | |
| `EstimatedTokens int` → `estimated_tokens` | |
| `Pinned bool` → `pinned` | |

**arandu gap — needs implementation.** The data exists in the memory subsystem
(`engine/memory`, `domain.Memory*`); it is simply not surfaced on the stream.

### 3.10 `reasoning` — **NOT EMITTED (arandu gap)**

Reserved event mirroring mycelium's `ReasoningStep`.

| Go (`ReasoningPayload`) | TypeScript (`ReasoningStep`) |
|---|---|
| `Text string` → `text` | `{ text: string; confidence?: number }` |
| `Confidence float64` → `confidence` (omitempty) | |

**arandu gap — needs implementation.** arandu *does* produce reasoning
(`domain.ReasoningStep{Label, Content}`, `GatewayTurnResult.InternalMonologue`,
`ReplyInternalMonologue`), but none of it reaches the SSE stream.

---

## 4. Arandu domain types → mycelium component props

| Arandu type / field | Meaning | Mycelium consumer | Prop | Status |
|---|---|---|---|---|
| `ChunkPayload.Content` | streamed text | `CopilotMessageList` | `streamingContent` | ✅ direct |
| `DonePayload.Text` | final text | `CopilotMessageList` | `messages[].content` | ✅ direct |
| `domain.Message.Role` (`user`/`assistant`/`system`/`tool`) | turn role | `CopilotMessage` | `role: "user" \| "agent"` | ⚠️ mapping (`assistant`→`agent`, drop `system`/`tool` or map to `agent`) |
| `ToolCallStartPayload` + `ToolCallEndPayload` | tool invocation | `CopilotToolCall` | `{id, name, arguments, status}` | ✅ after concat |
| `ToolResultPayload.Output` | tool output | `ToolResult` / `CopilotToolCall` | `output` / `result` | ✅ |
| `ToolResultPayload.IsError` | failure flag | `CopilotToolCall` / `ToolCallDisplay` | `isError` → `status:"error"` | ✅ |
| `domain.ToolResult` | executed result | `ToolCallDisplay` | `result`, `status` | ✅ |
| `domain.ReasoningStep{Label, Content}` | reasoning | `ReasoningPanel` | `steps[{text, confidence?}]` | ❌ Not emitted; shape differs (`Label`/`Content` vs `text`) |
| `domain.Usage{PromptTokens, CompletionTokens, TotalTokens}` | token usage | `AgentStatus` | `tokenUsage:{prompt, completion}` | ⚠️ Not aired on SSE; maps cleanly if wired |
| memory entries (`engine/memory`) | recall | `MemoryDisplay` | `working/episodic/semantic: ChatMemoryRef[]` | ❌ Not emitted |
| `domain.GateResult` / gate stage | approval gate | `CopilotChain` | `status:"waiting_gate"` | ❌ Not on SSE (broker stage events only) |
| `domain.Category` / `Classification` | classification | `AiFeedMessage.category` | `category?: string` | ⚠️ via agentd persistence, not SSE |
| `GatewayTurnResult.SuggestedReactions` | reactions | — | — | ❌ no mycelium prop |
| `CopilotSuggestion.risk: RiskLevel` | risk | — | — | ❌ nothing in arandu |

### 4.1 Tool-call lifecycle → mycelium status

Arandu emits tool calls across three events; mycelium reduces them to a single
`status` on `CopilotToolCall` / `ToolCall`:

| Arandu event | Map to mycelium `status` |
|---|---|
| `tool_call_start` | `"executing"` |
| `tool_call_delta` | `"executing"` (accumulate `arguments`) |
| `tool_call_end` | `"executing"` (arguments complete; await result) |
| `tool_result` (no error) | `"done"` → `output` |
| `tool_result` (`is_error: true`) | `"error"` → `output` as error text |

---

## 5. Reconciliation decisions (mycelium types)

1. **Role vocabulary** — standardize on `role: "user" | "agent"` for the
   *message contract*. `chat/types.ts` `ChatMessage.sender` is renamed to
   `role`; `agentic/types.ts` `CopilotMessage` already used `role`. The
   low-level presentational components (`ChatMessage.svelte`,
   `ChatBubble.svelte`) keep their existing `sender` prop; container components
   (`ChatThread`, `AgentChatPage`) map `role → sender` so no component prop
   contract breaks.
   - **Note:** arandu emits `assistant` (not `agent`). A harness adapter must map
     `assistant → agent` at the boundary. This is the same mapping
     `ChatThread` performs internally.
2. **Tool status vocabulary** — standardize on `"pending" | "executing" | "done"
   | "error"` (`StepStatus` in the agentic domain). `chat/types.ts`
   `ToolCall.status` adopts it. `ToolCallDisplay.svelte`'s public `status` prop
   keeps `"pending" | "completed" | "error"` for backward compatibility;
   `AgentChatPage` maps `executing→pending`, `done→completed`.
3. **Field names aligned 1:1 with the Go payloads** for tool-call types:
   `arguments` (was `args`), `output` (was `result`), `isError` (was absent).
4. **`RiskLevel`** — retained as an IS for future use but flagged as a
   **mycelium gap**: arandu emits nothing that maps to it.

---

## 6. Gaps

### Arandu gaps — needs implementation

| Gap | Front-end consumer | Notes |
|---|---|---|
| `memory_ref` event never emitted | `MemoryDisplay`, `ChatMemoryRef` | memory data exists in `engine/memory`; wire the recall step to the stream |
| `reasoning` event never emitted | `ReasoningPanel`, `ReasoningStep` | reasoning exists (`domain.ReasoningStep`, `InternalMonologue`); surface it |
| token `usage` not aired on SSE | `AgentStatus.tokenUsage` | available in `domain.Usage` after completion; only persisted, never streamed |
| gate / approval not on SSE | `CopilotChain.waiting_gate` | gate exists as a pipeline stage but only emits broker stage events |
| no `id:` line on SSE frames | `RealtimeClient` gap detection | `RealtimeClient` reads `payload.seq`, which the SDK stream never sends; gap detection is inert here |
| `error` has no structured code | — | `ErrorPayload` is `{message}` only; no `code` field (the gateway has `code`, the SDK does not) |

### Mycelium gaps — remove or stub

| Gap | Notes |
|---|---|
| `CopilotSuggestion.risk: RiskLevel` | no producer in arandu; keep type, stub the value |
| `CopilotChain` / `ChainStatus` (`running`/`waiting_gate`) | no SSE producer; only approximable from broker stage events |
| `CopilotContextLayer`, `ToolCategory`, `DebateTurn` | no arandu producer; UI-local only |
| `ConnectionStatus` (`degraded`) | arandu's SDK stream has no `degraded` state |

---

## 7. Brief vs reality divergences

The handoff brief specified payload structs that do **not** match what arandu
actually emits. Implemented shapes follow **runtime truth**, not the brief's
assumed shapes.

| Brief asked for | Reality (implemented) | Why |
|---|---|---|
| `ToolCallStartPayload{ID, Name, Args}` | `{ID, Name}` | start carries no args; args arrive via `tool_call_delta`/`tool_call_end` |
| `ToolCallEndPayload{ID, Name, Result, Error}` | `{ID, Name, Arguments}` | end signals argument completion, not the result; the result is a separate `tool_result` event |
| `ToolResultPayload{ID, Content}` | `{ID, Name, Output, IsError}` | matches `gateway.ToolResultPayload`; loses `name`/error flag otherwise |
| `MemoryRefPayload{ID, Preview, EstimatedTokens, Pinned}` | same (kept) | reserved; not emitted |
| `ReasoningPayload{Text, Confidence}` | same (kept) | reserved; not emitted |
| File `arandu/types.go` | `arandu/arandu/types.go` | the `StreamEvent` with `Payload json.RawMessage` lives in the SDK sub-package, not the module root |
| Typed helpers `AsToolCallStart` etc. | implemented on `StreamEvent` (all event types) | decode `json.RawMessage` into the typed struct |
| `Payload` stays `json.RawMessage` | unchanged | additive only; JSON shape preserved (locked by test) |

The gateway's already-typed surface (`engine/core/gateway/stream.go`) is left
untouched — it is internal and out of this contract's scope.

---

## 8. Out of Scope Findings

- **`arandu/arandu/stream.go` bypasses `arandu.StreamEvent`.** The handler writes
  SSE frames directly from `gateway` payloads; the `StreamEvent` type is declared
  but never constructed. The typed payload structs added in `arandu/arandu/types.go`
  therefore document the wire, but are not yet used by the handler. A follow-up
  could make the handler build `StreamEvent`s, unifying the two representations.
- **agentd vs SDK duplication.** `apps/agentd` and the `arandu/` SDK are two
  parallel HTTP servers with overlapping chat/stream routes. Their streaming
  contracts differ (broker stage events vs gateway deltas). Consolidation is
  out of scope but is the largest source of confusion here.
- **`RealtimeClient` seq handling.** `mycelium/src/utils/createRealtime.svelte.ts`
  reads `payload.seq`, but `infra/sse` puts the sequence in the SSE `id:` line,
  not in the JSON body — so `seq` is always `-1` and gap detection never fires.
  The SDK stream does not send `id:` at all.
- **`docs/api.yaml` / `docs/openapi.yaml`** describe the SDK stream events
  (`chunk`, `done`, `error`, `tool_call_start`, `tool_call_end`, `tool_result`)
  but omit `connected` and `tool_call_delta` (openapi.yaml includes both). Docs
  and code should be reconciled.
- **`chat/index.ts` does not export chat types** (only components), while
  `agentic/index.ts` exports its types. This asymmetry made the chat types
  non-consumable from the package root; left as-is to avoid a public-surface
  change.
