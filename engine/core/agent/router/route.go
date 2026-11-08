package router

import (
	"fmt"
	"strings"
)

// ThinkingLevel is the amount of model reasoning a route requests. An empty
// level means the route does not override the provider or model default.
type ThinkingLevel string

const (
	// ThinkingOff disables extended reasoning.
	ThinkingOff ThinkingLevel = "off"
	// ThinkingLow requests a small reasoning budget.
	ThinkingLow ThinkingLevel = "low"
	// ThinkingMedium requests a moderate reasoning budget.
	ThinkingMedium ThinkingLevel = "medium"
	// ThinkingHigh requests a large reasoning budget.
	ThinkingHigh ThinkingLevel = "high"
)

// Valid reports whether the level is part of the router protocol.
func (l ThinkingLevel) Valid() bool {
	switch l {
	case ThinkingOff, ThinkingLow, ThinkingMedium, ThinkingHigh:
		return true
	default:
		return false
	}
}

// Route is the execution shape selected for a task: which model to call, how
// much thinking to request and which agent should run it.
//
// A Route is a selection only. It does not grant permissions or pre-approve
// side effects; callers still run their policy and human gates.
type Route struct {
	Category Category      `json:"category"`
	Model    string        `json:"model"`
	Thinking ThinkingLevel `json:"thinking,omitempty"`
	Agent    string        `json:"agent,omitempty"`
}

func (r Route) validate() error {
	if !r.Category.Valid() {
		return fmt.Errorf("%w: empty route category", ErrInvalidConfig)
	}
	if strings.TrimSpace(r.Model) == "" {
		return fmt.Errorf("%w: route %q has no model", ErrInvalidConfig, r.Category)
	}
	if r.Thinking != "" && !r.Thinking.Valid() {
		return fmt.Errorf("%w: route %q has unknown thinking level %q", ErrInvalidConfig, r.Category, r.Thinking)
	}
	return nil
}
