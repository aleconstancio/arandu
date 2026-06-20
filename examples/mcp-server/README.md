# MCP Server

Exposes Thoth tools over the Model Context Protocol (MCP) via stdio.

## Running

```bash
go run .
```

The server reads JSON-RPC requests from stdin and writes responses to stdout.

## Tools

| Name | Description |
|------|-------------|
| `get_weather` | Get current weather for a city |
| `get_forecast` | Get multi-day weather forecast |

## Usage with an MCP client

Configure this server in your MCP client (e.g. `thoth-agentd.json`):

```json
{
  "mcp": {
    "weather": {
      "type": "stdio",
      "command": "go",
      "args": ["run", "./examples/mcp-server"],
      "timeout": 30
    }
  }
}
```

Or test manually by sending JSON-RPC to stdin:

```bash
echo '{"jsonrpc":"2.0","id":1,"method":"tools/list"}' | go run .
```
