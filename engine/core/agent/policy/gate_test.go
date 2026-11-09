package policy

import (
	"context"
	"errors"
	"testing"
	"time"
)

type recordedDecision struct {
	scope    Scope
	request  Request
	decision Decision
	ctx      context.Context
}

type recordingSink struct {
	calls   int
	records []recordedDecision
	err     error
}

func (s *recordingSink) Record(ctx context.Context, scope Scope, req Request, decision Decision) error {
	s.calls++
	s.records = append(s.records, recordedDecision{scope: scope, request: req, decision: decision, ctx: ctx})
	return s.err
}

type stubHook struct {
	decision Decision
	ok       bool
	loadErr  error
	saveErr  error
	loads    int
	saves    int
	saved    []Decision
}

func (h *stubHook) Load(_ context.Context, _ Scope, _ Request) (Decision, bool, error) {
	h.loads++
	return h.decision, h.ok, h.loadErr
}

func (h *stubHook) Save(_ context.Context, _ Scope, _ Request, decision Decision) error {
	h.saves++
	h.saved = append(h.saved, decision)
	return h.saveErr
}

func TestGateDenyIsTerminal(t *testing.T) {
	classifierCalls := 0
	sink := &recordingSink{}
	gate := NewGate(
		NewService([]Statement{{
			Tool:     "bash",
			Action:   "exec",
			Effect:   EffectDeny,
			Resource: "/etc/*",
			Reason:   "system paths are blocked",
		}}),
		WithClassifier(ClassifierFunc(func(context.Context, Request) (Classification, error) {
			classifierCalls++
			return Classification{Effect: EffectAllow, Reason: "routine"}, nil
		})),
		WithAudit(sink),
	)

	decision := gate.Check(context.Background(), Request{
		Tool:     "bash",
		Action:   "exec",
		Resource: "/etc/passwd",
	})

	if !decision.Denied() || !decision.Terminal() {
		t.Fatalf("decision = %+v, want terminal deny", decision)
	}
	if decision.Reason != "system paths are blocked" {
		t.Fatalf("reason = %q, want the rule reason", decision.Reason)
	}
	if classifierCalls != 0 {
		t.Fatalf("classifier was called %d times for a terminal deny", classifierCalls)
	}
	if sink.calls != 1 || sink.records[0].decision != decision {
		t.Fatalf("audited decisions = %+v, want the returned deny %+v", sink.records, decision)
	}
}

func TestGateClassifierTimeoutFallsBackToAsk(t *testing.T) {
	called := make(chan struct{}, 1)
	classifier := ClassifierFunc(func(ctx context.Context, _ Request) (Classification, error) {
		called <- struct{}{}
		<-ctx.Done()
		return Classification{}, ctx.Err()
	})

	gate := NewGate(
		NewService([]Statement{{Tool: "read_file", Effect: EffectAllow, Resource: "*"}}),
		WithClassifier(classifier),
		WithClassifierTimeout(time.Nanosecond),
	)

	decision := gate.Check(context.Background(), Request{Tool: "read_file", Resource: "/tmp/report"})
	if !decision.NeedsApproval() {
		t.Fatalf("decision = %+v, want ask after classifier timeout", decision)
	}
	if decision.Source != SourceFallback {
		t.Fatalf("source = %q, want %q", decision.Source, SourceFallback)
	}
	select {
	case <-called:
	default:
		t.Fatal("classifier was not called")
	}
}

func TestGateClassifierErrorFallsBackToAsk(t *testing.T) {
	gate := NewGate(
		NewService([]Statement{{Tool: "write_file", Effect: EffectAllow, Resource: "*"}}),
		WithClassifier(ClassifierFunc(func(context.Context, Request) (Classification, error) {
			return Classification{}, errors.New("classifier unavailable")
		})),
	)

	decision := gate.Check(context.Background(), Request{Tool: "write_file", Resource: "/tmp/out"})
	if !decision.NeedsApproval() {
		t.Fatalf("decision = %+v, want ask after classifier error", decision)
	}
	if decision.Source != SourceFallback {
		t.Fatalf("source = %q, want %q", decision.Source, SourceFallback)
	}
	if decision.Reason == "" {
		t.Fatal("fallback ask must carry a reason")
	}
}

