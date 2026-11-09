package policy

import "context"

// AuditSink records every final permission decision. Products adapt it to
// their own audit store; this package deliberately does not depend on HIVE or
// any product audit implementation.
//
// Gate ignores Record errors so audit delivery can never change the
// authorization outcome. Sinks own their retry and logging policy.
type AuditSink interface {
	Record(ctx context.Context, scope Scope, req Request, decision Decision) error
}

// AuditFunc adapts a function to AuditSink.
type AuditFunc func(ctx context.Context, scope Scope, req Request, decision Decision) error

// Record calls f. A nil f discards the decision.
func (f AuditFunc) Record(ctx context.Context, scope Scope, req Request, decision Decision) error {
	if f == nil {
		return nil
	}
	return f(ctx, scope, req, decision)
}
