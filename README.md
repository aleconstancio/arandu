# Arandu

> The Go framework for building production-ready AI agents.

[![Go 1.26+](https://img.shields.io/badge/Go-1.26+-00ADD8?style=flat&logo=go)](https://go.dev)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

Arandu is a batteries-included Go framework for building, deploying, and scaling AI agents. It provides a 7-stage pipeline architecture, context engineering, memory systems, tool integration, and MCP support.

## Documentation

- **[Agent Index Router](docs/index.md)** (`docs/index.md`)
- **[Technical Specifications](docs/specs/)**:
  - [Architecture](docs/specs/architecture.md)
  - [Backend & Pipeline](docs/specs/backend.md)
  - [Memory System](docs/specs/memory.md)
  - [MCP Protocol](docs/specs/mcp.md)
  - [Tool Packs](docs/specs/packs.md)
  - [Testing](docs/specs/testing.md)
  - [OpenAPI Schema](docs/specs/openapi.yaml)
- **[State Ledger](docs/internal/STATE.md)** (`docs/internal/STATE.md`)

## Quick Start

```bash
go get github.com/urupedev/arandu/v2/arandu
```

## Verification

```bash
task verify
```
