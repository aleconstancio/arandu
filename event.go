package arandu

import (
	"encoding/json"
	"fmt"
	"time"
)

// EventType identifies a canonical AG-UI / AG-UI event kind.
type EventType string

// Canonical AG-UI / AG-UI event types.
const (
	EventConnected        EventType = "connected"
	EventRunStarted       EventType = "run.started"
	EventStepStarted      EventType = "step.started"
	EventStepFinished     EventType = "step.finished"
	EventTextDelta        EventType = "text.delta"
	EventReasoningDelta   EventType = "reasoning.delta"
	EventToolCallStart    EventType = "tool.call_start"
	EventToolCallDelta    EventType = "tool.call_delta"
	EventToolCallEnd      EventType = "tool.call_end"
	EventToolResult       EventType = "tool.result"
	EventApprovalRequired EventType = "tool.approval_required"
	EventStateSnapshot    EventType = "state.snapshot"
	EventStateDelta       EventType = "state.delta"
	EventUISurface        EventType = "ui.surface"
	EventMemoryRef        EventType = "memory.ref"
	EventUsage            EventType = "usage"
	EventDone             EventType = "done"
	EventError            EventType = "error"
)

// Event is the single wire and in-process event contract across flow, run, httpapi, and UI consumers.
type Event struct {
	ID        string          `json:"id,omitempty"`
	Seq       int64           `json:"seq"`
	RunID     string          `json:"run_id,omitempty"`
	StepID    string          `json:"step_id,omitempty"`
	Type      EventType       `json:"type"`
	Payload   json.RawMessage `json:"payload"`
	Timestamp time.Time       `json:"timestamp"`
}

// NewEvent marshals payload into an Event envelope.
func NewEvent(evType EventType, payload any) (Event, error) {
	raw, err := json.Marshal(payload)
	if err != nil {
		return Event{}, fmt.Errorf("arandu: marshal event %s: %w", evType, err)
	}
	return Event{
		Type:      evType,
		Payload:   raw,
		Timestamp: time.Now().UTC(),
	}, nil
}

// DecodeEvent unmarshals an Event's JSON payload into T.
func DecodeEvent[T any](e Event) (T, error) {
	var out T
	if len(e.Payload) == 0 {
		return out, fmt.Errorf("arandu: empty payload for event %s", e.Type)
	}
	if err := json.Unmarshal(e.Payload, &out); err != nil {
		return out, fmt.Errorf("arandu: decode event %s: %w", e.Type, err)
	}
	return out, nil
}

// ConnectedPayload is emitted when an SSE stream is established.
type ConnectedPayload struct {
	SessionID string `json:"session_id,omitempty"`
	RunID     string `json:"run_id,omitempty"`
}

// StepPayload is emitted on step.started and step.finished.
type StepPayload struct {
	NodeID     string `json:"node_id"`
	Kind       string `json:"kind,omitempty"`
	Status     string `json:"status,omitempty"`
	DurationMs int64  `json:"duration_ms,omitempty"`
}

// TextDeltaPayload carries incremental assistant text.
type TextDeltaPayload struct {
	Content string `json:"content"`
}

// ReasoningDeltaPayload carries incremental reasoning text.
type ReasoningDeltaPayload struct {
	Text       string  `json:"text"`
	Confidence float64 `json:"confidence,omitempty"`
}

// ToolCallStartPayload announces the start of a tool call.
type ToolCallStartPayload struct {
	CallID    string    `json:"call_id"`
	Name      string    `json:"name"`
	Privilege Privilege `json:"privilege,omitempty"`
}

// ToolCallDeltaPayload streams partial JSON arguments for a tool call.
type ToolCallDeltaPayload struct {
	CallID         string `json:"call_id"`
	ArgumentsDelta string `json:"arguments_delta"`
}

// ToolCallEndPayload announces the finalized arguments of a tool call.
type ToolCallEndPayload struct {
	CallID    string          `json:"call_id"`
	Name      string          `json:"name"`
	Arguments json.RawMessage `json:"arguments"`
}

// ToolResultPayload reports the result of executing a tool call.
type ToolResultPayload struct {
	CallID   string          `json:"call_id"`
	Name     string          `json:"name"`
	Output   json.RawMessage `json:"output"`
	IsError  bool            `json:"is_error,omitempty"`
	SpillRef string          `json:"spill_ref,omitempty"`
}

// ApprovalRequiredPayload requests inline human approval for a tool call.
type ApprovalRequiredPayload struct {
	ApprovalID string          `json:"approval_id"`
	RunID      string          `json:"run_id"`
	CallID     string          `json:"call_id"`
	ToolName   string          `json:"tool_name"`
	Arguments  json.RawMessage `json:"arguments,omitempty"`
	Reason     string          `json:"reason"`
	Risk       string          `json:"risk,omitempty"`
}

// StateSnapshotPayload transmits a full versioned co-editing state document.
type StateSnapshotPayload struct {
	Version uint64          `json:"version"`
	Data    json.RawMessage `json:"data"`
}

// StateDeltaPayload transmits an incremental RFC 6902 patch against shared state.
type StateDeltaPayload struct {
	Version uint64     `json:"version"`
	Patch   StatePatch `json:"patch"`
}

// MemoryRefPayload surfaces a recalled epistemic memory reference.
type MemoryRefPayload struct {
	ID              string `json:"id"`
	Layer           string `json:"layer"`
	ShortHash       string `json:"short_hash,omitempty"`
	Preview         string `json:"preview"`
	EstimatedTokens int    `json:"estimated_tokens,omitempty"`
	Pinned          bool   `json:"pinned,omitempty"`
}

// ErrorPayload reports a structured runtime error on the event stream.
type ErrorPayload struct {
	Code      string `json:"code"`
	Message   string `json:"message"`
	Retryable bool   `json:"retryable,omitempty"`
}

// DonePayload signals successful completion of a turn or run.
type DonePayload struct {
	RunID string `json:"run_id,omitempty"`
	Text  string `json:"text,omitempty"`
	Usage Usage  `json:"usage,omitempty"`
}
