# mcp — Model Context Protocol Adapter

Package `mcp` implements the MCP adapter for Talos's gateway, supporting stdio, HTTP, and SSE transports.

## Key Types

- `MCPAdapter` — Connects to MCP servers and executes tools
- `MCPRegistry` — Manages multiple MCP adapters
- `ServerConfig` — MCP server configuration

## Quick Usage

### Obscura (recommended)

Lightweight headless browser (~30MB memory, no Node.js required). Download from [releases](https://github.com/h4ckf0r0day/obscura/releases).

```go
import "github.com/aleconstancio/arandu/engine/core/gateway/mcp"

adapter, err := mcp.NewObscuraAdapter(mcp.ObscuraConfig{
    Stealth: true,
    Proxy:   "socks5://proxy:1080",
})
adapter.Connect(ctx)
tools := adapter.ListTools()
```

### Playwright (alternative)

Requires Node.js and Chromium.

```go
adapter, err := mcp.NewMCPAdapter(mcp.ServerConfig{
    Name:    "playwright",
    Type:    "stdio",
    Command: "npx @anthropic-ai/mcp-playwright",
})
adapter.Connect(ctx)
tools := adapter.ListTools()
```

## Features

- Multiple transport types (stdio, HTTP, SSE)
- Tool discovery and execution
- Disabled tools filtering
- Automatic reconnection
