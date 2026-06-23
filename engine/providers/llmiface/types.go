// Package llmiface provides platform-agnostic interfaces for LLM interactions.
// It defines the LLMClient interface, message types, tool definitions, and
// a provider registry for dynamically selecting LLM backends.
package llmiface

import (
	"context"
	"encoding/json"
)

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

// Completion is the result of an LLM completion call.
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

// ToolCall represents a tool invocation requested by the LLM.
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

// ToolCategory classifies a tool's domain for routing, auditing, and compliance.
type ToolCategory string

const (
	CategoryInternal   ToolCategory = "internal"
	CategoryBrowser    ToolCategory = "browser"
	CategoryCompliance ToolCategory = "compliance"
	CategoryMemory     ToolCategory = "memory"
	CategoryMCP        ToolCategory = "mcp"
)

// ToolDefinition describes a tool available to the LLM.
type ToolDefinition struct {
	Type     string       `json:"type"`
	Category ToolCategory `json:"category,omitempty"`
	Function Function     `json:"function"`
}

// Function describes a callable function for tool definitions.
type Function struct {
	Name        string      `json:"name"`
	Description string      `json:"description"`
	Parameters  interface{} `json:"parameters"`
}

// ToolResult holds the output of a tool execution.
type ToolResult struct {
	Output  json.RawMessage `json:"output"`
	IsError bool            `json:"is_error,omitempty"`
}
