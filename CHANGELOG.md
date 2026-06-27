# Changelog

All notable changes to Talos will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [1.0.0] - 2026-06-25

### Added

- **7-Stage Agent Pipeline** — Ingest → Classify → Retrieve → Persona → Gate → Generate → Validate
- **Context Engineering Engine (Maat)** — Budgeted assembly with deduplication, compliance gates, and Blueprint DSL
- **Memory System** — Episodic and semantic memory with consolidation, decay, and vector recall
- **LLM Provider Registry** — OpenRouter, Gemini, and extensible provider interface
- **MCP Support** — stdio, HTTP, and SSE transports for external tool integration
- **Learning Pipeline** — Background learning with stance events and persona adaptation
- **Domain Packs** — YAML-based agent configuration for verticals
- **Multi-Agent Orchestration** — Swarm-based orchestration with voting merge strategies
- **Compliance System** — PII anonymization and grounding validation
- **Content Classification** — 27-category classifier with tone analysis
- **Session Management** — In-memory and PostgreSQL session stores
- **Identity System** — Event-sourced participant identity
- **Persona System** — Style overlays and adaptive persona memory
- **HTTP Server** — REST API with JWT auth, RBAC, and SSE streaming
- **Go Library** — Direct `Chat()` and `Stream()` methods for in-process use
- **CLI Tools** — Main CLI and Pack CLI for agent management
- **Examples** — Simple agent, streaming agent, and MCP server examples
- **OpenAPI Specification** — Complete API documentation

### Changed

- Renamed `engine/classify` to `engine/intelligence` for package name consistency
- Renamed `engine/core/context` to `engine/core/prompt` for package name consistency
- Renamed `behavior/persona` to `behavior/persona` for package name consistency
- Extracted compliance interface to `engine/core/compliance/` to resolve core→extension dependency
- Extracted persona interface to `engine/core/persona/` to resolve core→behavior dependency
- Moved `util/vcr` to `engine/providers/internal/shared/vcr` for logical grouping
- Standardized API routes with `/v1/agents/{agent_id}/` prefix
- Unified version to Talos v1.0.0 (removed per-module versions)

### Removed

- Empty `util/middleware/` directory (all code in minos)
- Duplicate pack CLI code (consolidated to `extensions/packs/cli/`)
- Dead `api.ChatResponse` and `api.ToolCallResult` types
- Decorative `validate:"required"` tags without backing validation library
- Stale `util/errors` reference in AGENTS.md
- Stale `go.work` reference in AGENTS.md
- TypeScript anti-pattern in AGENTS.md (no TypeScript code)

### Fixed

- Documentation drift between README, architecture.md, and actual codebase
- Package name mismatches (directory name ≠ package name)
- Architectural boundary violations (core depending on extensions/behavior)
- Missing OpenAPI specification
- Inconsistent error responses across API endpoints

## [0.1.0] - 2026-05-30

### Added

- Initial release with core packages
- Agent pipeline with stage composition
- LLM providers (OpenRouter, Gemini)
- MCP adapter (stdio, HTTP, SSE)
- Memory system (episodic, semantic)
- Learning pipeline
- Compliance system
- Domain Pack loader
- Session management
- Identity system
- Persona system
