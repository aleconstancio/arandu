package probat

import (
	"encoding/json"
	"fmt"
	"time"
)

// Usage tracks optional token and cost telemetry using exact integer micro-cents (1 cent = 10,000 micro-cents).
type Usage struct {
	InputTokens    int   `json:"input_tokens"`
	OutputTokens   int   `json:"output_tokens"`
	CachedTokens   int   `json:"cached_tokens,omitempty"`
	TotalTokens    int   `json:"total_tokens"`
	CostMicroCents int64 `json:"cost_micro_cents,omitempty"`
}

// EventType identifies a canonical runtime audit or lifecycle event kind.
type EventType string

// Canonical Probat runtime event types.
const (
	EventConnected         EventType = "connected"
	EventRunStarted        EventType = "run.started"
	EventStepStarted       EventType = "step.started"
	EventStepFinished      EventType = "step.finished"
	EventApprovalRequired  EventType = "approval.required"
	EventApprovalDecided   EventType = "approval.decided"
	EventArtifactCreated   EventType = "artifact.created"
	EventProposalEvaluated EventType = "proposal.evaluated"
	EventStateSnapshot     EventType = "state.snapshot"
	EventStateDelta        EventType = "state.delta"
	EventMemoryRef         EventType = "memory.ref"
	EventUsage             EventType = "usage"
	EventDone              EventType = "done"
	EventError             EventType = "error"
)

// Event is the canonical in-process and SSE event envelope.
type Event struct {
	ID        string          `json:"id,omitempty"`
	Seq       int64           `json:"seq"`
	RunID     string          `json:"run_id,omitempty"`
	WorkID    string          `json:"work_id,omitempty"`
	Type      EventType       `json:"type"`
	Payload   json.RawMessage `json:"payload"`
	Timestamp time.Time       `json:"timestamp"`
}

// NewEvent marshals payload into an Event envelope.
func NewEvent(evType EventType, payload any) (Event, error) {
	raw, err := json.Marshal(payload)
	if err != nil {
		return Event{}, fmt.Errorf("probat: marshal event %s: %w", evType, err)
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
		return out, fmt.Errorf("probat: empty payload for event %s", e.Type)
	}
	if err := json.Unmarshal(e.Payload, &out); err != nil {
		return out, fmt.Errorf("probat: decode event %s: %w", e.Type, err)
	}
	return out, nil
}

// ConnectedPayload is emitted when an SSE stream is established.
type ConnectedPayload struct {
	WorkID string `json:"work_id,omitempty"`
	RunID  string `json:"run_id,omitempty"`
}

// ApprovalRequiredPayload requests human confirmation for a gated action or artifact.
type ApprovalRequiredPayload struct {
	ApprovalID    string          `json:"approval_id"`
	RunID         string          `json:"run_id,omitempty"`
	WorkID        string          `json:"work_id,omitempty"`
	Action        string          `json:"action"`
	Arguments     json.RawMessage `json:"arguments,omitempty"`
	ChallengeHash string          `json:"challenge_hash,omitempty"`
	Reason        string          `json:"reason"`
	Risk          string          `json:"risk,omitempty"`
}

// StateSnapshotPayload transmits a full versioned state document.
type StateSnapshotPayload struct {
	Version uint64          `json:"version"`
	Data    json.RawMessage `json:"data"`
}

// StateDeltaPayload transmits an incremental RFC 6902 patch against shared state.
type StateDeltaPayload struct {
	Version uint64     `json:"version"`
	Patch   StatePatch `json:"patch"`
}

// MemoryRefPayload surfaces a recalled evidence or claim reference.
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

// DonePayload signals successful completion of a run or decision workflow.
type DonePayload struct {
	RunID string `json:"run_id,omitempty"`
	Text  string `json:"text,omitempty"`
	Usage Usage  `json:"usage,omitempty"`
}
