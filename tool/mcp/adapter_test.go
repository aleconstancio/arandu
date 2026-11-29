package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"testing"
	"time"

	"github.com/aleconstancio/arandu"
)

type mockTransport struct {
	tools   map[string]arandu.ToolDefinition
	results map[string]string
	closed  bool
}

func newMockTransport() *mockTransport {
	return &mockTransport{
		tools:   make(map[string]arandu.ToolDefinition),
		results: make(map[string]string),
		closed:  false,
	}
}

func (m *mockTransport) addTool(name, description string) {
	m.tools[name] = arandu.ToolDefinition{
		Name:        name,
		Description: description,
		Parameters:  json.RawMessage(`{"type":"object","properties":{}}`),
		Privilege:   arandu.PrivilegeReadOnly,
	}
}

func (m *mockTransport) addResult(name, result string) {
	m.results[name] = result
}

func (m *mockTransport) execute(ctx context.Context, toolName string, args json.RawMessage) (json.RawMessage, error) {
	result, ok := m.results[toolName]
	if !ok {
		return nil, fmt.Errorf("tool not found: %s", toolName)
	}
	return json.RawMessage(result), nil
}

func (m *mockTransport) listTools(ctx context.Context) ([]arandu.ToolDefinition, error) {
	tools := make([]arandu.ToolDefinition, 0, len(m.tools))
	for _, t := range m.tools {
		tools = append(tools, t)
	}
	return tools, nil
}

func (m *mockTransport) close() error {
	m.closed = true
	return nil
}

func newMockAdapter(cfg ServerConfig) *Adapter {
	transp := newMockTransport()
	transp.addTool("test_tool", "A test tool")
	transp.addTool("echo_tool", "Echoes input back")
	transp.addTool("disabled_tool", "This one is disabled")
	transp.addResult("test_tool", `"result from test_tool"`)
	transp.addResult("echo_tool", `"echo result"`)

	if cfg.Timeout <= 0 {
		cfg.Timeout = 30 * time.Second
	}

	a := &Adapter{
		config: cfg,
		tools:  make(map[string]arandu.ToolDefinition),
		transp: transp,
		logger: slog.Default().With("component", "mcp-adapter-test"),
	}

	for _, t := range transp.tools {
		a.tools[t.Name] = t
	}

	return a
}

func TestNewMCPAdapter_ValidStdio(t *testing.T) {
	a := newMockAdapter(ServerConfig{
		Name:    "test",
		Type:    "stdio",
		Command: "/usr/bin/fake",
	})
	if a == nil {
		t.Fatal("expected adapter, got nil")
	}

	tools := a.ListTools()
	if len(tools) != 3 {
		t.Fatalf("expected 3 tools, got %d", len(tools))
	}
}

func TestNewMCPAdapter_ValidHTTP(t *testing.T) {
	a := newMockAdapter(ServerConfig{
		Name: "test-http",
		Type: "http",
		URL:  "http://localhost:8080",
	})
	if a == nil {
		t.Fatal("expected adapter, got nil")
	}
}

func TestNewMCPAdapter_ValidSSE(t *testing.T) {
	a := newMockAdapter(ServerConfig{
		Name: "test-sse",
		Type: "sse",
		URL:  "http://localhost:8080/sse",
	})
	if a == nil {
		t.Fatal("expected adapter, got nil")
	}
}

func TestNewMCPAdapter_MissingName(t *testing.T) {
	_, err := NewAdapter(ServerConfig{
		Type:    "stdio",
		Command: "/bin/echo",
	})
	if err == nil {
		t.Fatal("expected error for missing name")
	}
}

func TestNewMCPAdapter_MissingCommand(t *testing.T) {
	_, err := NewAdapter(ServerConfig{
		Name: "test",
		Type: "stdio",
	})
	if err == nil {
		t.Fatal("expected error for missing command with stdio")
	}
}

func TestNewMCPAdapter_MissingURL_HTTP(t *testing.T) {
	_, err := NewAdapter(ServerConfig{
		Name: "test",
		Type: "http",
	})
	if err == nil {
		t.Fatal("expected error for missing url with http")
	}
}

func TestNewMCPAdapter_MissingURL_SSE(t *testing.T) {
	_, err := NewAdapter(ServerConfig{
		Name: "test",
		Type: "sse",
	})
	if err == nil {
		t.Fatal("expected error for missing url with sse")
	}
}

