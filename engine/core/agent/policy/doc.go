// Package policy defines allow, ask and deny rules for agent actions and a
// deterministic permission gate.
//
// Statements are evaluated with deny > ask > allow precedence. A deny is
// terminal: no classifier, host grant or agent override can relax it. A
// classifier may confirm allow or tighten it to ask, but it cannot deny.
// Classifier errors, timeouts and invalid verdicts fall back to ask. A gate
// with no rules also asks, so an unconfigured gate fails closed.
//
// Every final decision is reported to an optional AuditSink. Per-run and
// per-session persistence belongs to the host through Hook; this package stores
// no permission state and has no dependency on HIVE or product policy.
//
// The legacy Service and InMemoryService APIs remain available. Evaluate keeps
// last-match-wins semantics; InMemoryService also implements RequestEvaluator,
// which Gate uses for full tool/action/resource matching and precedence.
package policy
