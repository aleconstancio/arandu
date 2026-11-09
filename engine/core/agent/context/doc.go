// Package context accounts for context-window usage, token budgets and
// compaction policy inside an Arandu run.
//
// The package is deliberately in-memory and declarative. It performs no
// network I/O, tokenizes nothing and never compacts content itself. A provider
// adapter implements UsageSource to report cumulative run usage; the Accountant
// combines that report with a Segment-derived Breakdown and a stable
// ContextHash that a caller can record in a checkpoint or artifact revision.
//
// Budget warnings are advisory. StatusStop means the caller must stop issuing
// model calls for the run until usage is reduced or the budget is raised.
// CompactionPolicy describes when and how to compact but leaves execution to
// the caller; the Accountant only reports a CompactionDecision.
package context
