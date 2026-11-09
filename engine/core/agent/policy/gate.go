package policy

import (
	"context"
	"time"
)

// DefaultClassifierTimeout bounds one classifier call when no timeout is
// configured.
const DefaultClassifierTimeout = 4 * time.Second

// Gate evaluates agent permission requests against service rules, an optional
// classifier and host-owned persisted decisions.
//
// Evaluation order is deny > ask > allow. A static deny is terminal and is
// never shown to the classifier or hook. Without a classifier, the rule effect
// is final. A classifier may tighten allow to ask or confirm allow; it may not
// return deny. Classifier errors, timeouts and invalid verdicts fall back to
// ask. A stored hook allow is an explicit host grant and resolves ask, but it
// never overrides deny.
//
// The zero value is usable and fails closed: a gate without rules asks for
// every request. Gate is immutable after NewGate and safe for concurrent use
// when its Service, Classifier, AuditSink and Hook implementations are.
type Gate struct {
	rules      Service
	classifier Classifier
	audit      AuditSink
	hook       Hook
	timeout    time.Duration
}

// Option configures a Gate.
type Option func(*Gate)

// WithClassifier attaches the optional classifier that routes allow requests
// between allow and ask.
func WithClassifier(classifier Classifier) Option {
	return func(g *Gate) {
		g.classifier = classifier
	}
}

// WithAudit records every final decision through sink. A nil sink disables
// auditing.
func WithAudit(sink AuditSink) Option {
	return func(g *Gate) {
		g.audit = sink
	}
}

// WithHook attaches the host-owned per-run or per-session persistence hook.
func WithHook(hook Hook) Option {
	return func(g *Gate) {
		g.hook = hook
	}
}

// WithClassifierTimeout bounds one classifier call. Values <= 0 select
// DefaultClassifierTimeout.
func WithClassifierTimeout(timeout time.Duration) Option {
	return func(g *Gate) {
		g.timeout = timeout
	}
}

// NewGate creates a permission gate over rules. A nil or empty rules service
// makes the gate fail closed: every request asks for approval. Nil options are
// ignored.
func NewGate(rules Service, opts ...Option) *Gate {
	g := &Gate{rules: rules, timeout: DefaultClassifierTimeout}
	for _, opt := range opts {
		if opt != nil {
			opt(g)
		}
	}
	if g.timeout <= 0 {
		g.timeout = DefaultClassifierTimeout
	}
	return g
}

// Check evaluates req without host persistence. It is equivalent to
// CheckScoped with a zero Scope.
func (g *Gate) Check(ctx context.Context, req Request) Decision {
	return g.CheckScoped(ctx, Scope{}, req)
}

// CheckScoped evaluates req for the given run or session scope. Every final
// decision, including deny and fail-closed outcomes, is sent to the audit sink
// and the hook when configured. Audit and Save errors never change the returned
// decision. A nil context is treated as context.Background.
func (g *Gate) CheckScoped(ctx context.Context, scope Scope, req Request) Decision {
	if ctx == nil {
		ctx = context.Background()
	}
	req = req.normalized()

	decision := g.ruleDecision(req)

	// Deny is terminal: neither persistence nor classification can see it.
	if decision.Effect == EffectDeny {
		return g.finish(ctx, scope, req, decision)
	}

	if g != nil && g.hook != nil {
		stored, ok, err := g.hook.Load(ctx, scope, req)
		switch {
		case err != nil:
			return g.finish(ctx, scope, req, askFallback(decision, reasonHookFailed))
		case ok:
			return g.finish(ctx, scope, req, combineStored(decision, stored))
		}
	}

	if g != nil && g.classifier != nil && decision.Effect == EffectAllow {
		decision = g.classify(ctx, decision, req)
	}

	return g.finish(ctx, scope, req, decision)
}

