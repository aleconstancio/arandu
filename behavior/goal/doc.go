// Package goal defines bounded goal loops for durable agent runs.
//
// A goal carries one objective for one run. The engine asks an injected
// Auditor whether the goal should continue, is done or is blocked, and applies
// deterministic Gates and stop rules before changing state. The auditor only
// runs after a quiet window, so a busy run is never judged mid-step.
//
// Engine state is kept server-side and keyed by tenant and run. A caller
// disconnect cannot cancel an audit, and one run can have at most one goal. The
// package contains no LLM, provider or network code; hosts inject the auditor
// and any deterministic gates.
package goal
