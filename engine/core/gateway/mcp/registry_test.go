package mcp

import (
	"context"
	"log/slog"
	"testing"
	"time"

	"github.com/aleconstancio/talos/engine/core/gateway"
	"github.com/aleconstancio/talos/engine/providers/llmiface"
)

func newMockAdapterWithTools(name string, tools []llmiface.ToolDefinition, results map[string]string) *MCPAdapter {
	transp := newMockTransport()
	for _, tool := range tools {
		transp.tools[tool.Function.Name] = tool
	}
	for name, result := range results {
		transp.results[name] = result
	}

	cfg := ServerConfig{
		Name:    name,
		Type:    "stdio",
		Command: "/bin/fake",
		Timeout: 30 * time.Second,
	}

	a := &MCPAdapter{
		config: cfg,
		tools:  make(map[string]llmiface.ToolDefinition),
		transp: transp,
		logger: slog.Default().With("component", "mcp-adapter-test"),
	}

	for _, t := range tools {
		a.tools[t.Function.Name] = t
	}

	return a
}

func TestMCPRegistry_MultiAdapter(t *testing.T) {
	reg := NewMCPRegistry()

	adapter1 := newMockAdapterWithTools("a1", []llmiface.ToolDefinition{
		{
			Type: "function",
			Function: llmiface.Function{
				Name:        "tool_a",
				Description: "Tool A",
				Parameters:  map[string]any{},
			},
		},
	}, map[string]string{
		"tool_a": `"result from a"`,
	})

	adapter2 := newMockAdapterWithTools("a2", []llmiface.ToolDefinition{
		{
			Type: "function",
			Function: llmiface.Function{
				Name:        "tool_b",
				Description: "Tool B",
				Parameters:  map[string]any{},
			},
		},
	}, map[string]string{
		"tool_b": `"result from b"`,
	})

	reg.AddAdapter("a1", adapter1)
	reg.AddAdapter("a2", adapter2)

	tools := reg.ListAllTools()
	if len(tools) != 2 {
		t.Fatalf("expected 2 tools, got %d", len(tools))
	}
}

func TestMCPRegistry_ExecuteTool(t *testing.T) {
	reg := NewMCPRegistry()

	adapter := newMockAdapterWithTools("a1", []llmiface.ToolDefinition{
		{
			Type: "function",
			Function: llmiface.Function{
				Name:        "tool_x",
				Description: "Tool X",
				Parameters:  map[string]any{},
			},
		},
	}, map[string]string{
		"tool_x": `"x result"`,
	})

	reg.AddAdapter("a1", adapter)

	result, err := reg.ExecuteTool(context.Background(), llmiface.ToolCall{
		ID:   "call-1",
		Type: "function",
		Function: llmiface.FunctionCall{
			Name:      "tool_x",
			Arguments: `{}`,
		},
	})

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.IsError {
		t.Fatal("expected successful result")
	}
	if string(result.Output) != `"x result"` {
		t.Fatalf("unexpected output: %s", string(result.Output))
	}
}

func TestMCPRegistry_ToolDeduplication(t *testing.T) {
	reg := NewMCPRegistry()

	adapter1 := newMockAdapterWithTools("a1", []llmiface.ToolDefinition{
		{
			Type: "function",
			Function: llmiface.Function{
				Name:        "shared_tool",
				Description: "From adapter 1",
				Parameters:  map[string]any{},
			},
		},
	}, map[string]string{
		"shared_tool": `"from a1"`,
	})

	adapter2 := newMockAdapterWithTools("a2", []llmiface.ToolDefinition{
		{
			Type: "function",
			Function: llmiface.Function{
				Name:        "shared_tool",
				Description: "From adapter 2",
				Parameters:  map[string]any{},
			},
		},
	}, map[string]string{
		"shared_tool": `"from a2"`,
	})

	reg.AddAdapter("a1", adapter1)
	reg.AddAdapter("a2", adapter2)

	tools := reg.ListAllTools()
	if len(tools) != 1 {
		t.Fatalf("expected 1 deduplicated tool, got %d", len(tools))
	}
}

func TestMCPRegistry_ExecuteDeduplicated(t *testing.T) {
	reg := NewMCPRegistry()

	adapter1 := newMockAdapterWithTools("a1", []llmiface.ToolDefinition{
		{
			Type: "function",
			Function: llmiface.Function{
				Name:        "dup",
				Description: "From a1",
				Parameters:  map[string]any{},
			},
		},
	}, map[string]string{
		"dup": `"a1 result"`,
	})

	adapter2 := newMockAdapterWithTools("a2", []llmiface.ToolDefinition{
		{
			Type: "function",
			Function: llmiface.Function{
				Name:        "dup",
				Description: "From a2",
				Parameters:  map[string]any{},
			},
		},
	}, map[string]string{
		"dup": `"a2 result"`,
	})

	reg.AddAdapter("a1", adapter1)
	reg.AddAdapter("a2", adapter2)

	result, err := reg.ExecuteTool(context.Background(), llmiface.ToolCall{
		ID:   "call-dup",
		Type: "function",
		Function: llmiface.FunctionCall{
			Name:      "dup",
			Arguments: `{}`,
		},
	})

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.IsError {
		t.Fatal("expected successful result")
	}
	if string(result.Output) != `"a1 result"` {
		t.Fatalf("expected result from a1, got: %s", string(result.Output))
	}
}

