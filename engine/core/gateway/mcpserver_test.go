package gateway

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"testing"

	"github.com/aleconstancio/talos/engine/providers/llmiface"
)

type stubTool struct {
	name        string
	description string
	schema      map[string]any
	handler     func(ctx context.Context, input json.RawMessage) (any, error)
}

func (t *stubTool) Name() string        { return t.name }
func (t *stubTool) Description() string { return t.description }
func (t *stubTool) Schema() map[string]any {
	if t.schema != nil {
		return t.schema
	}
	return map[string]any{"type": "object", "properties": map[string]any{}}
}
func (t *stubTool) Execute(ctx context.Context, input json.RawMessage) (llmiface.ToolResult, error) {
	out, err := t.handler(ctx, input)
	if err != nil {
		return llmiface.ToolResult{}, err
	}
	raw, _ := json.Marshal(out)
	return llmiface.ToolResult{Output: raw}, nil
}

func mcpTestRegistry(tools ...Tool) *DefaultToolRegistry {
	r := NewToolRegistry(slog.Default().With("test", true))
	for _, tool := range tools {
		r.Register(tool)
	}
	return r
}

func TestMCPServer_HandleInitialize(t *testing.T) {
	registry := mcpTestRegistry()
	helper := NewMCPServerTestHelper(registry)

	req := `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2024-11-05","capabilities":{},"clientInfo":{"name":"test","version":"0.1"}}}`
	resp := helper.HandleRequest([]byte(req))
	if resp == nil {
		t.Fatal("expected response, got nil")
	}

	var parsed map[string]any
	if err := json.Unmarshal(resp, &parsed); err != nil {
		t.Fatalf("failed to parse response: %v", err)
	}

	if parsed["jsonrpc"] != "2.0" {
		t.Errorf("expected jsonrpc 2.0, got %v", parsed["jsonrpc"])
	}

	result, ok := parsed["result"].(map[string]any)
	if !ok {
		t.Fatal("expected result to be an object")
	}

	if result["protocolVersion"] != "2024-11-05" {
		t.Errorf("expected protocolVersion 2024-11-05, got %v", result["protocolVersion"])
	}

	serverInfo := result["serverInfo"].(map[string]any)
	if serverInfo["name"] != "talos-mcp-server" {
		t.Errorf("expected server name talos-mcp-server, got %v", serverInfo["name"])
	}
}

func TestMCPServer_HandleToolsList_Empty(t *testing.T) {
	registry := mcpTestRegistry()
	helper := NewMCPServerTestHelper(registry)

	req := `{"jsonrpc":"2.0","id":2,"method":"tools/list"}`
	resp := helper.HandleRequest([]byte(req))
	if resp == nil {
		t.Fatal("expected response, got nil")
	}

	var parsed map[string]any
	if err := json.Unmarshal(resp, &parsed); err != nil {
		t.Fatalf("failed to parse response: %v", err)
	}

	result := parsed["result"].(map[string]any)
	tools := result["tools"].([]any)
	if len(tools) != 0 {
		t.Errorf("expected 0 tools, got %d", len(tools))
	}
}

func TestMCPServer_HandleToolsList_WithTools(t *testing.T) {
	registry := mcpTestRegistry(
		&stubTool{name: "echo", description: "Echoes input", schema: map[string]any{"type": "object", "properties": map[string]any{"msg": map[string]any{"type": "string"}}}},
		&stubTool{name: "add", description: "Adds numbers", schema: map[string]any{"type": "object", "properties": map[string]any{}}},
	)
	helper := NewMCPServerTestHelper(registry)

	req := `{"jsonrpc":"2.0","id":3,"method":"tools/list"}`
	resp := helper.HandleRequest([]byte(req))
	if resp == nil {
		t.Fatal("expected response, got nil")
	}

	var parsed map[string]any
	if err := json.Unmarshal(resp, &parsed); err != nil {
		t.Fatalf("failed to parse response: %v", err)
	}

	result := parsed["result"].(map[string]any)
	tools := result["tools"].([]any)
	if len(tools) != 2 {
		t.Errorf("expected 2 tools, got %d", len(tools))
	}

	names := make(map[string]bool)
	for _, tool := range tools {
		tm := tool.(map[string]any)
		names[tm["name"].(string)] = true
	}
	if !names["echo"] || !names["add"] {
		t.Errorf("expected echo and add tools, got %v", names)
	}
}

func TestMCPServer_HandleToolsCall_Success(t *testing.T) {
	registry := mcpTestRegistry(
		&stubTool{
			name:        "echo",
			description: "Echoes input",
			handler: func(ctx context.Context, input json.RawMessage) (any, error) {
				var params map[string]string
				json.Unmarshal(input, &params)
				return map[string]string{"echoed": params["msg"]}, nil
			},
		},
	)
	helper := NewMCPServerTestHelper(registry)

	req := `{"jsonrpc":"2.0","id":4,"method":"tools/call","params":{"name":"echo","arguments":{"msg":"hello"}}}`
	resp := helper.HandleRequest([]byte(req))
	if resp == nil {
		t.Fatal("expected response, got nil")
	}

	var parsed map[string]any
	if err := json.Unmarshal(resp, &parsed); err != nil {
		t.Fatalf("failed to parse response: %v", err)
	}

	result := parsed["result"].(map[string]any)
	content := result["content"].([]any)
	if len(content) != 1 {
		t.Fatalf("expected 1 content item, got %d", len(content))
	}

	text := content[0].(map[string]any)["text"].(string)
	if text != `{"echoed":"hello"}` {
		t.Errorf("expected echoed hello, got %v", text)
	}
}