// ruleDecision applies the static rules. A missing action, missing rules or an
// invalid legacy effect fails closed to ask.
func (g *Gate) ruleDecision(req Request) Decision {
	if req.Tool == "" && req.Action == "" {
		return Decision{Effect: EffectAsk, Reason: reasonNoAction, Source: SourceFallback}
	}
	if g == nil || g.rules == nil {
		return Decision{Effect: EffectAsk, Reason: reasonNoRules, Source: SourceFallback}
	}
	if !g.rules.HasRules() {
		return Decision{Effect: EffectAsk, Reason: reasonNoRules, Source: SourceFallback}
	}

	if evaluator, ok := g.rules.(RequestEvaluator); ok {
		decision := evaluator.EvaluateRequest(req)
		if !decision.Valid() {
			return Decision{Effect: EffectAsk, Reason: reasonInvalidDecision, Source: SourceFallback}
		}
		return decision
	}

	action := req.Action
	if action == "" {
		action = req.Tool
	}
	effect := g.rules.Evaluate(action, req.Resource)
	if !effect.Valid() {
		return Decision{Effect: EffectAsk, Reason: reasonInvalidRule, Source: SourceFallback}
	}
	return Decision{Effect: effect, Source: SourceRule}
}

// classify applies the optional classifier to an allow decision. The
// classifier may confirm allow or tighten it to ask. Invalid verdicts and
// errors ask for approval.
func (g *Gate) classify(ctx context.Context, base Decision, req Request) Decision {
	timeout := g.timeout
	if timeout <= 0 {
		timeout = DefaultClassifierTimeout
	}

	classifyCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	verdict, err := g.classifier.Classify(classifyCtx, req)
	if err != nil {
		return askFallback(base, reasonClassifierFailed)
	}

	switch verdict.Effect {
	case EffectAllow:
		return base
	case EffectAsk:
		return Decision{
			Effect:  EffectAsk,
			Reason:  reasonOrDefault(verdict.Reason, "human approval required"),
			Source:  SourceClassifier,
			Matched: base.Matched,
			Default: base.Default,
		}
	default:
		return askFallback(base, reasonClassifierBad)
	}
}

// combineStored applies a host-persisted decision. Deny remains terminal: a
// stored allow can resolve ask but never a static deny. Invalid stored effects
// fail closed to ask.
func combineStored(base, stored Decision) Decision {
	switch stored.Effect {
	case EffectDeny:
		return Decision{Effect: EffectDeny, Reason: reasonOrDefault(stored.Reason, "permission denied by host"), Source: SourceHook}
	case EffectAsk:
		return Decision{Effect: EffectAsk, Reason: reasonOrDefault(stored.Reason, "human approval required"), Source: SourceHook}
	case EffectAllow:
		return Decision{Effect: EffectAllow, Reason: reasonOrDefault(stored.Reason, "permission granted by host"), Source: SourceHook}
	default:
		return askFallback(base, reasonHookBad)
	}
}

// askFallback tightens a non-deny decision to ask. The source is fallback so an
// auditor can distinguish a failure from an intentional ask rule.
func askFallback(base Decision, reason string) Decision {
	if base.Effect == EffectDeny {
		return base
	}
	decision := base.Override(EffectAsk, reason)
	decision.Source = SourceFallback
	return decision
}

// finish audits and persists the final decision. Sink and hook errors are
// deliberately ignored: they may not change authorization. The sink receives
// the normalized request and the exact returned decision.
func (g *Gate) finish(ctx context.Context, scope Scope, req Request, decision Decision) Decision {
	if !decision.Valid() {
		decision = Decision{Effect: EffectDeny, Reason: reasonInvalidDecision, Source: SourceFallback}
	}
	if g == nil {
		return decision
	}
	if g.audit != nil {
		_ = g.audit.Record(ctx, scope, req, decision)
	}
	if g.hook != nil {
		_ = g.hook.Save(ctx, scope, req, decision)
	}
	return decision
}

func reasonOrDefault(reason, fallback string) string {
	if reason != "" {
		return reason
	}
	return fallback
}
