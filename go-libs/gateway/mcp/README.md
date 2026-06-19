# mcp - Model Context Protocol Adapter

Package `mcp` implements the MCP adapter for Thoth's gateway, supporting stdio, HTTP, and SSE transports.

## Key Types

- `MCPAdapter` - Connects to MCP servers and executes tools
- `ServerConfig` - MCP server configuration

## Quick Usage

```go
import "github.com/aleconstancio/thoth/go-libs/gateway/mcp"

adapter, err := mcp.NewMCPAdapter(mcp.ServerConfig{
    Name:    "playwright",
    Type:    "stdio",
    Command: "npx @anthropic-ai/mcp-playwright",
})

// Connect and list tools
adapter.Connect(ctx)
tools := adapter.ListTools()

// Execute tool
result, err := adapter.ExecuteTool(ctx, llmiface.ToolCall{
    Function: llmiface.FunctionCall{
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
