// Package orchestrate provides multi-agent orchestration patterns.
//
// It supports four patterns:
//   - Swarm: N agents process the same input, results merged
//   - Supervisor: Central agent delegates to specialists
//   - Chain: Sequential A → B → C pipeline
//   - Fan-Out: Parallel branches with configurable merge
package orchestrate
