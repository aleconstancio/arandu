// Package mcp implements the Model Context Protocol (MCP) adapter for Talos's gateway.
// It supports stdio, HTTP, and SSE transport types, enabling LLM agents to interact
// with external tools via the MCP standard.
package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"time"

	"github.com/aleconstancio/talos/domain"
	"github.com/aleconstancio/talos/engine/core/gateway"
	"github.com/aleconstancio/talos/engine/providers/llmiface"
)

var _ gateway.ToolExecutor = (*MCPAdapter)(nil)

type ServerConfig struct {
	Name          string
	Type          string
	Command       string
	URL           string
	Timeout       time.Duration
	Env           map[string]string
	Headers       map[string]string
	Disabled      bool
	DisabledTools []string
}

type MCPAdapter struct {
	config  ServerConfig
	tools   map[string]llmiface.ToolDefinition
	transp  mcpTransport
	logger  *slog.Logger
}

func NewMCPAdapter(cfg ServerConfig) (*MCPAdapter, error) {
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

	a := &MCPAdapter{
		config: cfg,
		tools:  make(map[string]llmiface.ToolDefinition),
		transp: transp,
		logger: logger,
	}

	return a, nil
}

func (a *MCPAdapter) ExecuteTool(ctx context.Context, call domain.ToolCall) (domain.ToolResult, error) {
	if a.transp == nil {
		return domain.ToolResult{}, fmt.Errorf("mcp adapter %q: not connected", a.config.Name)
	}

	var args json.RawMessage
	if call.Function.Arguments != "" {
		args = json.RawMessage(call.Function.Arguments)
	} else {
		args = json.RawMessage("{}")
	}

	a.logger.Debug("executing tool", "tool", call.Function.Name)
	result, err := a.transp.execute(ctx, call.Function.Name, args)
	if err != nil {
		a.logger.Error("tool execution failed", "tool", call.Function.Name, "error", err)
		return domain.ToolResult{
			Content: json.RawMessage(fmt.Sprintf("%q", err.Error())),
			IsError: true,
		}, nil
	}

	return domain.ToolResult{Content: result}, nil
}

func (a *MCPAdapter) ListTools() []llmiface.ToolDefinition {
	disabled := make(map[string]bool, len(a.config.DisabledTools))
	for _, name := range a.config.DisabledTools {
		disabled[name] = true
	}

	tools := make([]llmiface.ToolDefinition, 0, len(a.tools))
	for name, def := range a.tools {
		if disabled[name] {
			continue
		}
		tools = append(tools, def)
	}

	return tools
}

func (a *MCPAdapter) Connect(ctx context.Context) error {
	if a.config.Type == "http" || a.config.Type == "sse" {
		if _, err := a.transp.listTools(ctx); err != nil {
			return fmt.Errorf("mcp adapter %q: connect check failed: %w", a.config.Name, err)
		}
	}

	return a.RefreshTools(ctx)
}

func (a *MCPAdapter) Disconnect() error {
	if a.transp != nil {
		return a.transp.close()
	}
	return nil
}

func (a *MCPAdapter) RefreshTools(ctx context.Context) error {
	if a.transp == nil {
		return fmt.Errorf("mcp adapter %q: not connected", a.config.Name)
	}

	tools, err := a.transp.listTools(ctx)
	if err != nil {
		return fmt.Errorf("mcp adapter %q: refresh tools: %w", a.config.Name, err)
	}

	a.tools = make(map[string]llmiface.ToolDefinition, len(tools))
	for _, t := range tools {
		t.Category = llmiface.CategoryMCP
		a.tools[t.Function.Name] = t
	}

	a.logger.Info("refreshed tools", "count", len(tools))
	return nil
}
