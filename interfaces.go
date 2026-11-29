package arandu

import (
	"context"
	"encoding/json"
	"time"
)

// CompletionRequest configures a single LLM model invocation.
type CompletionRequest struct {
	Model           string           `json:"model"`
	Messages        []Message        `json:"messages"`
	Tools           []ToolDefinition `json:"tools,omitempty"`
	Stop            []string         `json:"stop,omitempty"`
	ResponseSchema  json.RawMessage  `json:"response_schema,omitempty"`
	Temperature     *float64         `json:"temperature,omitempty"`
	MaxOutputTokens *int             `json:"max_output_tokens,omitempty"`
}

// Completion represents the non-streaming result of an LLM call.
type Completion struct {
	Text         string     `json:"text"`
	Reasoning    string     `json:"reasoning,omitempty"`
	ToolCalls    []ToolCall `json:"tool_calls,omitempty"`
	FinishReason string     `json:"finish_reason,omitempty"`
	Usage        Usage      `json:"usage"`
}

// StreamChunk represents one incremental item from a streaming model response.
type StreamChunk struct {
	TextDelta      string     `json:"text_delta,omitempty"`
	ReasoningDelta string     `json:"reasoning_delta,omitempty"`
	ToolCalls      []ToolCall `json:"tool_calls,omitempty"`
	Usage          *Usage     `json:"usage,omitempty"`
	FinishReason   string     `json:"finish_reason,omitempty"`
	Err            error      `json:"-"`
}

// Model performs a synchronous LLM completion.
type Model interface {
	Complete(ctx context.Context, req CompletionRequest) (Completion, error)
}

// StreamModel performs both synchronous and streaming LLM completions.
type StreamModel interface {
	Model
	Stream(ctx context.Context, req CompletionRequest) (<-chan StreamChunk, error)
}

// Decider answers fast binary verification questions (System-1 contract).
type Decider interface {
	Decide(ctx context.Context, question, evidence string) (yes bool, probability float64, err error)
}

// Tool is a callable capability exposed to a model.
type Tool interface {
	Definition() ToolDefinition
	Execute(ctx context.Context, call ToolCall) (ToolResult, error)
}

// DecisionKind classifies the outcome of a Gate evaluation.
type DecisionKind string

// Gate decision outcomes.
const (
	DecisionAllow        DecisionKind = "allow"
	DecisionModify       DecisionKind = "modify"
	DecisionBlock        DecisionKind = "block"
	DecisionRequireHuman DecisionKind = "require_human"
)

// GateRequest describes an action subject to policy, IFC, or consent gating.
type GateRequest struct {
	Scope        Scope           `json:"scope"`
	RunID        string          `json:"run_id,omitempty"`
	SessionTrust TrustLevel      `json:"session_trust"`
	Action       string          `json:"action"`
	Tool         *ToolDefinition `json:"tool,omitempty"`
	Call         *ToolCall       `json:"call,omitempty"`
	Content      string          `json:"content,omitempty"`
	Metadata     map[string]any  `json:"metadata,omitempty"`
}

// GateDecision reports whether an evaluated action may proceed.
type GateDecision struct {
	Kind       DecisionKind   `json:"kind"`
	GateName   string         `json:"gate_name"`
	Reason     string         `json:"reason,omitempty"`
	ApprovalID string         `json:"approval_id,omitempty"`
	Metadata   map[string]any `json:"metadata,omitempty"`
}

// Gate evaluates deterministic policy, IFC, or consent rules before execution.
type Gate interface {
	Name() string
	Evaluate(ctx context.Context, req GateRequest) (GateDecision, error)
}

// Violation reports a deterministic post-generation verification failure.
type Violation struct {
	Code    string `json:"code"`
	Field   string `json:"field,omitempty"`
	Message string `json:"message"`
}

// Verifier checks model output deterministically before delivery (neuro-symbolic loop).
type Verifier interface {
	Name() string
	Verify(ctx context.Context, output string, meta map[string]any) ([]Violation, error)
}

// ContextRequest describes inputs needed to assemble a model prompt within budget.
type ContextRequest struct {
	Scope     Scope
	SessionID string
	RunID     string
	Query     string
	Messages  []Message
	MaxTokens int
	AsOf      *time.Time
	Metadata  map[string]any
}

// AssembledContext holds budgeted, redacted, and provenance-tagged prompt messages.
type AssembledContext struct {
	Messages     []Message
	SessionTrust TrustLevel
	MemoryRefs   []MemoryRefPayload
	TokenCount   int
	SnapshotHash string
}

// ContextBuilder assembles prompt context for a model invocation.
type ContextBuilder interface {
	Build(ctx context.Context, req ContextRequest) (AssembledContext, error)
}

// Observer receives canonical runtime events.
type Observer interface {
	Emit(ctx context.Context, ev Event)
}
