# Getting Started with Talos

Talos is a Go framework for building LLM-powered agents. It provides an HTTP server, tool system, session management, and MCP integration out of the box.

## Installation

```bash
go get github.com/aleconstancio/talos
```

## Quick Start

```go
package main

import (
	"context"
	"log"
	"os"

	"github.com/aleconstancio/talos"
)

func main() {
	s := talos.NewServer(
		talos.WithOpenRouter(os.Getenv("OPENROUTER_API_KEY")),
		talos.WithDefaults(),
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

Create `talos.yaml`:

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
cfg, err := talos.Load("talos.yaml")
s := talos.NewServer(
    talos.WithPort(cfg.Port),
    talos.WithModel(cfg.DefaultModel),
    talos.WithProvider("openrouter", cfg.Providers["openrouter"]),
    talos.WithDefaults(),
)
```

### Environment variables

| Variable | Description | Default |
|----------|-------------|---------|
| `TALOS_PORT` | HTTP listen port | `8081` |
| `TALOS_MODEL` | Default LLM model | `openai/gpt-4o` |
| `TALOS_DEFAULT_PROVIDER` | Default provider name | `openrouter` |
| `TALOS_DATABASE_URL` | PostgreSQL connection string | — |
| `TALOS_JWT_SECRET` | JWT signing secret | — |
| `TALOS_DEBUG` | Enable debug logging (`true` or `1`) | `false` |

### Options

Configure via functional options:

```go
s := talos.NewServer(
    talos.WithPort(9090),
    talos.WithModel("openai/gpt-4o"),
    talos.WithOpenRouter(apiKey),
    talos.WithGemini(apiKey),
    talos.WithPack("./my-pack"),
    talos.WithDebug(),
    talos.WithSessionMaxTurns(50),
    talos.WithSessionMaxAge(24 * time.Hour),
    talos.WithMCP("weather", talos.MCPConfig{
        Type:    "stdio",
        Command: "go",
        Args:    []string{"run", "./examples/mcp-server"},
    }),
)
```

## Running the Agent

### As an HTTP server

```go
s := talos.NewServer(
    talos.WithOpenRouter(os.Getenv("OPENROUTER_API_KEY")),
    talos.WithDefaults(),
)
s.Run(context.Background())
```

### As a Go library

```go
s := talos.NewServer(
    talos.WithOpenRouter(os.Getenv("OPENROUTER_API_KEY")),
    talos.WithDefaults(),
)

resp, err := s.Chat(context.Background(), talos.ChatRequest{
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
    "github.com/aleconstancio/talos/core/gateway"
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

Domain Packs bundle personas, tools, blueprints, and prompts as declarative YAML + Markdown files. This lets you deploy a Talos agent for a specific vertical without writing Go code.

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
s := talos.NewServer(
    talos.WithOpenRouter(os.Getenv("OPENROUTER_API_KEY")),
    talos.WithPack("./my-pack"),
    talos.WithDefaults(),
)
```

## MCP Integration

MCP (Model Context Protocol) lets agents call external tools over stdio or HTTP.

### Configure an MCP server

```go
s := talos.NewServer(
    talos.WithOpenRouter(os.Getenv("OPENROUTER_API_KEY")),
    talos.WithMCP("filesystem", talos.MCPConfig{
        Type:    "stdio",
        Command: "npx",
        Args:    []string{"-y", "@modelcontextprotocol/server-filesystem", "/tmp"},
    }),
    talos.WithMCP("github", talos.MCPConfig{
        Type: "http",
        URL:  "https://api.githubcopilot.com/mcp/",
        Headers: map[string]string{
            "Authorization": "Bearer " + os.Getenv("GITHUB_TOKEN"),
        },
    }),
    talos.WithDefaults(),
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
