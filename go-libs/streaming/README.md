# streaming — SSE Streaming Abstraction

Package `streaming` (github.com/aleconstancio/thoth/go-libs/streaming) provides
Server-Sent Events primitives for streaming LLM responses and agent pipeline
stage progress to HTTP clients.

## Key Types

| Type | Purpose |
|---|---|
| `Event` | SSE event with typed payload (chunk, stage, error, done) |
| `ChunkEvent` | Delta content from a streaming LLM response |
| `StageEvent` | Agent pipeline stage progress report |
| `ErrorEvent` | Error code and message for clients |
| `ReconnectionHandler` | Bounded event history for SSE reconnection gap detection |

## Usage

```go
import (
    "github.com/aleconstancio/thoth/go-libs/streaming"
    "github.com/aleconstancio/thoth/go-libs/llmiface"
)

// Stream LLM chunks directly to an HTTP response
func handler(w http.ResponseWriter, r *http.Request) {
    chunks, _ := llmClient.CompleteStream(ctx, messages, nil, opts)
    streaming.StreamToSSE(ctx, chunks, w)
}

// Reconnection support
rh := streaming.NewReconnectionHandler(256)
rh.Push(event)       // track each emitted event
events, gap := rh.Since(lastEventID) // replay missed events
if gap {
    // client missed too many events, full reconnect needed
}
```

## Package Path

```
github.com/aleconstancio/thoth/go-libs/streaming
```
