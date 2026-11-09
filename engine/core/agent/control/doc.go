// Package control defines the bounded self-management tools an Arandu agent may
// call: list_runs, start_run, follow_up_run, cancel_run, schedule_routine,
// list_routines, inspect_usage and read_project_knowledge.
//
// The tools are intentionally narrow. They cannot approve, sign or file
// documents, delete runs, execute shell commands, fetch arbitrary URLs or
// bypass policy. There is no delete operation in the contract: canceling a run
// preserves its record and event history.
//
// Tenant scope comes from the execution context (WithTenant), never from model
// supplied tool arguments. Every mutating tool requires an Authorizer and an
// Auditor; a missing hook fails closed. Read-only tools are authorized when an
// Authorizer is configured. Every call that reaches a hook is audited.
//
// The package performs no network I/O. Runs, routines, usage and knowledge are
// reached through injected interfaces so the host owns persistence, transports
// and credentials. Starting a run records intent through RunStore; actual
// execution remains with the host service or worker and its own policy.
package control
