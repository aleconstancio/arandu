package gateway

import (
	"context"
	"encoding/json"
	"log/slog"
	"os"
	"testing"

	"github.com/aleconstancio/talos/engine/providers/llmiface"
)

func newTestRegistry() *DefaultToolRegistry {
	return NewToolRegistry(slog.New(slog.NewTextHandler(os.Stderr, nil)))
}

func TestRegistryRegister(t *testing.T) {
	r := newTestRegistry()
	tool := NewFuncTool("echo", "Echo tool", func(ctx context.Context, input struct{}) (any, error) {
		return "ok", nil
	})

	r.Register(tool)

	got, ok := r.Get("echo")
	if !ok {
		t.Fatal("expected tool to be registered")
	}
	if got.Name() != "echo" {
		t.Errorf("expected name 'echo', got %v", got.Name())
	}
}

func TestRegistryGet(t *testing.T) {
	r := newTestRegistry()

	_, ok := r.Get("nonexistent")
	if ok {
		t.Fatal("expected false for nonexistent tool")
	}
}

func TestRegistryList(t *testing.T) {
	r := newTestRegistry()

	if tools := r.List(); len(tools) != 0 {
		t.Errorf("expected empty list, got %d tools", len(tools))
	}

	r.Register(NewFuncTool("a", "Tool A", func(ctx context.Context, input struct{}) (any, error) {
		return nil, nil
	}))
	r.Register(NewFuncTool("b", "Tool B", func(ctx context.Context, input struct{}) (any, error) {
		return nil, nil
	}))

	tools := r.List()
	if len(tools) != 2 {
		t.Errorf("expected 2 tools, got %d", len(tools))
	}

	names := make(map[string]bool)
	for _, tool := range tools {
		names[tool.Name()] = true
	}
	if !names["a"] || !names["b"] {
		t.Errorf("expected tools 'a' and 'b', got %v", names)
	}
}

func TestRegistryExecute(t *testing.T) {
	r := newTestRegistry()
	tool := NewFuncTool("add", "Add two numbers", func(ctx context.Context, input struct {
		A int `json:"a"`
		B int `json:"b"`
	}) (any, error) {
		return input.A + input.B, nil
	})
	r.Register(tool)

	call := llmiface.ToolCall{
		ID:   "call_1",
		Type: "function",
		Function: llmiface.FunctionCall{
			Name:      "add",
			Arguments: `{"a":3,"b":4}`,
		},
	}

	result, err := r.Execute(context.Background(), call)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.IsError {
		t.Fatalf("unexpected error result: %s", string(result.Output))
	}

	var output int
	if err := json.Unmarshal(result.Output, &output); err != nil {
		t.Fatalf("failed to unmarshal output: %v", err)
	}
	if output != 7 {
		t.Errorf("expected 7, got %d", output)
	}
}

func TestRegistryUnregister(t *testing.T) {
	r := newTestRegistry()
	tool := NewFuncTool("echo", "Echo tool", func(ctx context.Context, input struct{}) (any, error) {
		return "ok", nil
	})
	r.Register(tool)

	if !r.Unregister("echo") {
		t.Fatal("expected Unregister to return true for existing tool")
	}

	if _, ok := r.Get("echo"); ok {
		t.Fatal("expected tool to be removed")
	}

	if tools := r.List(); len(tools) != 0 {
		t.Errorf("expected empty list after unregister, got %d tools", len(tools))
	}
}

func TestRegistryUnregisterNonexistent(t *testing.T) {
	r := newTestRegistry()

	if r.Unregister("nonexistent") {
		t.Fatal("expected Unregister to return false for nonexistent tool")
	}
}

func TestRegistryUnregisterThenRegister(t *testing.T) {
	r := newTestRegistry()
	tool := NewFuncTool("echo", "Echo tool", func(ctx context.Context, input struct{}) (any, error) {
		return "ok", nil
	})
	r.Register(tool)

	r.Unregister("echo")

	r.Register(tool)

	got, ok := r.Get("echo")
	if !ok {
		t.Fatal("expected tool to be re-registered")
	}
	if got.Name() != "echo" {
		t.Errorf("expected name 'echo', got %v", got.Name())
	}
}

func TestRegistryExecuteUnknown(t *testing.T) {
	r := newTestRegistry()

	call := llmiface.ToolCall{
		ID:   "call_1",
		Type: "function",
		Function: llmiface.FunctionCall{
			Name:      "nonexistent",
			Arguments: "{}",
		},
	}

	result, err := r.Execute(context.Background(), call)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.IsError {
		t.Fatal("expected IsError=true for unknown tool")
	}
}