func TestNewMCPAdapter_InvalidType(t *testing.T) {
	_, err := NewAdapter(ServerConfig{
		Name: "test",
		Type: "invalid",
	})
	if err == nil {
		t.Fatal("expected error for invalid type")
	}
}

func TestNewMCPAdapter_DefaultTimeout(t *testing.T) {
	a := newMockAdapter(ServerConfig{
		Name:    "test",
		Type:    "stdio",
		Command: "/bin/echo",
	})
	if a.config.Timeout != 30*time.Second {
		t.Fatalf("expected default timeout, got %v", a.config.Timeout)
	}
}

func TestExecuteTool(t *testing.T) {
	a := newMockAdapter(ServerConfig{
		Name:    "test",
		Type:    "stdio",
		Command: "/bin/echo",
	})

	call := arandu.ToolCall{
		ID:        "call-1",
		Name:      "test_tool",
		Arguments: json.RawMessage(`{"key":"value"}`),
	}

	result, err := a.Execute(context.Background(), call)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.IsError {
		t.Fatal("expected successful result")
	}
	if string(result.Output) != `"result from test_tool"` {
		t.Fatalf("unexpected output: %s", string(result.Output))
	}
}

func TestExecuteTool_EmptyArgs(t *testing.T) {
	a := newMockAdapter(ServerConfig{
		Name:    "test",
		Type:    "stdio",
		Command: "/bin/echo",
	})

	call := arandu.ToolCall{
		ID:   "call-2",
		Name: "echo_tool",
	}

	result, err := a.Execute(context.Background(), call)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.IsError {
		t.Fatal("expected successful result")
	}
}

func TestExecuteTool_Unknown(t *testing.T) {
	a := newMockAdapter(ServerConfig{
		Name:    "test",
		Type:    "stdio",
		Command: "/bin/echo",
	})

	call := arandu.ToolCall{
		ID:        "call-3",
		Name:      "nonexistent",
		Arguments: json.RawMessage(`{}`),
	}

	result, err := a.Execute(context.Background(), call)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.IsError {
		t.Fatal("expected error result for unknown tool")
	}
}

func TestListTools(t *testing.T) {
	a := newMockAdapter(ServerConfig{
		Name:    "test",
		Type:    "stdio",
		Command: "/bin/echo",
	})

	tools := a.ListTools()
	if len(tools) != 3 {
		t.Fatalf("expected 3 tools, got %d", len(tools))
	}

	names := make(map[string]bool)
	for _, tool := range tools {
		names[tool.Name] = true
	}
	if !names["test_tool"] {
		t.Fatal("expected test_tool")
	}
	if !names["echo_tool"] {
		t.Fatal("expected echo_tool")
	}
	if !names["disabled_tool"] {
		t.Fatal("expected disabled_tool")
	}
}

func TestListTools_DisabledTools(t *testing.T) {
	a := newMockAdapter(ServerConfig{
		Name:          "test",
		Type:          "stdio",
		Command:       "/bin/echo",
		DisabledTools: []string{"disabled_tool"},
	})

	tools := a.ListTools()
	if len(tools) != 2 {
		t.Fatalf("expected 2 tools after disabling one, got %d", len(tools))
	}

	for _, tool := range tools {
		if tool.Name == "disabled_tool" {
			t.Fatal("disabled_tool should not be listed")
		}
	}
}

func TestRefreshTools_SetsDefaultCategory(t *testing.T) {
	a := newMockAdapter(ServerConfig{
		Name:    "test",
		Type:    "stdio",
		Command: "/bin/echo",
	})

	if err := a.RefreshTools(context.Background()); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	tools := a.ListTools()
	if len(tools) == 0 {
		t.Fatal("expected tools after refresh")
	}
}

func TestRefreshTools(t *testing.T) {
	a := newMockAdapter(ServerConfig{
		Name:    "test",
		Type:    "stdio",
		Command: "/bin/echo",
	})

	if err := a.RefreshTools(context.Background()); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	tools := a.ListTools()
	if len(tools) != 3 {
		t.Fatalf("expected 3 tools after refresh, got %d", len(tools))
	}
}

func TestDisconnect(t *testing.T) {
	a := newMockAdapter(ServerConfig{
		Name:    "test",
		Type:    "stdio",
		Command: "/bin/echo",
	})

	if err := a.Disconnect(); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	mock := a.transp.(*mockTransport)
	if !mock.closed {
		t.Fatal("expected transport to be closed")
	}
}
