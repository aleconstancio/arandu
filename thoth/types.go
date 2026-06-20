package thoth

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
	Type    string `json:"type"`    // "chunk", "done", "error"
	Content string `json:"content"`
}
