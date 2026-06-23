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
