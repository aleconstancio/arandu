package streaming

// Event is a server-sent event with a typed payload.
type Event struct {
	ID    string `json:"id"`
	Event string `json:"event"` // "chunk", "stage", "error", "done"
	Data  any    `json:"data"`
}

// ChunkEvent carries a delta from a streaming LLM response.
type ChunkEvent struct {
	Content      string `json:"content"`
	FinishReason string `json:"finish_reason,omitempty"`
}

// StageEvent reports agent pipeline stage progress.
type StageEvent struct {
	Stage      string `json:"stage"`
	Status     string `json:"status"` // "started", "completed", "failed"
	DurationMs int64  `json:"duration_ms,omitempty"`
}

// ErrorEvent signals an error to the client.
type ErrorEvent struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}
