# session — Session Management

Package `session` (github.com/aleconstancio/arandu/behavior/session) manages
multi-turn conversation sessions scoped to tenants, with automatic turn trimming.

## Key Types

| Type | Purpose |
|---|---|
| `Store` | Interface: create, get, append turns, list, delete, cleanup expired sessions |
| `Session` | Conversation session with ID, tenant, turns, and timestamps |
| `Turn` | Single input/output exchange with optional metadata |
| `InMemoryStore` | Thread-safe map-backed store (dev/testing) |
| `PostgresStore` | PostgreSQL-backed store with schema migration and turn limits |

## Usage

```go
import "github.com/aleconstancio/arandu/behavior/session"

// In-memory store (max 50 turns per session)
store := session.NewInMemoryStore(50)

// Or PostgreSQL store
store := &session.PostgresStore{DB: db, MaxTurns: 50}
store.EnsureSchema(ctx)

// Create a session
sesh, _ := store.Create(ctx, "tenant-acme")

// Append a turn
store.AppendTurn(ctx, sesh.ID, session.Turn{
    ID:        "turn-1",
    Input:     "Hello",
    Output:    "Hi there!",
    CreatedAt: time.Now(),
})

// Cleanup old sessions
removed, _ := store.CleanupExpired(ctx, 30*24*time.Hour)
```

## Package Path

```
github.com/aleconstancio/arandu/behavior/session
```
