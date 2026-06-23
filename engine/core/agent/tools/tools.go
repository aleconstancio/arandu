package tools

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/aleconstancio/talos/engine/providers/llmiface"
)

// ToolInfo describes a tool available to the LLM.
type ToolInfo struct {
	Name        string         `json:"name"`
	Description string         `json:"description"`
	Parameters  map[string]any `json:"parameters"`
	Required    []string       `json:"required"`
}

// ToolResponse is the result of a tool execution.
type ToolResponse struct {
	Content  string `json:"content"`
	Metadata string `json:"metadata,omitempty"`
	IsError  bool   `json:"is_error"`
}

// BaseTool is the interface all built-in tools must implement.
type BaseTool interface {
	// Info returns the tool's metadata for LLM consumption.
	Info() ToolInfo
	// Run executes the tool with the given input and returns the result.
	Run(ctx context.Context, input json.RawMessage) (ToolResponse, error)
}

// ToToolDefinition converts a BaseTool to an llmiface.ToolDefinition
// for registration with the LLM gateway.
func ToToolDefinition(tool BaseTool) llmiface.ToolDefinition {
	info := tool.Info()
	return llmiface.ToolDefinition{
		Type: "function",
		Function: llmiface.Function{
			Name:        info.Name,
			Description: info.Description,
			Parameters:  info.Parameters,
		},
	}
}

// ToToolDefinitions converts multiple BaseTools to ToolDefinitions.
func ToToolDefinitions(tools ...BaseTool) []llmiface.ToolDefinition {
	defs := make([]llmiface.ToolDefinition, len(tools))
	for i, t := range tools {
		defs[i] = ToToolDefinition(t)
	}
	return defs
}

// FuncTool adapts a function to the BaseTool interface.
type FuncTool struct {
	info ToolInfo
	fn   func(ctx context.Context, input json.RawMessage) (ToolResponse, error)
}

// NewFuncTool creates a BaseTool from a function.
func NewFuncTool(info ToolInfo, fn func(ctx context.Context, input json.RawMessage) (ToolResponse, error)) *FuncTool {
	return &FuncTool{info: info, fn: fn}
}

func (t *FuncTool) Info() ToolInfo                                  { return t.info }
func (t *FuncTool) Run(ctx context.Context, input json.RawMessage) (ToolResponse, error) {
	return t.fn(ctx, input)
}

// TextResponse creates a successful text response.
func TextResponse(content string) ToolResponse {
	return ToolResponse{Content: content}
}

// ErrorResponse creates an error response.
func ErrorResponse(content string) ToolResponse {
	return ToolResponse{Content: content, IsError: true}
}

// FormatResponse marshals v to JSON and returns it as a text response.
func FormatResponse(v any) ToolResponse {
	raw, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return ErrorResponse(fmt.Sprintf("failed to format response: %v", err))
	}
	return TextResponse(string(raw))
}