func TestMCPRegistry_ExecuteUnknown(t *testing.T) {
	reg := NewMCPRegistry()

	result, err := reg.ExecuteTool(context.Background(), llmiface.ToolCall{
		ID:   "call-unknown",
		Type: "function",
		Function: llmiface.FunctionCall{
			Name:      "nonexistent",
			Arguments: `{}`,
		},
	})

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.IsError {
		t.Fatal("expected error result for unknown tool")
	}
}

func TestMCPRegistry_RemoveAdapter(t *testing.T) {
	reg := NewMCPRegistry()

	adapter := newMockAdapterWithTools("a1", []llmiface.ToolDefinition{
		{
			Type: "function",
			Function: llmiface.Function{
				Name:        "tool_z",
				Description: "Tool Z",
				Parameters:  map[string]any{},
			},
		},
	}, map[string]string{
		"tool_z": `"z result"`,
	})

	reg.AddAdapter("a1", adapter)
	if len(reg.ListAllTools()) != 1 {
		t.Fatal("expected 1 tool before removal")
	}

	reg.RemoveAdapter("a1")
	if len(reg.ListAllTools()) != 0 {
		t.Fatal("expected 0 tools after removal")
	}

	mock := adapter.transp.(*mockTransport)
	if !mock.closed {
		t.Fatal("expected transport to be closed after removal")
	}
}

func TestMCPRegistry_RefreshAll(t *testing.T) {
	reg := NewMCPRegistry()

	adapter1 := newMockAdapterWithTools("a1", []llmiface.ToolDefinition{
		{
			Type: "function",
			Function: llmiface.Function{
				Name:        "tool_a",
				Description: "Tool A",
				Parameters:  map[string]any{},
			},
		},
	}, map[string]string{
		"tool_a": `"a result"`,
	})

	reg.AddAdapter("a1", adapter1)

	if err := reg.RefreshAll(context.Background()); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	tools := reg.ListAllTools()
	if len(tools) != 1 {
		t.Fatalf("expected 1 tool after refresh, got %d", len(tools))
	}
}

func TestMCPRegistry_DisconnectAll(t *testing.T) {
	reg := NewMCPRegistry()

	adapter := newMockAdapterWithTools("a1", []llmiface.ToolDefinition{
		{
			Type: "function",
			Function: llmiface.Function{
				Name:        "tool_d",
				Description: "Tool D",
				Parameters:  map[string]any{},
			},
		},
	}, nil)

	reg.AddAdapter("a1", adapter)

	if err := reg.DisconnectAll(); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	mock := adapter.transp.(*mockTransport)
	if !mock.closed {
		t.Fatal("expected transport to be closed after disconnect all")
	}
}

func TestMCPRegistry_ImplementsToolExecutor(t *testing.T) {
	var reg gateway.ToolExecutor = NewMCPRegistry()
	_ = reg // compile-time check already done via var _ at top of file

	ctx := context.Background()
	result, err := reg.ExecuteTool(ctx, llmiface.ToolCall{
		ID:   "call-check",
		Type: "function",
		Function: llmiface.FunctionCall{
			Name:      "nonexistent",
			Arguments: `{}`,
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.IsError {
		t.Fatal("expected error for unknown tool")
	}
}

func TestMCPRegistry_MultipleAdaptersSameTool(t *testing.T) {
	reg := NewMCPRegistry()

	adapter1 := newMockAdapterWithTools("a1", []llmiface.ToolDefinition{
		{
			Type: "function",
			Function: llmiface.Function{
				Name:        "unique",
				Description: "Unique tool from a1",
				Parameters:  map[string]any{},
			},
		},
	}, map[string]string{
		"unique": `"from a1"`,
	})

	adapter2 := newMockAdapterWithTools("a2", []llmiface.ToolDefinition{
		{
			Type: "function",
			Function: llmiface.Function{
				Name:        "other",
				Description: "Other tool from a2",
				Parameters:  map[string]any{},
			},
		},
	}, map[string]string{
		"other": `"from a2"`,
	})

	reg.AddAdapter("a1", adapter1)
	reg.AddAdapter("a2", adapter2)

	// Execute unique tool from a1
	result, err := reg.ExecuteTool(context.Background(), llmiface.ToolCall{
		ID:   "call-unique",
		Type: "function",
		Function: llmiface.FunctionCall{
			Name:      "unique",
			Arguments: `{}`,
		},
	})
	if err != nil || result.IsError {
		t.Fatal("expected successful execution of unique tool")
	}

	// Execute other tool from a2
	result, err = reg.ExecuteTool(context.Background(), llmiface.ToolCall{
		ID:   "call-other",
		Type: "function",
		Function: llmiface.FunctionCall{
			Name:      "other",
			Arguments: `{}`,
		},
	})
	if err != nil || result.IsError {
		t.Fatal("expected successful execution of other tool")
	}
}
