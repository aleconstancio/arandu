# worker - Event-Driven Worker Pattern

Package `worker` provides production-grade event-driven orchestration for agent workloads.

## Key Types

- `Worker` - Processes events from a channel using router/handlers
- `EventHandler` - Processes an event and returns a result
- `Router` - Classifies events and routes to handlers
- `BackgroundWorker` - Runs on a schedule

## Quick Usage

```go
import "github.com/aleconstancio/thoth/go-libs/worker"

// Create worker
events := make(chan worker.Event)
w := worker.NewWorker(events, router,
    worker.WithTimeout(90*time.Second),
    worker.WithMetrics(metrics),
)

// Register handlers
w.Register("chat", &chatHandler{})
w.Register("tool_call", &toolHandler{})

// Run (blocks until context cancelled)
go w.Run(ctx)
```

## Features

- Event classification and routing
- Per-event timeout handling
- Backlog retry for failed events
- Background worker for scheduled tasks
- Metrics collection interface
