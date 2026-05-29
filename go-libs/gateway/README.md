# gateway — Cognitive Engine Interfaces

Package `gateway` defines the interfaces and core types for LLM-driven
cognitive agent operations: structured completions, memory capsules,
message persistence, and persona resolution.

## When to use

Import this package when you need to:

1. Execute structured LLM calls with JSON schema enforcement
2. Define a `GatewayRepository` for memory/message/state persistence
3. Implement a `Messenger` for platform-specific output delivery

## Interfaces

- `LLMClient` — single method `Complete(ctx, messages, stop, opts)` 
- `GatewayRepository` — 15 methods for memory, messages, state, config
- `Messenger` — 5 methods for platform output
- `Broadcaster` — event broadcasting
