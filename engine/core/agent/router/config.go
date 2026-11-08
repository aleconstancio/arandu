package router

import (
	"context"
	"fmt"
	"math"
	"time"
)

const (
	// DefaultConfidenceThreshold is the minimum classifier confidence required
	// to use a verdict.
	DefaultConfidenceThreshold = 0.60
	// DefaultTimeout bounds one classifier call.
	DefaultTimeout = 4 * time.Second
)

// Constraint is a product-supplied routing constraint. Allow reports whether a
// candidate route is admissible; false or an error vetoes it.
//
// The router evaluates constraints for the fallback route too and never returns
// a vetoed route. Constraints cannot grant permissions or approve side effects.
type Constraint interface {
	Allow(ctx context.Context, route Route) (bool, error)
}

// ConstraintFunc adapts a function to Constraint.
type ConstraintFunc func(ctx context.Context, route Route) (bool, error)

// Allow calls f.
func (f ConstraintFunc) Allow(ctx context.Context, route Route) (bool, error) {
	return f(ctx, route)
}

// Config defines categories, the fallback route and the router's limits.
type Config struct {
	// Routes maps a category to the route that serves it. Product-defined
	// categories are allowed. A missing category falls back.
	Routes map[Category]Route

	// Fallback is the route used when classification is unavailable, below
	// threshold, invalid, names an unconfigured category, or a constraint vetoes
	// the candidate. Fallback.Model is the fallback model. When Fallback.Model
	// is empty, the route for Fallback.Category (default DefaultCategory) is
	// used instead.
	Fallback Route

	// Threshold is the minimum classifier confidence, in (0, 1]. Zero selects
	// DefaultConfidenceThreshold.
	Threshold float64

	// Timeout bounds one classifier call. Zero selects DefaultTimeout.
	Timeout time.Duration

	// Budget is the optional cost constraint for the product's budget. It is
	// consulted for the candidate and for the fallback route.
	Budget Constraint

	// Permission is the optional permission constraint. The router never
	// bypasses it: a denied route is never returned, and a denied fallback
	// fails closed with ErrNoRoute.
	Permission Constraint
}

// DefaultConfig returns a configuration covering the built-in categories with
// deterministic fallback. Products are expected to replace the model IDs with
// models registered in their provider registry.
func DefaultConfig() Config {
	return Config{
		Routes: map[Category]Route{
			CategoryTrivial: {
				Category: CategoryTrivial,
				Model:    "openai/gpt-4o-mini",
				Thinking: ThinkingOff,
				Agent:    "assistant",
			},
			CategoryResearch: {
				Category: CategoryResearch,
				Model:    "openai/gpt-4o",
				Thinking: ThinkingMedium,
				Agent:    "researcher",
			},
			CategoryImplement: {
				Category: CategoryImplement,
				Model:    "openai/gpt-4o",
				Thinking: ThinkingMedium,
				Agent:    "engineer",
			},
			CategoryHard: {
				Category: CategoryHard,
				Model:    "openai/o3",
				Thinking: ThinkingHigh,
				Agent:    "architect",
			},
		},
		Fallback: Route{
			Category: CategoryHard,
			Model:    "openai/gpt-4o",
			Thinking: ThinkingMedium,
			Agent:    "assistant",
		},
		Threshold: DefaultConfidenceThreshold,
		Timeout:   DefaultTimeout,
	}
}

// normalize applies defaults, validates the configuration and copies the route
// map so the router does not share mutable state with its caller.
func (c *Config) normalize() error {
	if c.Threshold == 0 {
		c.Threshold = DefaultConfidenceThreshold
	}
	if math.IsNaN(c.Threshold) || c.Threshold < 0 || c.Threshold > 1 {
		return fmt.Errorf("%w: threshold %v outside (0, 1]", ErrInvalidConfig, c.Threshold)
	}

	if c.Timeout == 0 {
		c.Timeout = DefaultTimeout
	}
	if c.Timeout < 0 {
		return fmt.Errorf("%w: negative timeout %s", ErrInvalidConfig, c.Timeout)
	}

	if len(c.Routes) == 0 {
		return fmt.Errorf("%w: no routes", ErrInvalidConfig)
	}

	routes := make(map[Category]Route, len(c.Routes))
	for category, route := range c.Routes {
		if !category.Valid() {
			return fmt.Errorf("%w: empty route category", ErrInvalidConfig)
		}
		if route.Category == "" {
			route.Category = category
		}
		if route.Category != category {
			return fmt.Errorf("%w: route for %q declares category %q", ErrInvalidConfig, category, route.Category)
		}
		if err := route.validate(); err != nil {
			return err
		}
		routes[category] = route
	}

	fallback := c.Fallback
	if fallback.Model == "" {
		category := fallback.Category
		if category == "" {
			category = DefaultCategory
		}
		route, ok := routes[category]
		if !ok {
			return fmt.Errorf("%w: fallback has no model and no route for category %q", ErrInvalidConfig, category)
		}
		fallback = route
	} else {
		if fallback.Category == "" {
			fallback.Category = DefaultCategory
		}
		if err := fallback.validate(); err != nil {
			return err
		}
	}

	c.Routes = routes
	c.Fallback = fallback
	return nil
}
