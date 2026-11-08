package packs

import "fmt"

// Scope identifies where a pack or override is registered.
type Scope string

const (
	// ScopeBuiltin is shipped with Arandu and cannot be overridden in place.
	ScopeBuiltin Scope = "builtin"
	// ScopeGlobal applies to the whole installation.
	ScopeGlobal Scope = "global"
	// ScopeTenant applies to one tenant.
	ScopeTenant Scope = "tenant"
	// ScopeWorkspace applies to one workspace inside a tenant.
	ScopeWorkspace Scope = "workspace"
)

// Valid reports whether s is a known scope.
func (s Scope) Valid() bool {
	switch s {
	case ScopeBuiltin, ScopeGlobal, ScopeTenant, ScopeWorkspace:
		return true
	default:
		return false
	}
}

// Precedence returns the resolution rank of the scope. Higher values win:
// workspace (3) > tenant (2) > global (1) > builtin (0). Invalid scopes
// return -1.
func (s Scope) Precedence() int {
	switch s {
	case ScopeWorkspace:
		return 3
	case ScopeTenant:
		return 2
	case ScopeGlobal:
		return 1
	case ScopeBuiltin:
		return 0
	default:
		return -1
	}
}

// String returns the textual form of the scope.
func (s Scope) String() string { return string(s) }

// ParseScope validates s and returns it as a Scope.
func ParseScope(s string) (Scope, error) {
	scope := Scope(s)
	if !scope.Valid() {
		return "", fmt.Errorf("%w: %q", ErrInvalidScope, s)
	}
	return scope, nil
}