func TestGateClassifierInvalidVerdictFallsBackToAsk(t *testing.T) {
	tests := []struct {
		name   string
		effect Effect
	}{
		{name: "deny is outside classifier authority", effect: EffectDeny},
		{name: "unknown effect", effect: Effect("maybe")},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			gate := NewGate(
				NewService([]Statement{{Tool: "read_file", Effect: EffectAllow, Resource: "*"}}),
				WithClassifier(ClassifierFunc(func(context.Context, Request) (Classification, error) {
					return Classification{Effect: test.effect}, nil
				})),
			)

			decision := gate.Check(context.Background(), Request{Tool: "read_file", Resource: "/tmp/report"})
			if !decision.NeedsApproval() {
				t.Fatalf("decision = %+v, want ask", decision)
			}
			if decision.Source != SourceFallback {
				t.Fatalf("source = %q, want %q", decision.Source, SourceFallback)
			}
		})
	}
}

func TestGateClassifierCanTightenAllowToAsk(t *testing.T) {
	gate := NewGate(
		NewService([]Statement{{Tool: "delete_file", Effect: EffectAllow, Resource: "*"}}),
		WithClassifier(ClassifierFunc(func(context.Context, Request) (Classification, error) {
			return Classification{Effect: EffectAsk, Reason: "destructive action"}, nil
		})),
	)

	decision := gate.Check(context.Background(), Request{Tool: "delete_file", Resource: "/tmp/report"})
	if !decision.NeedsApproval() {
		t.Fatalf("decision = %+v, want ask", decision)
	}
	if decision.Source != SourceClassifier {
		t.Fatalf("source = %q, want %q", decision.Source, SourceClassifier)
	}
	if decision.Reason != "destructive action" {
		t.Fatalf("reason = %q, want classifier reason", decision.Reason)
	}
}

func TestGateMissingClassifierUsesRules(t *testing.T) {
	rules := NewService([]Statement{
		{Tool: "read_file", Effect: EffectAllow, Reason: "read allowed"},
		{Tool: "write_file", Effect: EffectAsk, Reason: "write needs approval"},
		{Tool: "delete_file", Effect: EffectDeny, Reason: "delete blocked"},
	})
	gate := NewGate(rules)

	tests := []struct {
		name       string
		req        Request
		wantEffect Effect
		wantSource DecisionSource
	}{
		{name: "allow rule", req: Request{Tool: "read_file", Resource: "/tmp/a"}, wantEffect: EffectAllow, wantSource: SourceRule},
		{name: "ask rule", req: Request{Tool: "write_file", Resource: "/tmp/a"}, wantEffect: EffectAsk, wantSource: SourceRule},
		{name: "deny rule", req: Request{Tool: "delete_file", Resource: "/tmp/a"}, wantEffect: EffectDeny, wantSource: SourceRule},
		{name: "no match defaults to allow", req: Request{Tool: "list_dir", Resource: "/tmp"}, wantEffect: EffectAllow, wantSource: SourceDefault},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			decision := gate.Check(context.Background(), test.req)
			if decision.Effect != test.wantEffect {
				t.Fatalf("effect = %q, want %q", decision.Effect, test.wantEffect)
			}
			if decision.Source != test.wantSource {
				t.Fatalf("source = %q, want %q", decision.Source, test.wantSource)
			}
		})
	}
}

func TestGateRulePrecedence(t *testing.T) {
	req := Request{Tool: "bash", Action: "exec", Resource: "/srv/app"}
	allow := Statement{Tool: "bash", Action: "exec", Effect: EffectAllow, Resource: "/srv/*", Reason: "app scripts allowed"}
	ask := Statement{Tool: "bash", Effect: EffectAsk, Resource: "*", Reason: "shell needs approval"}
	deny := Statement{Action: "exec", Effect: EffectDeny, Resource: "/srv/*", Reason: "exec blocked"}

	tests := []struct {
		name       string
		statements []Statement
		wantEffect Effect
		wantReason string
	}{
		{name: "deny beats ask and allow", statements: []Statement{allow, ask, deny}, wantEffect: EffectDeny, wantReason: "exec blocked"},
		{name: "ask beats allow", statements: []Statement{allow, ask}, wantEffect: EffectAsk, wantReason: "shell needs approval"},
		{name: "allow wins when alone", statements: []Statement{allow}, wantEffect: EffectAllow, wantReason: "app scripts allowed"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			decision := NewGate(NewService(test.statements)).Check(context.Background(), req)
			if decision.Effect != test.wantEffect {
				t.Fatalf("effect = %q, want %q", decision.Effect, test.wantEffect)
			}
			if decision.Reason != test.wantReason {
				t.Fatalf("reason = %q, want %q", decision.Reason, test.wantReason)
			}
		})
	}
}

