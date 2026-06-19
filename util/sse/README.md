# sse - Server-Sent Events Broker

Package `sse` provides a multi-tenant SSE broker with history replay and heartbeats.

## Key Types

- `SSEBroker` - Manages client subscriptions and event broadcasting
- `Event` - Single SSE event with ID, type, and data

## Quick Usage

```go
import "github.com/aleconstancio/thoth/go-libs/util/sse"

broker := sse.NewSSEBroker(
    sse.WithHistoryLimit(500),
    sse.WithHeartbeat(25*time.Second),
)

// Subscribe (with replay)
ch, done, replayed, gap, err := broker.Subscribe(tenantID, lastEventID)

// Broadcast
event := broker.Broadcast(tenantID, "message", payload)

// Unsubscribe
broker.Unsubscribe(tenantID, ch)
```

## Features

- Multi-tenant subscription management
- History replay on reconnection
- Configurable heartbeats and client limits
- Non-blocking broadcast with stale client cleanup
