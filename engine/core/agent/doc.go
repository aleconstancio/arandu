// Package agent provides a 7-stage pipeline orchestrator for LLM-powered agents with routing, retry, checkpointing, and debate.
//
// Architectural Boundaries:
// The package orchestrates stages (ingest -> classify -> retrieve -> persona -> gate -> generate -> validate).
// Subcomponents are organized into sub-packages for modularization:
//   - acp: Agent Communication Protocol handlers
//   - debate: Multi-agent debate and consensus protocols
//   - streaming: Token streaming and chunk handling
//   - tools: Tool execution and gateway adapters
//   - orchestrate: Pipeline step orchestration and routing
package agent