func TestGateAuditRecordsFinalDecision(t *testing.T) {
	rules := NewService([]Statement{
		{Tool: "read_file", Effect: EffectAllow, Reason: "read allowed"},
		{Tool: "write_file", Effect: EffectAsk, Reason: "write needs approval"},
		{Tool: "delete_file", Effect: EffectDeny, Reason: "delete blocked"},
	})
	scope := Scope{RunID: "run_1", SessionID: "ses_1"}
	ctx := context.WithValue(context.Background(), struct{ name string }{"trace"}, "trace-1")
	sink := &recordingSink{}

	gate := NewGate(
		rules,
		WithAudit(sink),
		WithClassifier(ClassifierFunc(func(context.Context, Request) (Classification, error) {
			return Classification{}, errors.New("classifier offline")
		})),
	)

	req := Request{Tool: " read_file ", Action: " open ", Resource: " /tmp/report "}
	decision := gate.CheckScoped(ctx, scope, req)

	if !decision.NeedsApproval() {
		t.Fatalf("decision = %+v, want ask after classifier failure", decision)
	}
	if sink.calls != 1 {
		t.Fatalf("audit calls = %d, want 1", sink.calls)
	}
	record := sink.records[0]
	if record.scope != scope {
		t.Fatalf("audited scope = %+v, want %+v", record.scope, scope)
	}
	if record.request != (Request{Tool: "read_file", Action: "open", Resource: "/tmp/report"}) {
		t.Fatalf("audited request = %+v, want normalized request", record.request)
	}
	if record.decision != decision {
		t.Fatalf("audited decision = %+v, want returned decision %+v", record.decision, decision)
	}
	if record.ctx != ctx {
		t.Fatal("audit sink did not receive the caller context")
	}
}

func TestGateAuditErrorDoesNotChangeDecision(t *testing.T) {
	sink := &recordingSink{err: errors.New("audit store unavailable")}
	gate := NewGate(
		NewService([]Statement{{Tool: "read_file", Effect: EffectAllow, Reason: "read allowed"}}),
		WithAudit(sink),
	)

	decision := gate.Check(context.Background(), Request{Tool: "read_file", Resource: "/tmp/a"})
	if !decision.Allowed() {
		t.Fatalf("decision = %+v, want allow despite audit error", decision)
	}
	if sink.calls != 1 {
		t.Fatalf("audit calls = %d, want 1", sink.calls)
	}
}

