# MCP Integration

> **Legacy (pre-Probat rebrand).** This spec describes the removed `tool/mcp` *client*. Probat now
> ships an MCP *server* (`mcp/`, `probat mcp`) exposing `probat.*` tools. Prefer
> [`PROJECT.md`](../../PROJECT.md) and [`docs/reassessment.md`](../reassessment.md).

> Model Context Protocol (MCP) adapter for connecting Arandu agents to external tools.

## Overview

The MCP adapter enables Arandu agents to interact with external tool servers via the Model Context Protocol standard. It supports stdio, HTTP, and SSE transports, tool discovery, and a registry for managing multiple MCP servers.

## Architecture

```
LLM Agent
    ↓ ToolCall
MCPRegistry
    ↓ routes by tool name
MCPAdapter
    ↓ JSON-RPC 2.0
MCP Server (stdio / HTTP / SSE)
```

## Transports

| Transport | Protocol | Use Case |
|-----------|----------|----------|
| `stdio` | JSON-RPC over stdin/stdout | Local CLI tools, subprocess-based servers |
| `http` | JSON-RPC over HTTP POST | Remote REST-like MCP servers |
| `sse` | JSON-RPC over SSE | Streaming-capable remote servers |

### stdio Transport

Spawns a subprocess and communicates via stdin/stdout:

```go
adapter, err := mcp.NewAdapter(mcp.ServerConfig{
    Name:    "filesystem",
    Type:    "stdio",
    Command: "npx -y @modelcontextprotocol/server-filesystem /tmp",
    Env: map[string]string{
        "API_KEY": "secret",
    },
})
```

### HTTP Transport

Connects to a remote MCP server via HTTP POST:

```go
adapter, err := mcp.NewAdapter(mcp.ServerConfig{
    Name: "remote-tools",
    Type: "http",
    URL:  "http://localhost:8060/mcp",
    Headers: map[string]string{
        "Authorization": "Bearer token",
    },
    Timeout: 30 * time.Second,
})
```

### SSE Transport

Connects via Server-Sent Events for streaming:

```go
adapter, err := mcp.NewAdapter(mcp.ServerConfig{
    Name: "streaming-tools",
    Type: "sse",
    URL:  "http://localhost:8060/sse",
    Headers: map[string]string{
        "Authorization": "Bearer token",
    },
})
```

## ServerConfig

```go
type ServerConfig struct {
    Name          string            // unique adapter name (required)
    Type          string            // "stdio" | "http" | "sse"
    Command       string            // stdio: command to spawn
    URL           string            // http/sse: server URL
    Timeout       time.Duration     // request timeout (default: 30s)
    Env           map[string]string // stdio: environment variables
    Headers       map[string]string // http/sse: custom headers
    Disabled      bool              // disable this adapter
    DisabledTools []string          // tools to exclude from listing
}
```

## MCPAdapter

The adapter implements `tool.Executor` and handles:

- **Tool discovery** — `RefreshTools()` calls `tools/list` and caches results
- **Tool execution** — `ExecuteTool()` calls `tools/call` with JSON arguments
- **Tool filtering** — `ListTools()` excludes tools in `DisabledTools`

```go
// Connect and discover tools
err := adapter.Connect(ctx)
tools := adapter.ListTools()

// Execute a tool
result, err := adapter.ExecuteTool(ctx, domain.ToolCall{
    ID:   "call-1",
    Type: "function",
    Function: domain.FunctionCall{
        Name:      "read_file",
        Arguments: `{"path":"/tmp/test.txt"}`,
    },
})
```

## MCPRegistry

Manages multiple MCP adapters and routes tool calls to the correct server:

```go
registry := mcp.NewMCPRegistry()

// Add adapters
registry.AddAdapter("filesystem", fsAdapter)
registry.AddAdapter("database", dbAdapter)

// List all tools across all adapters
allTools := registry.ListAllTools()

// Execute a tool (automatically routes to correct adapter)
result, err := registry.ExecuteTool(ctx, call)

// Refresh all adapters
registry.RefreshAll(ctx)

// Disconnect all
registry.DisconnectAll()
```

### Routing

The registry builds a `nameToAdapter` index mapping tool names to their adapter. When `ExecuteTool` is called, it looks up the adapter by tool name and delegates. Unknown tools return an error result.

## Configuration

### YAML

```yaml
mcp:
  servers:
    - name: filesystem
      type: stdio
      command: "npx -y @modelcontextprotocol/server-filesystem /workspace"
      env:
        NODE_ENV: production

    - name: database
      type: http
      url: "http://localhost:3001/mcp"
      headers:
        Authorization: "Bearer ${MCP_DB_TOKEN}"
      timeout: 15s

    - name: remote-tools
      type: sse
      url: "https://tools.example.com/sse"
      disabled_tools:
        - dangerous_operation
```

### Functional Options

```go
adapter, err := mcp.NewAdapter(mcp.ServerConfig{
    Name:          "my-server",
    Type:          "stdio",
    Command:       "my-mcp-server",
    Timeout:       60 * time.Second,
    DisabledTools: []string{"admin_tool", "debug_tool"},
})
```

## JSON-RPC Protocol

All transports use JSON-RPC 2.0 with these methods:

| Method | Direction | Description |
|--------|-----------|-------------|
| `initialize` | Client → Server | Handshake with protocol version |
| `notifications/initialized` | Client → Server | Confirm initialization |
| `tools/list` | Client → Server | Discover available tools |
| `tools/call` | Client → Server | Execute a tool with arguments |

### Request Format

```json
{
  "jsonrpc": "2.0",
  "id": 1,
  "method": "tools/call",
  "params": {
    "name": "read_file",
    "arguments": {"path": "/tmp/test.txt"}
  }
}
```

### Response Format

```json
{
  "jsonrpc": "2.0",
  "id": 1,
  "result": {
    "content": [{"type": "text", "text": "file contents..."}]
  }
}
```

## Registering Custom Tools

Tools declared in Domain Packs can reference MCP servers:

```yaml
# tools/web_search.yaml
name: web_search
description: Search the web
type: mcp
mcp:
  server: search-server
  method: search
  params:
    query: "${input.query}"
    limit: 10
```

The pack's tool definition is converted to `domain.ToolDefinition` via `ToolToDefinition()`, and the MCP registry routes execution to the correct adapter.

## Key Types

| Type | Description |
|------|-------------|
| `MCPAdapter` | Wraps a single MCP server connection |
| `MCPRegistry` | Routes tool calls across multiple adapters |
| `ServerConfig` | Configuration for an MCP server connection |
| `mcpTransport` | Internal interface for stdio/http/sse transports |
