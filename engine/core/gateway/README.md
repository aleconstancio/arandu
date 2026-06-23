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

### Repository Interfaces (ISP Split)

`GatewayRepository` is a composite of 7 focused interfaces. Consumers implement only what they need:

- `MemoryRepository` — capsule storage and search
- `MessageRepository` — message CRUD per channel
- `StateRepository` — per-channel gateway state
- `ConfigRepository` — key-value configuration
- `BudgetRepository` — LLM cost/budget logging
- `TurnRepository` — pending turn backlog
- `ProfileRepository` — participant profiles

### LLM & Platform

- `LLMClient` — single method `Complete(ctx, messages, stop, opts)` 
- `Messenger` — sends platform-agnostic messages
- `SendReply` — sends a reply to a specific message
- `ProfileSyncer` — syncs bot profile on the platform
- `TypingIndicator` — shows typing status
- `ReactionProvider` — manages message reactions

### Tool System

- `Tool` — callable function for LLM invocation
- `FuncTool[T]` — generic type-safe tool from a Go function
- `DefaultToolRegistry` — manages available tools
- `ToolExecutor` — executes tool calls in the LLM loop
