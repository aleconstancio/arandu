# video - Video Generation Client

Package `video` provides an HTTP client for video generation APIs with progress streaming.

## Key Types

- `Client` - HTTP client for video API
- `VideoRequest` - Video generation request
- `VideoResponse` - Video generation result
- `ProgressEvent` - SSE progress update

## Quick Usage

```go
import "github.com/aleconstancio/arandu/extensions/video"

client := video.NewClient("https://api.example.com", "api-key")

// Create video task
resp, err := client.CreateTask(ctx, video.VideoRequest{
    Prompt: "A sunset over mountains",
})

// Wait for completion
result, err := client.WaitForCompletion(ctx, resp.TaskID, 5*time.Minute)

// Or stream progress
ch, _ := client.StreamProgress(ctx, resp.TaskID)
for event := range ch {
    fmt.Printf("Progress: %d%%\n", event.Percent)
}
```

## Features

- Async task creation and polling
- SSE progress streaming
- Configurable timeouts
- Error handling with status codes
