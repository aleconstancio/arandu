# openrouter - OpenRouter LLM Client

Package `openrouter` implements `llmiface.LLMClient` for OpenRouter's OpenAI-compatible API.

## Key Types

- `Client` - OpenRouter API client

## Quick Usage

```go
import "github.com/aleconstancio/thoth/go-libs/llm/openrouter"

client, err := openrouter.NewClient(llmiface.ProviderConfig{
    APIKey: os.Getenv("OPENROUTER_API_KEY"),
})

// Completion
completion, err := client.Complete(ctx, messages, nil, llmiface.RequestOptions{
    Model: "anthropic/claude-3.5-sonnet",
})

// Streaming
ch, err := client.CompleteStream(ctx, messages, nil, opts)
for chunk := range ch {
    fmt.Print(chunk.Delta)
}
```

## Features

- OpenAI-compatible API format
- Tool calling support
- SSE streaming
- Custom HTTP headers for attribution
