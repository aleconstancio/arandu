package tool

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/aleconstancio/talos/engine/core/agent/tools"
)

// mockBaseTool implements tools.BaseTool for testing.
type mockBaseTool struct {
	name        string
	description string
	response    tools.ToolResponse
	runErr      error
}

func (m *mockBaseTool) Info() tools.ToolInfo {
	return tools.ToolInfo{
		Name:        m.name,
		Description: m.description,
	}
}

func (m *mockBaseTool) Run(ctx context.Context, input json.RawMessage) (tools.ToolResponse, error) {
	if m.runErr != nil {
		return tools.ToolResponse{}, m.runErr
	}
	return m.response, nil
}

func TestBaseToolAdapter(t *testing.T) {
	inner := &mockBaseTool{
		name:        "test_tool",
		description: "A test tool",
		response:    tools.ToolResponse{Content: "mock response"},
	}
	adapter := NewBaseToolAdapter(inner)

	if adapter.Name() != "test_tool" {
		t.Errorf("expected name 'test_tool', got: %s", adapter.Name())
	}

	if adapter.Description() != "A test tool" {
		t.Errorf("expected description 'A test tool', got: %s", adapter.Description())
	}

	result, err := adapter.Execute(context.Background(), json.RawMessage(`{}`))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if result.Content != "mock response" {
		t.Errorf("expected 'mock response', got: %s", result.Content)
	}
}

func TestBaseToolAdapterWithError(t *testing.T) {
	inner := &mockBaseTool{
		name:     "failing_tool",
		runErr:   errors.New("something went wrong"),
		response: tools.ToolResponse{},
	}
	adapter := NewBaseToolAdapter(inner)

	result, err := adapter.Execute(context.Background(), json.RawMessage(`{}`))
	if err == nil {
		t.Fatal("expected error, got nil")
	}

	if result.Error != "something went wrong" {
		t.Errorf("expected error message 'something went wrong', got: %s", result.Error)
	}
}

func TestBaseToolAdapterImplementsToolInterface(t *testing.T) {
	inner := &mockBaseTool{
		name:        "interface_test",
		description: "tests interface compliance",
		response:    tools.ToolResponse{Content: "ok"},
	}
	adapter := NewBaseToolAdapter(inner)

	// Verify adapter satisfies the Tool interface at compile time
	var _ Tool = adapter

	// Verify methods exist and work
	if adapter.Name() != "interface_test" {
		t.Errorf("expected name 'interface_test', got: %s", adapter.Name())
	}
}
