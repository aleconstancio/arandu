package pubsub

// Common event payloads for use with Broker[T].

// SessionEvent is emitted when a session is created, updated, or deleted.
type SessionEvent struct {
	SessionID     string
	OrganizationID string
	Title         string
}

// MessageEvent is emitted when a message is created or updated.
type MessageEvent struct {
	SessionID string
	MessageID string
	Role      string
}

// CostEvent is emitted when token usage is recorded.
type CostEvent struct {
	SessionID     string
	OrganizationID string
	Model         string
	InputTokens   int
	OutputTokens  int
	CostUSD       float64
}

// PermissionEvent is emitted when a permission request is made.
type PermissionEvent struct {
	RequestID string
	ToolName  string
	Action    string
	Approved  bool
}