func TestMCPServer_HandleToolsCall_UnknownTool(t *testing.T) {
	registry := mcpTestRegistry()
	helper := NewMCPServerTestHelper(registry)

	req := `{"jsonrpc":"2.0","id":5,"method":"tools/call","params":{"name":"nonexistent","arguments":{}}}`
	resp := helper.HandleRequest([]byte(req))
	if resp == nil {
		t.Fatal("expected response, got nil")
	}

	var parsed map[string]any
	if err := json.Unmarshal(resp, &parsed); err != nil {
		t.Fatalf("failed to parse response: %v", err)
	}

	errObj := parsed["error"].(map[string]any)
	if int(errObj["code"].(float64)) != -32602 {
		t.Errorf("expected error code -32602, got %v", errObj["code"])
	}
}

func TestMCPServer_HandleToolsCall_ToolError(t *testing.T) {
	registry := mcpTestRegistry(
		&stubTool{
			name:        "fail",
			description: "Always fails",
			handler: func(ctx context.Context, input json.RawMessage) (any, error) {
				return nil, fmt.Errorf("deliberate failure")
			},
		},
	)
	helper := NewMCPServerTestHelper(registry)

	req := `{"jsonrpc":"2.0","id":6,"method":"tools/call","params":{"name":"fail","arguments":{}}}`
	resp := helper.HandleRequest([]byte(req))
	if resp == nil {
		t.Fatal("expected response, got nil")
	}

	var parsed map[string]any
	if err := json.Unmarshal(resp, &parsed); err != nil {
		t.Fatalf("failed to parse response: %v", err)
	}

	errObj := parsed["error"].(map[string]any)
	if int(errObj["code"].(float64)) != -32603 {
		t.Errorf("expected error code -32603, got %v", errObj["code"])
	}
}

func TestMCPServer_HandleToolsCall_InvalidParams(t *testing.T) {
	registry := mcpTestRegistry()
	helper := NewMCPServerTestHelper(registry)

	req := `{"jsonrpc":"2.0","id":7,"method":"tools/call","params":"not-an-object"}`
	resp := helper.HandleRequest([]byte(req))
	if resp == nil {
		t.Fatal("expected response, got nil")
	}

	var parsed map[string]any
	if err := json.Unmarshal(resp, &parsed); err != nil {
		t.Fatalf("failed to parse response: %v", err)
	}

	errObj := parsed["error"].(map[string]any)
	if int(errObj["code"].(float64)) != -32602 {
		t.Errorf("expected error code -32602, got %v", errObj["code"])
	}
}

func TestMCPServer_HandleUnknownMethod(t *testing.T) {
	registry := mcpTestRegistry()
	helper := NewMCPServerTestHelper(registry)

	req := `{"jsonrpc":"2.0","id":8,"method":"unknown/method"}`
	resp := helper.HandleRequest([]byte(req))
	if resp == nil {
		t.Fatal("expected response, got nil")
	}

	var parsed map[string]any
	if err := json.Unmarshal(resp, &parsed); err != nil {
		t.Fatalf("failed to parse response: %v", err)
	}

	errObj := parsed["error"].(map[string]any)
	if int(errObj["code"].(float64)) != -32601 {
		t.Errorf("expected error code -32601, got %v", errObj["code"])
	}
}

func TestMCPServer_HandleInitializedNotification(t *testing.T) {
	registry := mcpTestRegistry()
	helper := NewMCPServerTestHelper(registry)

	req := `{"jsonrpc":"2.0","method":"notifications/initialized"}`
	resp := helper.HandleRequest([]byte(req))
	if resp != nil {
		t.Errorf("expected nil response for notification, got %v", string(resp))
	}
}

func TestMCPServer_HandleParseError(t *testing.T) {
	registry := mcpTestRegistry()
	helper := NewMCPServerTestHelper(registry)

	resp := helper.HandleRequest([]byte(`not json`))
	if resp == nil {
		t.Fatal("expected response, got nil")
	}

	var parsed map[string]any
	if err := json.Unmarshal(resp, &parsed); err != nil {
		t.Fatalf("failed to parse response: %v", err)
	}

	errObj := parsed["error"].(map[string]any)
	if int(errObj["code"].(float64)) != -32700 {
		t.Errorf("expected error code -32700, got %v", errObj["code"])
	}
}

func TestMCPServer_ToolSchemaConversion(t *testing.T) {
	registry := mcpTestRegistry(
		&stubTool{
			name:        "typed",
			description: "A typed tool",
			schema: map[string]any{
				"type":       "object",
				"properties": map[string]any{"count": map[string]any{"type": "integer"}},
				"required":   []string{"count"},
			},
		},
	)
	helper := NewMCPServerTestHelper(registry)

	req := `{"jsonrpc":"2.0","id":9,"method":"tools/list"}`
	resp := helper.HandleRequest([]byte(req))

	var parsed map[string]any
	json.Unmarshal(resp, &parsed)

	result := parsed["result"].(map[string]any)
	tools := result["tools"].([]any)
	tool := tools[0].(map[string]any)

	if tool["name"] != "typed" {
		t.Errorf("expected name typed, got %v", tool["name"])
	}
	if tool["description"] != "A typed tool" {
		t.Errorf("expected description A typed tool, got %v", tool["description"])
	}

	inputSchema := tool["inputSchema"].(map[string]any)
	if inputSchema["type"] != "object" {
		t.Errorf("expected inputSchema type object, got %v", inputSchema["type"])
	}
}
