package arandu

import "encoding/json"

// Role identifies the author of a message in a conversation.
type Role string

const (
	// RoleSystem denotes privileged developer/system instructions.
	RoleSystem Role = "system"
	// RoleUser denotes human user input.
	RoleUser Role = "user"
	// RoleAssistant denotes model output.
	RoleAssistant Role = "assistant"
	// RoleTool denotes a tool execution result.
	RoleTool Role = "tool"
)

// PartKind identifies the payload type of a structured message part.
type PartKind string

const (
	// PartText carries plain text content.
	PartText PartKind = "text"
	// PartData carries structured JSON or an untrusted data slice.
	PartData PartKind = "data"
	// PartRef carries a virtual-memory pointer to a Tier 0 EvidenceRef.
	PartRef PartKind = "ref"
	// PartImageURL carries an image reference URL.
	PartImageURL PartKind = "image_url"
)

// Part represents a typed segment within a Message.
type Part struct {
	Kind      PartKind        `json:"kind"`
	Text      string          `json:"text,omitempty"`
	Data      json.RawMessage `json:"data,omitempty"`
	RefID     string          `json:"ref_id,omitempty"`
	SourceURI string          `json:"source_uri,omitempty"`
	Trust     TrustLevel      `json:"trust,omitempty"`
}

// Message is a provider-agnostic conversation message.
type Message struct {
	Role       Role       `json:"role"`
	Content    string     `json:"content,omitempty"`
	Parts      []Part     `json:"parts,omitempty"`
	Trust      TrustLevel `json:"trust,omitempty"`
	ToolCalls  []ToolCall `json:"tool_calls,omitempty"`
	ToolCallID string     `json:"tool_call_id,omitempty"`
	Name       string     `json:"name,omitempty"`
}

// ToolDefinition describes a callable tool exposed to a model.
type ToolDefinition struct {
	Name        string          `json:"name"`
	Description string          `json:"description"`
	Parameters  json.RawMessage `json:"parameters"`
	Privilege   Privilege       `json:"privilege,omitempty"`
}

// ToolCall represents a tool invocation requested by a model.
type ToolCall struct {
	Index     int             `json:"index,omitempty"`
	ID        string          `json:"id"`
	Name      string          `json:"name"`
	Arguments json.RawMessage `json:"arguments"`
}

// ToolResult represents the output returned by executing a Tool.
type ToolResult struct {
	CallID   string          `json:"call_id"`
	Name     string          `json:"name"`
	Output   json.RawMessage `json:"output"`
	IsError  bool            `json:"is_error,omitempty"`
	Trust    TrustLevel      `json:"trust,omitempty"`
	SpillRef string          `json:"spill_ref,omitempty"`
}

// Usage tracks token and cost telemetry using exact integer micro-cents (1 cent = 10,000 micro-cents).
type Usage struct {
	InputTokens    int   `json:"input_tokens"`
	OutputTokens   int   `json:"output_tokens"`
	CachedTokens   int   `json:"cached_tokens,omitempty"`
	TotalTokens    int   `json:"total_tokens"`
	CostMicroCents int64 `json:"cost_micro_cents,omitempty"`
}
