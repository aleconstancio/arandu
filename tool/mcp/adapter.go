// Package mcp implements the Model Context Protocol (MCP) adapter for Arandu tools.
// It supports stdio, HTTP, and SSE transport types, enabling LLM agents to interact
// with external tools via the MCP standard.
package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/aleconstancio/arandu"
	"github.com/aleconstancio/arandu/tool"
)

var _ tool.Executor = (*Adapter)(nil)

// ServerConfig implements the type contract.
type ServerConfig struct {
	Name             string
	Type             string
	Command          string
	URL              string
	Timeout          time.Duration
	Env              map[string]string
	Headers          map[string]string
	Disabled         bool
	DisabledTools    []string
	DefaultPrivilege arandu.Privilege // Defaults to arandu.PrivilegePrivileged when zero.
}

// Adapter implements the type contract.
type Adapter struct {
	config ServerConfig
	mu     sync.RWMutex
	tools  map[string]arandu.ToolDefinition
	transp mcpTransport
	logger *slog.Logger
}

// NewAdapter creates an MCP Adapter for cfg.
func NewAdapter(cfg ServerConfig) (*Adapter, error) {
	if cfg.Name == "" {
		return nil, fmt.Errorf("mcp adapter: name is required")
	}

	if cfg.Timeout <= 0 {
		cfg.Timeout = 30 * time.Second
	}

	if cfg.Env == nil {
		cfg.Env = make(map[string]string)
	}

	if cfg.Headers == nil {
		cfg.Headers = make(map[string]string)
	}

	if cfg.DisabledTools == nil {
		cfg.DisabledTools = make([]string, 0)
	}
	if cfg.DefaultPrivilege == 0 {
		cfg.DefaultPrivilege = arandu.PrivilegePrivileged
	}

	logger := slog.Default().With("component", "mcp-adapter", "name", cfg.Name)

	var transp mcpTransport

	switch cfg.Type {
	case "stdio":
		if cfg.Command == "" {
			return nil, fmt.Errorf("mcp adapter: command is required for stdio transport")
		}
		t, err := newStdioTransport(cfg.Command, cfg.Env)
		if err != nil {
			return nil, fmt.Errorf("mcp adapter: stdio transport: %w", err)
		}
		transp = t

	case "http":
		if cfg.URL == "" {
			return nil, fmt.Errorf("mcp adapter: url is required for http transport")
		}
		transp = newHTTPTransport(cfg.URL, cfg.Headers, cfg.Timeout)

	case "sse":
		if cfg.URL == "" {
			return nil, fmt.Errorf("mcp adapter: url is required for sse transport")
		}
		transp = newSSETransport(cfg.URL, cfg.Headers, cfg.Timeout)

	default:
		return nil, fmt.Errorf("mcp adapter: unsupported transport type: %s", cfg.Type)
	}

	a := &Adapter{
		config: cfg,
		tools:  make(map[string]arandu.ToolDefinition),
		transp: transp,
		logger: logger,
	}

	return a, nil
}

// Execute implements the method contract.
func (a *Adapter) Execute(ctx context.Context, call arandu.ToolCall) (arandu.ToolResult, error) {
	if a.config.Disabled {
		return arandu.ToolResult{
			CallID:  call.ID,
			Name:    call.Name,
			Output:  json.RawMessage(fmt.Sprintf(`{"error":%q}`, fmt.Sprintf("mcp adapter %q is disabled", a.config.Name))),
			IsError: true,
			Trust:   arandu.TrustUntrustedExternal,
		}, nil
	}
	if a.transp == nil {
		return arandu.ToolResult{}, fmt.Errorf("mcp adapter %q: not connected", a.config.Name)
	}

	var args json.RawMessage
	if string(call.Arguments) != "" {
		args = json.RawMessage(string(call.Arguments))
	} else {
		args = json.RawMessage("{}")
	}

	a.logger.Debug("executing tool", "tool", call.Name)
	result, err := a.transp.execute(ctx, call.Name, args)
	if err != nil {
		a.logger.Error("tool execution failed", "tool", call.Name, "error", err)
		return arandu.ToolResult{
			CallID:  call.ID,
			Name:    call.Name,
			Output:  json.RawMessage(fmt.Sprintf(`{"error":%q}`, err.Error())),
			IsError: true,
			Trust:   arandu.TrustUntrustedExternal,
		}, nil
	}

	return arandu.ToolResult{
		CallID: call.ID,
		Name:   call.Name,
		Output: result,
		Trust:  arandu.TrustUntrustedExternal,
	}, nil
}

// ListTools implements the method contract.
func (a *Adapter) ListTools() []arandu.ToolDefinition {
	if a.config.Disabled {
		return nil
	}
	disabled := make(map[string]bool, len(a.config.DisabledTools))
	for _, name := range a.config.DisabledTools {
		disabled[name] = true
	}

	a.mu.RLock()
	defer a.mu.RUnlock()
	tools := make([]arandu.ToolDefinition, 0, len(a.tools))
	for name, def := range a.tools {
		if disabled[name] {
			continue
		}
		if def.Privilege == 0 {
			def.Privilege = a.config.DefaultPrivilege
		}
		tools = append(tools, def)
	}

	return tools
}

// RegisterTo registers all enabled tools from this adapter into a tool.Registry.
func (a *Adapter) RegisterTo(reg *tool.Registry) {
	if reg == nil || a.config.Disabled {
		return
	}
	for _, def := range a.ListTools() {
		reg.Register(&adapterTool{def: def, exec: a})
	}
}

type adapterTool struct {
	def  arandu.ToolDefinition
	exec tool.Executor
}

func (t *adapterTool) Definition() arandu.ToolDefinition { return t.def }
func (t *adapterTool) Execute(ctx context.Context, call arandu.ToolCall) (arandu.ToolResult, error) {
	return t.exec.Execute(ctx, call)
}

// Connect implements the method contract.
func (a *Adapter) Connect(ctx context.Context) error {
	if a.config.Type == "http" || a.config.Type == "sse" {
		if _, err := a.transp.listTools(ctx); err != nil {
			return fmt.Errorf("mcp adapter %q: connect check failed: %w", a.config.Name, err)
		}
	}

	return a.RefreshTools(ctx)
}

// Disconnect implements the method contract.
func (a *Adapter) Disconnect() error {
	if a.transp != nil {
		return a.transp.close()
	}
	return nil
}

// RefreshTools implements the method contract.
func (a *Adapter) RefreshTools(ctx context.Context) error {
	if a.transp == nil {
		return fmt.Errorf("mcp adapter %q: not connected", a.config.Name)
	}

	tools, err := a.transp.listTools(ctx)
	if err != nil {
		return fmt.Errorf("mcp adapter %q: refresh tools: %w", a.config.Name, err)
	}

	a.mu.Lock()
	a.tools = make(map[string]arandu.ToolDefinition, len(tools))
	for _, t := range tools {
		if t.Privilege == 0 {
			t.Privilege = a.config.DefaultPrivilege
		}
		a.tools[t.Name] = t
	}
	a.mu.Unlock()

	a.logger.Info("refreshed tools", "count", len(tools))
	return nil
}
