package arandu

import (
	"encoding/json"
	"fmt"
)

// ChatRequest is the request body for the chat endpoint.
type ChatRequest struct {
	SessionID string `json:"session_id,omitempty"`
	Message   string `json:"message"`
}

// ChatResponse is the response body for the chat endpoint.
type ChatResponse struct {
	SessionID string `json:"session_id,omitempty"`
	Reply     string `json:"reply"`
}

// StreamEvent is a single streaming event from the Stream method.
//
// The JSON shape is part of the public streaming contract shared with front-end
// consumers (see contracts/mycelium.md). Payload remains json.RawMessage for
// backward compatibility; use the As* helpers to decode it into the typed
// payload for each event type.
type StreamEvent struct {
	Type    string          `json:"type"`              // SSE event type, see the StreamEvent* constants
	Content string          `json:"content,omitempty"` // Text content for chunk/done/error
	Payload json.RawMessage `json:"payload,omitempty"` // Typed payload for tool events (JSON-marshaled)
}

// SSE event types emitted by the Stream endpoint
// (GET /api/v1/agent/chat/{id}/stream). These string values mirror the event
// names written by the streaming handler.
const (
	StreamEventConnected     = "connected"
	StreamEventChunk         = "chunk"
	StreamEventDone          = "done"
	StreamEventError         = "error"
	StreamEventToolCallStart = "tool_call_start"
	StreamEventToolCallDelta = "tool_call_delta"
	StreamEventToolCallEnd   = "tool_call_end"
	StreamEventToolResult    = "tool_result"

	// StreamEventMemoryRef and StreamEventReasoning are reserved by the
	// front-end contract but are NOT yet emitted by arandu. See
	// contracts/mycelium.md (flagged as "arandu gap").
	StreamEventMemoryRef = "memory_ref"
	StreamEventReasoning = "reasoning"
)

// ConnectedPayload is the data for a "connected" event.
type ConnectedPayload struct {
	SessionID string `json:"session_id"`
}

// ChunkPayload is the data for a "chunk" (incremental text) event.
type ChunkPayload struct {
	Content string `json:"content"`
}

// DonePayload is the data for a "done" event.
type DonePayload struct {
	SessionID string `json:"session_id"`
	Text      string `json:"text"`
}

// ErrorPayload is the data for an "error" event.
type ErrorPayload struct {
	Message string `json:"message"`
}

// ToolCallStartPayload is the data for a "tool_call_start" event.
// Mirrors gateway.ToolCallStartPayload.
type ToolCallStartPayload struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// ToolCallDeltaPayload is the data for a "tool_call_delta" event, carrying an
// incremental fragment of the tool-call arguments.
// Mirrors gateway.ToolCallDeltaPayload.
type ToolCallDeltaPayload struct {
	ID        string `json:"id"`
	Arguments string `json:"arguments"`
}

// ToolCallEndPayload is the data for a "tool_call_end" event, carrying the
// fully reassembled arguments.
// Mirrors gateway.ToolCallEndPayload.
type ToolCallEndPayload struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Arguments string `json:"arguments"`
}

// ToolResultPayload is the data for a "tool_result" event.
// Mirrors gateway.ToolResultPayload.
type ToolResultPayload struct {
	ID      string          `json:"id"`
	Name    string          `json:"name"`
	Output  json.RawMessage `json:"output"`
	IsError bool            `json:"is_error,omitempty"`
}

// MemoryRefPayload is the data for a "memory_ref" event.
// RESERVED: not yet emitted by arandu (front-end gap; see contracts/mycelium.md).
type MemoryRefPayload struct {
	ID              string `json:"id"`
	Preview         string `json:"preview"`
	EstimatedTokens int    `json:"estimated_tokens"`
	Pinned          bool   `json:"pinned"`
}

// ReasoningPayload is the data for a "reasoning" event.
// RESERVED: not yet emitted by arandu (front-end gap; see contracts/mycelium.md).
type ReasoningPayload struct {
	Text       string  `json:"text"`
	Confidence float64 `json:"confidence,omitempty"`
}

// decodePayload unmarshals the raw Payload into v.
func (e StreamEvent) decodePayload(v any) error {
	if len(e.Payload) == 0 {
		return fmt.Errorf("arandu: stream event %q has no payload", e.Type)
	}
	if err := json.Unmarshal(e.Payload, v); err != nil {
		return fmt.Errorf("arandu: decode %q payload: %w", e.Type, err)
	}
	return nil
}

// AsConnected decodes the payload of a "connected" event.
func (e StreamEvent) AsConnected() (*ConnectedPayload, error) {
	var p ConnectedPayload
	if err := e.decodePayload(&p); err != nil {
		return nil, err
	}
	return &p, nil
}

// AsChunk decodes the payload of a "chunk" event.
func (e StreamEvent) AsChunk() (*ChunkPayload, error) {
	var p ChunkPayload
	if err := e.decodePayload(&p); err != nil {
		return nil, err
	}
	return &p, nil
}

// AsDone decodes the payload of a "done" event.
func (e StreamEvent) AsDone() (*DonePayload, error) {
	var p DonePayload
	if err := e.decodePayload(&p); err != nil {
		return nil, err
	}
	return &p, nil
}

// AsError decodes the payload of an "error" event.
func (e StreamEvent) AsError() (*ErrorPayload, error) {
	var p ErrorPayload
	if err := e.decodePayload(&p); err != nil {
		return nil, err
	}
	return &p, nil
}

// AsToolCallStart decodes the payload of a "tool_call_start" event.
func (e StreamEvent) AsToolCallStart() (*ToolCallStartPayload, error) {
	var p ToolCallStartPayload
	if err := e.decodePayload(&p); err != nil {
		return nil, err
	}
	return &p, nil
}

// AsToolCallDelta decodes the payload of a "tool_call_delta" event.
func (e StreamEvent) AsToolCallDelta() (*ToolCallDeltaPayload, error) {
	var p ToolCallDeltaPayload
	if err := e.decodePayload(&p); err != nil {
		return nil, err
	}
	return &p, nil
}

// AsToolCallEnd decodes the payload of a "tool_call_end" event.
func (e StreamEvent) AsToolCallEnd() (*ToolCallEndPayload, error) {
	var p ToolCallEndPayload
	if err := e.decodePayload(&p); err != nil {
		return nil, err
	}
	return &p, nil
}

// AsToolResult decodes the payload of a "tool_result" event.
func (e StreamEvent) AsToolResult() (*ToolResultPayload, error) {
	var p ToolResultPayload
	if err := e.decodePayload(&p); err != nil {
		return nil, err
	}
	return &p, nil
}

// AsMemoryRef decodes the payload of a "memory_ref" event.
func (e StreamEvent) AsMemoryRef() (*MemoryRefPayload, error) {
	var p MemoryRefPayload
	if err := e.decodePayload(&p); err != nil {
		return nil, err
	}
	return &p, nil
}

// AsReasoning decodes the payload of a "reasoning" event.
func (e StreamEvent) AsReasoning() (*ReasoningPayload, error) {
	var p ReasoningPayload
	if err := e.decodePayload(&p); err != nil {
		return nil, err
	}
	return &p, nil
}
