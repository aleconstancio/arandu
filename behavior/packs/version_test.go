package packs

import (
	"errors"
	"testing"
)

func TestParseVersion(t *testing.T) {
	valid := []string{"0.0.0", "1.0.0", "1.2.3", "10.20.30"}
	for _, s := range valid {
		t.Run("valid "+s, func(t *testing.T) {
			v, err := ParseVersion(s)
			if err != nil {
				t.Fatalf("ParseVersion(%q): %v", s, err)
			}
			if string(v) != s {
				t.Errorf("version = %q, want %q", v, s)
			}
		})
	}

	invalid := []string{"", "1", "1.2", "1.2.3.4", "v1.2.3", "1.2.3-beta", "01.2.3", "1.2.x", " 1.2.3"}
	for _, s := range invalid {
		t.Run("invalid "+s, func(t *testing.T) {
			if _, err := ParseVersion(s); !errors.Is(err, ErrInvalidVersion) {
				t.Errorf("ParseVersion(%q) error = %v, want ErrInvalidVersion", s, err)
			}
		})
	}
}

func TestVersionCompare(t *testing.T) {
	ordered := []string{"0.0.0", "1.0.0", "1.0.1", "1.1.0", "2.0.0", "10.0.0"}

	var previous Version
	for _, s := range ordered {
		v := mustVersion(t, s)
		if cmp := v.Compare(v); cmp != 0 {
			t.Errorf("%s.Compare(%s) = %d, want 0", s, s, cmp)
		}
		if previous != "" {
			if cmp := previous.Compare(v); cmp != -1 {
				t.Errorf("%s.Compare(%s) = %d, want -1", previous, v, cmp)
			}
			if cmp := v.Compare(previous); cmp != 1 {
				t.Errorf("%s.Compare(%s) = %d, want 1", v, previous, cmp)
			}
		}
		previous = v
	}
}

func TestScopePrecedence(t *testing.T) {
	ordered := []Scope{ScopeBuiltin, ScopeGlobal, ScopeTenant, ScopeWorkspace}
	var previous Scope
	for _, scope := range ordered {
		if !scope.Valid() {
			t.Errorf("%q is not valid", scope)
		}
		if previous != "" && previous.Precedence() >= scope.Precedence() {
			t.Errorf("%q precedence %d is not greater than %q precedence %d",
				scope, scope.Precedence(), previous, previous.Precedence())
		}
		previous = scope
	}

	if got, err := ParseScope("workspace"); err != nil || got != ScopeWorkspace {
		t.Errorf("ParseScope(workspace) = %q, %v", got, err)
	}
	if _, err := ParseScope("planet"); !errors.Is(err, ErrInvalidScope) {
		t.Errorf("ParseScope(planet) error = %v, want ErrInvalidScope", err)
	}
	if Scope("planet").Precedence() != -1 {
		t.Errorf("invalid scope precedence = %d, want -1", Scope("planet").Precedence())
	}
}
