package policy

import "context"

// Hook is the host-owned persistence boundary for per-run or per-session
// permission state. Arandu never stores grants itself: the host decides what to
// persist, how long it lives and which run or session a Scope identifies.
//
// Load is consulted before the classifier. A stored allow is an explicit host
// grant and resolves ask; a stored ask keeps the request pending. A rule deny
// is still terminal and is never passed to Load. A Load error fails closed to
// ask. Save receives the final decision, including deny and fallback outcomes;
// Gate ignores Save errors so persistence can never change the returned
// decision.
//
// Implementations must be safe for concurrent use.
type Hook interface {
	Load(ctx context.Context, scope Scope, req Request) (decision Decision, ok bool, err error)
	Save(ctx context.Context, scope Scope, req Request, decision Decision) error
}
