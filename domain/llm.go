package domain

import "context"

// LLMClient defines the interface for LLM completion providers.
type LLMClient interface {
	Complete(ctx context.Context, messages []Message, stop []string, opts RequestOptions) (Completion, error)
	CompleteStream(ctx context.Context, messages []Message, stop []string, opts RequestOptions) (<-chan StreamChunk, error)
}

// StreamChunk represents a single chunk from a streaming LLM response.
type StreamChunk struct {
	Delta        string     `json:"delta,omitempty"`
	ToolCalls    []ToolCall `json:"tool_calls,omitempty"`
	FinishReason string     `json:"finish_reason,omitempty"`
	Err          error      `json:"-"`
}

// Message is a platform-agnostic chat message for LLM calls.
type Message struct {
	Role       string      `json:"role"`
	Content    interface{} `json:"content"`
	ToolCalls  []ToolCall  `json:"tool_calls,omitempty"`
	ToolCallID string      `json:"tool_call_id,omitempty"`
	Name       string      `json:"name,omitempty"`
}

// RequestOptions configures an LLM completion request.
type RequestOptions struct {
	Model            string           `json:"model"`
	ResponseMimeType string           `json:"response_mime_type"`
	ResponseSchema   interface{}      `json:"response_schema,omitempty"`
	Temperature      *float64         `json:"temperature,omitempty"`
	MaxOutputTokens  *int             `json:"max_output_tokens,omitempty"`
	Tools            []ToolDefinition `json:"tools,omitempty"`
	ToolChoice       interface{}      `json:"tool_choice,omitempty"`
	Stream           bool             `json:"stream,omitempty"`
}

// ProviderConfig holds LLM provider configuration.
type ProviderConfig struct {
	Name    string      `yaml:"name" json:"name" jsonschema:"description=Provider display name"`
	Type    string      `yaml:"type" json:"type" jsonschema:"description=Provider type (openai-compat, gemini),enum=openai-compat,enum=gemini"`
	BaseURL string      `yaml:"base_url" json:"base_url" jsonschema:"description=API base URL"`
	APIKey  string      `yaml:"api_key,omitempty" json:"api_key,omitempty" jsonschema:"description=API key"`
	Models  []ModelInfo `yaml:"models,omitempty" json:"models" jsonschema:"description=Available models"`
}

// ModelInfo describes an LLM model.
type ModelInfo struct {
	ID            string  `json:"id" jsonschema:"description=Model identifier"`
	Name          string  `json:"name" jsonschema:"description=Model display name"`
	ContextWindow int     `json:"context_window" jsonschema:"description=Maximum context window in tokens"`
	MaxTokens     int     `json:"max_tokens,omitempty" jsonschema:"description=Maximum output tokens"`
	CostPer1MIn   float64 `json:"cost_per_1m_in,omitempty" jsonschema:"description=Cost per 1M input tokens (USD)"`
	CostPer1MOut  float64 `json:"cost_per_1m_out,omitempty" jsonschema:"description=Cost per 1M output tokens (USD)"`
	CanReason     bool    `json:"can_reason,omitempty" jsonschema:"description=Model supports reasoning/thinking"`
}