func TestGateHookPersistence(t *testing.T) {
	t.Run("prior grant resolves ask", func(t *testing.T) {
		hook := &stubHook{decision: Decision{Effect: EffectAllow, Reason: "approved for this session"}, ok: true}
		classifierCalls := 0
		gate := NewGate(
			NewService([]Statement{{Tool: "write_file", Effect: EffectAsk, Reason: "write needs approval"}}),
			WithHook(hook),
			WithClassifier(ClassifierFunc(func(context.Context, Request) (Classification, error) {
				classifierCalls++
				return Classification{Effect: EffectAsk}, nil
			})),
		)

		decision := gate.Check(context.Background(), Request{Tool: "write_file", Resource: "/tmp/a"})
		if !decision.Allowed() {
			t.Fatalf("decision = %+v, want stored allow", decision)
		}
		if decision.Source != SourceHook {
			t.Fatalf("source = %q, want %q", decision.Source, SourceHook)
		}
		if classifierCalls != 0 {
			t.Fatalf("classifier was called %d times despite a persisted grant", classifierCalls)
		}
		if hook.loads != 1 || hook.saves != 1 {
			t.Fatalf("hook loads/saves = %d/%d, want 1/1", hook.loads, hook.saves)
		}
	})

	t.Run("stored ask keeps ask", func(t *testing.T) {
		hook := &stubHook{decision: Decision{Effect: EffectAsk, Reason: "pending approval"}, ok: true}
		gate := NewGate(
			NewService([]Statement{{Tool: "read_file", Effect: EffectAllow}}),
			WithHook(hook),
		)

		decision := gate.Check(context.Background(), Request{Tool: "read_file", Resource: "/tmp/a"})
		if !decision.NeedsApproval() || decision.Reason != "pending approval" {
			t.Fatalf("decision = %+v, want stored ask", decision)
		}
	})

	t.Run("deny wins over a stored grant", func(t *testing.T) {
		hook := &stubHook{decision: Decision{Effect: EffectAllow}, ok: true}
		gate := NewGate(
			NewService([]Statement{{Tool: "delete_file", Effect: EffectDeny, Reason: "delete blocked"}}),
			WithHook(hook),
		)

		decision := gate.Check(context.Background(), Request{Tool: "delete_file", Resource: "/tmp/a"})
		if !decision.Denied() || !decision.Terminal() {
			t.Fatalf("decision = %+v, want terminal deny", decision)
		}
		if hook.loads != 0 {
			t.Fatalf("hook Load called %d times for a terminal deny", hook.loads)
		}
		if hook.saves != 1 || !hook.saved[0].Denied() {
			t.Fatalf("hook saved decisions = %+v, want the deny", hook.saved)
		}
	})

	t.Run("load error asks", func(t *testing.T) {
		hook := &stubHook{loadErr: errors.New("store unavailable")}
		gate := NewGate(
			NewService([]Statement{{Tool: "read_file", Effect: EffectAllow}}),
			WithHook(hook),
		)

		decision := gate.Check(context.Background(), Request{Tool: "read_file", Resource: "/tmp/a"})
		if !decision.NeedsApproval() || decision.Source != SourceFallback {
			t.Fatalf("decision = %+v, want fallback ask", decision)
		}
	})

	t.Run("invalid stored effect asks", func(t *testing.T) {
		hook := &stubHook{decision: Decision{Effect: Effect("maybe")}, ok: true}
		gate := NewGate(
			NewService([]Statement{{Tool: "read_file", Effect: EffectAllow}}),
			WithHook(hook),
		)

		decision := gate.Check(context.Background(), Request{Tool: "read_file", Resource: "/tmp/a"})
		if !decision.NeedsApproval() {
			t.Fatalf("decision = %+v, want ask", decision)
		}
	})

	t.Run("save error does not change decision", func(t *testing.T) {
		hook := &stubHook{saveErr: errors.New("store unavailable")}
		gate := NewGate(
			NewService([]Statement{{Tool: "read_file", Effect: EffectAllow}}),
			WithHook(hook),
		)

		decision := gate.Check(context.Background(), Request{Tool: "read_file", Resource: "/tmp/a"})
		if !decision.Allowed() {
			t.Fatalf("decision = %+v, want allow despite save error", decision)
		}
		if hook.saves != 1 {
			t.Fatalf("hook saves = %d, want 1", hook.saves)
		}
	})
}

func TestGateMissingActionFailsClosed(t *testing.T) {
	sink := &recordingSink{}
	gate := NewGate(
		NewService([]Statement{{Effect: EffectAllow}}),
		WithAudit(sink),
	)

	decision := gate.Check(context.Background(), Request{})
	if !decision.NeedsApproval() {
		t.Fatalf("decision = %+v, want ask for a request without tool or action", decision)
	}
	if decision.Source != SourceFallback {
		t.Fatalf("source = %q, want %q", decision.Source, SourceFallback)
	}
	if sink.calls != 1 {
		t.Fatalf("audit calls = %d, want 1", sink.calls)
	}
}

