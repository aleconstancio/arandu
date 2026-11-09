// Package variants models fanout groups, structured variant comparison and
// human-selected fusion.
//
// A variant group fans one piece of work out into independent durable runs.
// Each variant references the run that produced it together with the model and
// prompt metadata used for that run. Variants are bookkeeping records: the
// package neither starts nor cancels runs, so a host must create and cancel the
// underlying runs itself.
//
// Comparison is descriptive only. It reports status, model, prompt, cost and
// output-reference differences against the first variant; it never chooses a
// winner or writes a merged artifact. Fusion records a new multi-parent result
// with a snapshot of every parent's provenance. Output references are stored as
// pointers to artifacts and revisions, never as merged code or content.
//
// The package performs no network, LLM or provider calls. MemoryStore is an
// in-process, tenant- and workspace-scoped implementation of Store.
package variants
