package mcp

import (
	"context"
	"encoding/json"
	"log/slog"
	"testing"
	"time"

	"github.com/aleconstancio/arandu"
	"github.com/aleconstancio/arandu/tool"
)

func newMockAdapterWithTools(name string, tools []arandu.ToolDefinition, results map[string]string) *Adapter {
	transp := newMockTransport()
	for _, tool := range tools {
		transp.tools[tool.Name] = tool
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

	a := &Adapter{
		config: cfg,
		tools:  make(map[string]arandu.ToolDefinition),
		transp: transp,
		logger: slog.Default().With("component", "mcp-adapter-test"),
	}

	for _, t := range tools {
		a.tools[t.Name] = t
	}

	return a
}

func TestMCPRegistry_MultiAdapter(t *testing.T) {
	reg := NewRegistry()

	adapter1 := newMockAdapterWithTools("a1", []arandu.ToolDefinition{
		{Name: "tool_a", Description: "Tool A", Parameters: json.RawMessage(`{}`)},
	}, map[string]string{
		"tool_a": `"result from a"`,
	})

	adapter2 := newMockAdapterWithTools("a2", []arandu.ToolDefinition{
		{Name: "tool_b", Description: "Tool B", Parameters: json.RawMessage(`{}`)},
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
	reg := NewRegistry()

	adapter := newMockAdapterWithTools("a1", []arandu.ToolDefinition{
		{Name: "tool_x", Description: "Tool X", Parameters: json.RawMessage(`{}`)},
	}, map[string]string{
		"tool_x": `"x result"`,
	})

	reg.AddAdapter("a1", adapter)

	result, err := reg.Execute(context.Background(), arandu.ToolCall{
		ID:        "call-1",
		Name:      "tool_x",
		Arguments: json.RawMessage(`{}`),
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
	reg := NewRegistry()

	adapter1 := newMockAdapterWithTools("a1", []arandu.ToolDefinition{
		{Name: "shared_tool", Description: "From adapter 1", Parameters: json.RawMessage(`{}`)},
	}, map[string]string{
		"shared_tool": `"from a1"`,
	})

	adapter2 := newMockAdapterWithTools("a2", []arandu.ToolDefinition{
		{Name: "shared_tool", Description: "From adapter 2", Parameters: json.RawMessage(`{}`)},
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
	reg := NewRegistry()

	adapter1 := newMockAdapterWithTools("a1", []arandu.ToolDefinition{
		{Name: "dup", Description: "From a1", Parameters: json.RawMessage(`{}`)},
	}, map[string]string{
		"dup": `"a1 result"`,
	})

	adapter2 := newMockAdapterWithTools("a2", []arandu.ToolDefinition{
		{Name: "dup", Description: "From a2", Parameters: json.RawMessage(`{}`)},
	}, map[string]string{
		"dup": `"a2 result"`,
	})

	reg.AddAdapter("a1", adapter1)
	reg.AddAdapter("a2", adapter2)

	result, err := reg.Execute(context.Background(), arandu.ToolCall{
		ID:        "call-dup",
		Name:      "dup",
		Arguments: json.RawMessage(`{}`),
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
	reg := NewRegistry()

	result, err := reg.Execute(context.Background(), arandu.ToolCall{
		ID:        "call-unknown",
		Name:      "nonexistent",
		Arguments: json.RawMessage(`{}`),
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.IsError {
		t.Fatal("expected error result for unknown tool")
	}
}

func TestMCPRegistry_RemoveAdapter(t *testing.T) {
	reg := NewRegistry()

	adapter := newMockAdapterWithTools("a1", []arandu.ToolDefinition{
		{Name: "tool_z", Description: "Tool Z", Parameters: json.RawMessage(`{}`)},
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
	reg := NewRegistry()

	adapter1 := newMockAdapterWithTools("a1", []arandu.ToolDefinition{
		{Name: "tool_a", Description: "Tool A", Parameters: json.RawMessage(`{}`)},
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
	reg := NewRegistry()

	adapter := newMockAdapterWithTools("a1", []arandu.ToolDefinition{
		{Name: "tool_d", Description: "Tool D", Parameters: json.RawMessage(`{}`)},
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
	var reg tool.Executor = NewRegistry()
	_ = reg // compile-time check already done via var _ at top of file

	ctx := context.Background()
	result, err := reg.Execute(ctx, arandu.ToolCall{
		ID:        "call-check",
		Name:      "nonexistent",
		Arguments: json.RawMessage(`{}`),
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.IsError {
		t.Fatal("expected error for unknown tool")
	}
}

func TestMCPRegistry_MultipleAdaptersSameTool(t *testing.T) {
	reg := NewRegistry()

	adapter1 := newMockAdapterWithTools("a1", []arandu.ToolDefinition{
		{Name: "unique", Description: "Unique tool from a1", Parameters: json.RawMessage(`{}`)},
	}, map[string]string{
		"unique": `"from a1"`,
	})

	adapter2 := newMockAdapterWithTools("a2", []arandu.ToolDefinition{
		{Name: "other", Description: "Other tool from a2", Parameters: json.RawMessage(`{}`)},
	}, map[string]string{
		"other": `"from a2"`,
	})

	reg.AddAdapter("a1", adapter1)
	reg.AddAdapter("a2", adapter2)

	// Execute unique tool from a1
	result, err := reg.Execute(context.Background(), arandu.ToolCall{
		ID:        "call-unique",
		Name:      "unique",
		Arguments: json.RawMessage(`{}`),
	})
	if err != nil || result.IsError {
		t.Fatal("expected successful execution of unique tool")
	}

	// Execute other tool from a2
	result, err = reg.Execute(context.Background(), arandu.ToolCall{
		ID:        "call-other",
		Name:      "other",
		Arguments: json.RawMessage(`{}`),
	})
	if err != nil || result.IsError {
		t.Fatal("expected successful execution of other tool")
	}
}
