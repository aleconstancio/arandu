// Package llm defines the core types for LLM interactions.
// This package provides the foundation types that the agent pipeline uses
// for LLM requests and responses, without depending on specific implementations.
package llm

import "context"

// LLMClient is the core interface for LLM interactions.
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

// Message represents a message in an LLM conversation.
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

// Completion represents the result of an LLM completion.
type Completion struct {
	Text         string     `json:"text"`
	ToolCalls    []ToolCall `json:"tool_calls,omitempty"`
	FinishReason string     `json:"finish_reason,omitempty"`
	Usage        *Usage     `json:"usage,omitempty"`
}

// Usage reports token consumption from an LLM call.
type Usage struct {
	PromptTokens     int `json:"prompt_tokens"`
	CompletionTokens int `json:"completion_tokens"`
	TotalTokens      int `json:"total_tokens"`
}

// ToolCall represents a tool call from the LLM.
type ToolCall struct {
	ID       string       `json:"id"`
	Type     string       `json:"type"`
	Function FunctionCall `json:"function"`
}

// FunctionCall holds the name and serialized arguments of a tool call.
type FunctionCall struct {
	Name      string `json:"name"`
	Arguments string `json:"arguments"`
}

// ToolCategory categorizes tools for the LLM.
type ToolCategory string

// ToolDefinition describes a tool available to the LLM.
type ToolDefinition struct {
	Name        string       `json:"name"`
	Description string       `json:"description"`
	Parameters  Function     `json:"parameters,omitempty"`
	Category    ToolCategory `json:"category,omitempty"`
}

// Function represents a function schema for tool definitions.
type Function struct {
	Name        string      `json:"name"`
	Description string      `json:"description"`
	Parameters  interface{} `json:"parameters"`
}

// ToolResult represents the result of executing a tool.
type ToolResult struct {
	Content interface{} `json:"content"`
	IsError bool        `json:"is_error,omitempty"`
}
