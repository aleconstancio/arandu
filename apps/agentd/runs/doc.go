// Package runs exposes the durable run Runtime API over HTTP and SSE.
//
// It is a thin transport over behavior/run: the store owns lifecycle rules,
// idempotency and event sequencing, while this package adds request validation,
// tenant scoping from the authenticated context, error envelopes and streaming.
//
// Execution is injected through Runner. The default service has no runner, so
// runs stay queued until a worker or embedding application claims them; tests
// use RunnerFunc or a fake runner and never call a real provider.
package runs
