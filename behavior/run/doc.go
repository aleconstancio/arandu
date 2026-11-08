// Package run defines durable, tenant-scoped agent runs.
//
// A run is the unit of execution that survives worker restarts. The package
// owns the run state machine, an append-only event log with monotonic sequence
// numbers, checkpoints and worker leases. It is intentionally free of LLM,
// provider and product dependencies so any host can embed it and inject its own
// store implementation.
package run
