# Getting Started with Thoth

Thoth is a Go framework for building LLM-powered agents. It provides an HTTP server, tool system, session management, and MCP integration out of the box.

## Installation

```bash
go get github.com/aleconstancio/thoth
```

## Quick Start

```go
package main

import (
	"context"
	"log"
	"os"

	"github.com/aleconstancio/thoth"
)

func main() {
	s := thoth.NewServer(
		thoth.WithOpenRouter(os.Getenv("OPENROUTER_API_KEY")),
		thoth.WithDefaults(),
	)
	if err := s.Run(context.Background()); err != nil {
		log.Fatal(err)
	}
}
```

Run it:

```bash
export OPENROUTER_API_KEY=sk-or-v1-your-key
go run .
```

The server starts on `http://localhost:8081`. Send a message:

```bash
curl -X POST http://localhost:8081/api/v1/agent/chat \
  -H "Content-Type: application/json" \
  -d '{"message": "Hello!"}'
```

## Configuration

### YAML config file

Create `thoth.yaml`:

```yaml
port: 8081
default_model: openai/gpt-4o
default_provider: openrouter
providers:
  openrouter:
    type: openai-compat
    base_url: https://openrouter.ai/api/v1
    api_key: $OPENROUTER_API_KEY
```

Load it in code:

```go
cfg, err := thoth.Load("thoth.yaml")
s := thoth.NewServer(
    thoth.WithPort(cfg.Port),
    thoth.WithModel(cfg.DefaultModel),
    thoth.WithProvider("openrouter", cfg.Providers["openrouter"]),
    thoth.WithDefaults(),
)
```

### Environment variables

| Variable | Description | Default |
|----------|-------------|---------|
| `THOTH_PORT` | HTTP listen port | `8081` |
| `THOTH_MODEL` | Default LLM model | `openai/gpt-4o` |
| `THOTH_DEFAULT_PROVIDER` | Default provider name | `openrouter` |
| `THOTH_DATABASE_URL` | PostgreSQL connection string | — |
| `THOTH_JWT_SECRET` | JWT signing secret | — |
| `THOTH_DEBUG` | Enable debug logging (`true` or `1`) | `false` |

### Options

Configure via functional options:

```go
s := thoth.NewServer(
    thoth.WithPort(9090),
    thoth.WithModel("openai/gpt-4o"),
    thoth.WithOpenRouter(apiKey),
    thoth.WithGemini(apiKey),
    thoth.WithPack("./my-pack"),
    thoth.WithDebug(),
    thoth.WithSessionMaxTurns(50),
    thoth.WithSessionMaxAge(24 * time.Hour),
    thoth.WithMCP("weather", thoth.MCPConfig{
        Type:    "stdio",
        Command: "go",
        Args:    []string{"run", "./examples/mcp-server"},
    }),
)
```

## Running the Agent

### As an HTTP server

```go
s := thoth.NewServer(
    thoth.WithOpenRouter(os.Getenv("OPENROUTER_API_KEY")),
    thoth.WithDefaults(),
)
s.Run(context.Background())
```

### As a Go library

```go
s := thoth.NewServer(
    thoth.WithOpenRouter(os.Getenv("OPENROUTER_API_KEY")),
    thoth.WithDefaults(),
)

resp, err := s.Chat(context.Background(), thoth.ChatRequest{
    Message: "What is 2+2?",
})
fmt.Println(resp.Reply)
```

### Streaming

```go
events, err := s.Stream(context.Background(), "", "Tell me a joke")
for event := range events {
    switch event.Type {
    case "chunk":
        fmt.Print(event.Content)
    case "done":
        fmt.Println("\n--- complete ---")
    case "error":
        log.Fatal(event.Content)
    }
}
```

## Adding Tools

Use `gateway.FuncTool` to create type-safe tools with auto-generated JSON Schema:

```go
import (
    "github.com/aleconstancio/thoth/core/gateway"
)

type CalcInput struct {
    Expression string `json:"expression" description:"Math expression to evaluate"`
}

calcTool := gateway.NewFuncTool[CalcInput](
    "calculator",
    "Evaluate a math expression",
    func(ctx context.Context, input CalcInput) (any, error) {
        // evaluate input.Expression
        return map[string]any{"result": 42}, nil
    },
)

registry := gateway.NewToolRegistry(slog.Default())
registry.Register(calcTool)
```

The `description` struct tag becomes the tool parameter description in the JSON Schema. Fields without `omitempty` are required.

## Domain Packs

Domain Packs bundle personas, tools, blueprints, and prompts as declarative YAML + Markdown files. This lets you deploy a Thoth agent for a specific vertical without writing Go code.

### Structure

```
my-pack/
  pack.yaml          # Manifest
  personas/
    default.yaml     # Core identity + style overlays
  tools/
    lookup.yaml      # Tool declarations (built-in or MCP)
  blueprints/
    main.yaml        # Context assembly blueprint
  prompts/
    system.md        # System prompt template
```

### pack.yaml

```yaml
id: customer-support
version: "1.0"
domain: customer-support
description: Customer support agent
maintainer: team@example.com
personas:
  - file: personas/default.yaml
    default: true
tools:
  - file: tools/lookup.yaml
blueprints:
  - file: blueprints/main.yaml
prompts:
  - file: prompts/system.md
```

### Loading a pack

```go
s := thoth.NewServer(
    thoth.WithOpenRouter(os.Getenv("OPENROUTER_API_KEY")),
    thoth.WithPack("./my-pack"),
    thoth.WithDefaults(),
)
```

## MCP Integration

MCP (Model Context Protocol) lets agents call external tools over stdio or HTTP.

### Configure an MCP server

```go
s := thoth.NewServer(
    thoth.WithOpenRouter(os.Getenv("OPENROUTER_API_KEY")),
    thoth.WithMCP("filesystem", thoth.MCPConfig{
        Type:    "stdio",
        Command: "npx",
        Args:    []string{"-y", "@modelcontextprotocol/server-filesystem", "/tmp"},
    }),
    thoth.WithMCP("github", thoth.MCPConfig{
        Type: "http",
        URL:  "https://api.githubcopilot.com/mcp/",
        Headers: map[string]string{
            "Authorization": "Bearer " + os.Getenv("GITHUB_TOKEN"),
        },
    }),
    thoth.WithDefaults(),
)
```

### Build your own MCP server

```go
registry := gateway.NewToolRegistry(slog.Default())
registry.Register(gateway.NewFuncTool[MyInput](
    "my_tool",
    "Does something useful",
    myHandler,
))

server := gateway.NewMCPServer(registry)
server.ServeStdio(ctx)  // reads from stdin, writes to stdout
```

## Next Steps

- See the `examples/` directory for complete working examples
- Read the [architecture docs](architecture.md) for the full pipeline design
- Check the [starter template](../templates/starter/) for a production-ready scaffold