func TestGateZeroValueSafety(t *testing.T) {
	var zero Gate
	var nilCtx context.Context
	decision := zero.Check(nilCtx, Request{Tool: "bash", Resource: "/tmp"})
	if !decision.Valid() || !decision.NeedsApproval() {
		t.Fatalf("zero gate decision = %+v, want valid ask", decision)
	}
	if decision.Source != SourceFallback {
		t.Fatalf("zero gate source = %q, want %q", decision.Source, SourceFallback)
	}

	var nilGate *Gate
	decision = nilGate.Check(context.Background(), Request{Tool: "bash"})
	if !decision.Valid() || !decision.NeedsApproval() {
		t.Fatalf("nil gate decision = %+v, want valid ask", decision)
	}

	unconfigured := NewGate(nil, nil, WithClassifier(nil), WithAudit(nil), WithHook(nil))
	decision = unconfigured.Check(context.Background(), Request{Tool: "bash", Resource: "/tmp"})
	if !decision.Valid() || !decision.NeedsApproval() {
		t.Fatalf("unconfigured gate decision = %+v, want valid ask", decision)
	}

	emptyRules := NewGate(NewService(nil))
	decision = emptyRules.Check(context.Background(), Request{Tool: "bash", Resource: "/tmp"})
	if !decision.Valid() || !decision.NeedsApproval() {
		t.Fatalf("empty rule set decision = %+v, want valid ask", decision)
	}
	if decision.Source != SourceFallback {
		t.Fatalf("empty rule set source = %q, want %q", decision.Source, SourceFallback)
	}

	var zeroDecision Decision
	if zeroDecision.Valid() {
		t.Fatal("zero decision must be invalid")
	}
	failedClosed := zeroDecision.Override(EffectAllow, "agent says allow")
	if !failedClosed.Valid() || !failedClosed.Denied() || !failedClosed.Terminal() {
		t.Fatalf("zero decision override = %+v, want valid terminal deny", failedClosed)
	}

	var zeroEffect Effect
	if zeroEffect.Valid() {
		t.Fatal("zero effect must be invalid")
	}
	if !EffectAllow.Valid() || !EffectAsk.Valid() || !EffectDeny.Valid() {
		t.Fatal("allow, ask and deny must be valid effects")
	}
}

func TestDecisionOverride(t *testing.T) {
	deny := Decision{Effect: EffectDeny, Reason: "blocked", Source: SourceRule}
	for _, proposed := range []Effect{EffectAllow, EffectAsk, EffectDeny} {
		if got := deny.Override(proposed, "agent override"); got != deny {
			t.Fatalf("deny override with %q = %+v, want unchanged deny", proposed, got)
		}
	}

	allow := Decision{Effect: EffectAllow, Reason: "allowed", Source: SourceRule, Matched: true}
	if got := allow.Override(EffectAllow, "same"); got != allow {
		t.Fatalf("same-effect override = %+v, want unchanged allow", got)
	}
	tightened := allow.Override(EffectAsk, "needs approval")
	if tightened.Effect != EffectAsk || tightened.Reason != "needs approval" {
		t.Fatalf("tightened = %+v, want ask with reason", tightened)
	}
	if tightened.Source != SourceOverride || !tightened.Matched {
		t.Fatalf("tightened provenance = %+v, want override source and preserved match flag", tightened)
	}

	ask := Decision{Effect: EffectAsk, Reason: "needs approval"}
	if got := ask.Override(EffectAllow, "relax"); got != ask {
		t.Fatalf("ask override with allow = %+v, want unchanged ask", got)
	}
	if got := ask.Override(EffectAsk, "same"); got != ask {
		t.Fatalf("ask override with ask = %+v, want unchanged ask", got)
	}
	if got := ask.Override(EffectDeny, "blocked"); got.Effect != EffectDeny {
		t.Fatalf("ask override with deny = %+v, want deny", got)
	}

	invalid := allow.Override(Effect("maybe"), "bogus")
	if !invalid.Denied() || !invalid.Terminal() {
		t.Fatalf("invalid proposed effect = %+v, want terminal deny", invalid)
	}
}

func TestGateClassifierReceivesNormalizedRequest(t *testing.T) {
	var captured Request
	gate := NewGate(
		NewService([]Statement{{Tool: "read_file", Effect: EffectAllow}}),
		WithClassifier(ClassifierFunc(func(_ context.Context, req Request) (Classification, error) {
			captured = req
			return Classification{Effect: EffectAllow}, nil
		})),
	)

	gate.Check(context.Background(), Request{Tool: " read_file ", Action: " open ", Resource: " /tmp/a "})
	if captured != (Request{Tool: "read_file", Action: "open", Resource: "/tmp/a"}) {
		t.Fatalf("classifier request = %+v, want normalized request", captured)
	}
}
