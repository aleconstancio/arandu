package policy

import "testing"

func TestPolicyEvaluate(t *testing.T) {
	t.Run("empty policy allows all", func(t *testing.T) {
		svc := NewService(nil)
		if svc.Evaluate("bash", "/tmp/test") != EffectAllow {
			t.Fatal("expected allow")
		}
	})

	t.Run("explicit allow", func(t *testing.T) {
		svc := NewService([]Statement{
			{Action: "bash", Effect: EffectAllow, Resource: "*"},
		})
		if svc.Evaluate("bash", "/tmp/test") != EffectAllow {
			t.Fatal("expected allow")
		}
	})

	t.Run("explicit deny", func(t *testing.T) {
		svc := NewService([]Statement{
			{Action: "bash", Effect: EffectDeny, Resource: "/etc/*"},
		})
		if svc.Evaluate("bash", "/etc/passwd") != EffectDeny {
			t.Fatal("expected deny")
		}
	})

	t.Run("wildcard action", func(t *testing.T) {
		svc := NewService([]Statement{
			{Action: "write_*", Effect: EffectDeny, Resource: "*"},
		})
		if svc.Evaluate("write_file", "/tmp/test") != EffectDeny {
			t.Fatal("expected deny for write_file")
		}
		if svc.Evaluate("read_file", "/tmp/test") != EffectAllow {
			t.Fatal("expected allow for read_file")
		}
	})

	t.Run("last match wins", func(t *testing.T) {
		svc := NewService([]Statement{
			{Action: "bash", Effect: EffectDeny, Resource: "*"},
			{Action: "bash", Effect: EffectAllow, Resource: "/tmp/*"},
		})
		if svc.Evaluate("bash", "/tmp/safe") != EffectAllow {
			t.Fatal("expected allow (last match)")
		}
		if svc.Evaluate("bash", "/etc/unsafe") != EffectDeny {
			t.Fatal("expected deny (last match)")
		}
	})

	t.Run("has rules", func(t *testing.T) {
		svc := NewService(nil)
		if svc.HasRules() {
			t.Fatal("expected no rules")
		}
		svc.Load([]Statement{{Action: "x", Effect: EffectAllow, Resource: "*"}})
		if !svc.HasRules() {
			t.Fatal("expected rules")
		}
	})
}

func TestEvaluateRequestPrecedence(t *testing.T) {
	req := Request{Tool: "bash", Action: "exec", Resource: "/srv/app"}
	allow := Statement{Tool: "bash", Action: "exec", Effect: EffectAllow, Resource: "/srv/*", Reason: "app scripts allowed"}
	ask := Statement{Tool: "bash", Effect: EffectAsk, Resource: "*", Reason: "shell needs approval"}
	deny := Statement{Action: "exec", Effect: EffectDeny, Resource: "/srv/*", Reason: "exec blocked"}

	tests := []struct {
		name       string
		statements []Statement
		wantEffect Effect
		wantReason string
		wantSource DecisionSource
	}{
		{
			name:       "deny beats ask and allow",
			statements: []Statement{allow, ask, deny},
			wantEffect: EffectDeny,
			wantReason: "exec blocked",
			wantSource: SourceRule,
		},
		{
			name:       "ask beats allow",
			statements: []Statement{allow, ask},
			wantEffect: EffectAsk,
			wantReason: "shell needs approval",
			wantSource: SourceRule,
		},
		{
			name:       "allow wins when alone",
			statements: []Statement{allow},
			wantEffect: EffectAllow,
			wantReason: "app scripts allowed",
			wantSource: SourceRule,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			decision := NewService(test.statements).EvaluateRequest(req)
			if decision.Effect != test.wantEffect {
				t.Fatalf("effect = %q, want %q", decision.Effect, test.wantEffect)
			}
			if decision.Reason != test.wantReason {
				t.Fatalf("reason = %q, want %q", decision.Reason, test.wantReason)
			}
			if decision.Source != test.wantSource {
				t.Fatalf("source = %q, want %q", decision.Source, test.wantSource)
			}
			if test.wantSource == SourceRule && !decision.Matched {
				t.Fatal("matched decision must set Matched")
			}
			if test.wantSource == SourceDefault && (!decision.Default || decision.Matched) {
				t.Fatalf("default decision = %+v, want Default without Matched", decision)
			}
		})
	}
}

func TestEvaluateRequestMatchesToolActionAndResource(t *testing.T) {
	svc := NewService([]Statement{
		{Tool: "write_*", Action: "file", Effect: EffectAsk, Resource: "/tmp/*", Reason: "temporary writes need approval"},
		{Tool: "read_file", Action: "file", Effect: EffectAllow, Resource: "/tmp/*", Reason: "temporary reads allowed"},
	})

	tests := []struct {
		name       string
		req        Request
		wantEffect Effect
	}{
		{name: "tool wildcard matches", req: Request{Tool: "write_file", Action: "file", Resource: "/tmp/a"}, wantEffect: EffectAsk},
		{name: "action must match", req: Request{Tool: "write_file", Action: "dir", Resource: "/tmp/a"}, wantEffect: EffectAllow},
		{name: "resource must match", req: Request{Tool: "write_file", Action: "file", Resource: "/etc/a"}, wantEffect: EffectAllow},
		{name: "tool and action match", req: Request{Tool: "read_file", Action: "file", Resource: "/tmp/a"}, wantEffect: EffectAllow},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			decision := svc.EvaluateRequest(test.req)
			if decision.Effect != test.wantEffect {
				t.Fatalf("effect = %q, want %q", decision.Effect, test.wantEffect)
			}
		})
	}
}

func TestEvaluateRequestInvalidRuleFailsClosed(t *testing.T) {
	svc := NewService([]Statement{{Tool: "bash", Effect: Effect("maybe"), Reason: "misconfigured"}})
	decision := svc.EvaluateRequest(Request{Tool: "bash", Resource: "/tmp"})
	if !decision.Denied() || !decision.Terminal() {
		t.Fatalf("decision = %+v, want terminal deny", decision)
	}
	if decision.Reason != "misconfigured" {
		t.Fatalf("reason = %q, want rule reason", decision.Reason)
	}
}

func TestEvaluateRequestZeroValue(t *testing.T) {
	var svc InMemoryService
	decision := svc.EvaluateRequest(Request{Tool: "bash", Resource: "/tmp"})
	if !decision.Allowed() || !decision.Default {
		t.Fatalf("zero service decision = %+v, want default allow", decision)
	}
	if svc.HasRules() {
		t.Fatal("zero service must have no rules")
	}

	var statement Statement
	if !statement.matches(Request{Tool: "bash", Resource: "/tmp"}) {
		t.Fatal("zero statement must match every request")
	}
}
