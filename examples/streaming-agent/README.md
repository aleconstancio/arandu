# Streaming Agent

Demonstrates the `Server.Stream()` API for receiving LLM responses as a channel of events.

## Running

```bash
export OPENROUTER_API_KEY=sk-or-v1-your-key
go run .
```

## How it works

`Stream()` returns a `<-chan StreamEvent` that emits:

- `chunk` — incremental text from the LLM
- `done` — stream finished, content is the session ID
- `error` — something went wrong

```go
events, err := s.Stream(ctx, sessionID, "Your message")
for event := range events {
    fmt.Print(event.Content)
}
```

You can pass an empty session ID to start a new conversation.
