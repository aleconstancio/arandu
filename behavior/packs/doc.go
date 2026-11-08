// Package packs implements a versioned prompt-pack registry.
//
// A pack groups prompts under a single identifier and version. Packs and
// prompt-level overrides are registered at a scope, and resolution follows a
// fixed precedence: workspace, then tenant, then global, then builtin.
//
// The package is pure in-memory data management. It performs no network or
// LLM calls, and structured output schemas are stored as references only;
// they are never parsed or executed here.
package packs
