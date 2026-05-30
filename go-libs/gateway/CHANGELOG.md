# Changelog — go-libs/gateway

## v0.1.0 (2026-05-30)

### Added
- `Gateway` struct — structured LLM execution with JSON schema
- `GateResponse`, `ReplyResponse`, `ReplyInternalMonologue` types
- `ParseGateResponse()`, `ParseReplyResponse()` parsers
- `LLMClient` interface — provider-agnostic LLM completion
- `Messenger` interface — platform-agnostic message sending
- `GatewayRepository` interface — persistence abstraction
- `Message`, `MemoryCapsule`, `GatewayState`, `MemberProfile` shared types
- `ToolCall`, `ToolDefinition` — tool-calling support
