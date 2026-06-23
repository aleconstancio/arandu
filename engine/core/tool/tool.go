package tool

import (
	"context"
	"encoding/json"
)

// Tool is the canonical interface for all tools in the system.
type Tool interface {
	// Execute runs the tool with the given parameters.
	Execute(ctx context.Context, params json.RawMessage) (Result, error)

	// Name returns the tool's name.
	Name() string

	// Description returns the tool's description.
	Description() string
}

// Result represents the output of a tool execution.
type Result struct {
	Content string `json:"content"`
	Data    any    `json:"data,omitempty"`
	Error   string `json:"error,omitempty"`
}
