# llmiface - LLM Provider Interfaces

Package `llmiface` defines platform-agnostic interfaces for LLM interactions and a provider registry.

## Key Types

- `LLMClient` - Interface for LLM completion providers
- `Message` - Platform-agnostic chat message
- `ToolDefinition` - Tool available to the LLM
- `ProviderConfig` - Configuration for LLM providers

## Quick Usage

```go
import "github.com/aleconstancio/arandu/providers/llmiface"

// Register providers
llmiface.RegisterProvider("gemini", gemini.NewClient)
llmiface.RegisterProvider("openrouter", openrouter.NewClient)

// Create client
client, err := llmiface.NewProvider(llmiface.ProviderConfig{
    Type:  "gemini",
    APIKey: os.Getenv("GEMINI_API_KEY"),
})

// Use client
completion, err := client.Complete(ctx, messages, nil, opts)
```

## Features

- Provider-agnostic LLM interface
- Streaming support via channels
- Tool calling with function definitions
- Provider factory registry
