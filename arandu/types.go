package arandu

import "encoding/json"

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
type StreamEvent struct {
	Type    string          `json:"type"`              // "chunk", "done", "error", "tool_call_start", "tool_call_end", "tool_result"
	Content string          `json:"content,omitempty"` // Text content for chunk/done/error
	Payload json.RawMessage `json:"payload,omitempty"` // Typed payload for tool events (JSON-marshaled)
}
