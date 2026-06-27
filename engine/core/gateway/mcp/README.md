# mcp — Model Context Protocol Adapter

Package `mcp` implements the MCP adapter for Talos's gateway, supporting stdio, HTTP, and SSE transports.

## Key Types

- `MCPAdapter` — Connects to MCP servers and executes tools
- `MCPRegistry` — Manages multiple MCP adapters
- `ServerConfig` — MCP server configuration

## Quick Usage

```go
import "github.com/aleconstancio/talos/engine/core/gateway/mcp"

adapter, err := mcp.NewMCPAdapter(mcp.ServerConfig{
    Name:    "playwright",
    Type:    "stdio",
    Command: "npx @anthropic-ai/mcp-playwright",
})

adapter.Connect(ctx)
tools := adapter.ListTools()

result, err := adapter.ExecuteTool(ctx, domain.ToolCall{
    Function: domain.FunctionCall{
        Name:      "navigate",
        Arguments: `{"url": "https://example.com"}`,
    },
})
```

## Features

- Multiple transport types (stdio, HTTP, SSE)
- Tool discovery and execution
- Disabled tools filtering
- Automatic reconnection
