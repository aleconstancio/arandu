# gemini - Google Gemini LLM Client

Package `gemini` implements `llmiface.LLMClient` for Google Gemini's native API.

## Key Types

- `Client` - Gemini API client with retry logic

## Quick Usage

```go
import "github.com/aleconstancio/thoth/go-libs/llm/gemini"

client, err := gemini.NewClient(llmiface.ProviderConfig{
    APIKey: os.Getenv("GEMINI_API_KEY"),
})

// Synchronous completion
completion, err := client.Complete(ctx, messages, nil, llmiface.RequestOptions{
    Model: "gemini-2.0-flash",
})

// Streaming
ch, err := client.CompleteStream(ctx, messages, nil, opts)
for chunk := range ch {
    fmt.Print(chunk.Delta)
}
```

## Features

- Native Gemini API translation
- Streaming via SSE
- Automatic retry with exponential backoff
- Safety settings configuration
