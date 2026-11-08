package router

import (
	"context"
	"fmt"
	"math"
	"time"
)

// Router selects routes in memory. Its own state is immutable after New, so
// concurrent Route calls are safe. Shared Classifier and Constraint
// implementations must be safe for concurrent use.
type Router struct {
	routes     map[Category]Route
	fallback   Route
	threshold  float64
	timeout    time.Duration
	classifier Classifier
	budget     Constraint
	permission Constraint
}

// New validates config and builds a router. A nil classifier makes routing
// deterministic: every call returns the fallback route, subject to the
// configured constraints.
//
//nolint:gocritic // Config is a value object; New copies it before use.
func New(config Config, classifier Classifier) (*Router, error) {
	cfg := config
	if err := cfg.normalize(); err != nil {
		return nil, err
	}
	return &Router{
		routes:     cfg.Routes,
		fallback:   cfg.Fallback,
		threshold:  cfg.Threshold,
		timeout:    cfg.Timeout,
		classifier: classifier,
		budget:     cfg.Budget,
		permission: cfg.Permission,
	}, nil
}

// Route returns the route selected for task.
//
// Classifier errors, timeouts, low confidence, invalid verdicts and missing
// categories return the fallback route. A candidate vetoed by a budget or
// permission constraint also falls back; if the fallback itself is vetoed,
// Route returns an error matching ErrNoRoute and the underlying constraint
// sentinel. Cancellation of ctx is always returned as the context error, never
// hidden behind a fallback.
func (r *Router) Route(ctx context.Context, task string) (Route, error) {
	if err := ctx.Err(); err != nil {
		return Route{}, err
	}

	if r.classifier == nil {
		return r.fallbackRoute(ctx)
	}

	classifyCtx, cancel := context.WithTimeout(ctx, r.timeout)
	verdict, err := r.classifier.Classify(classifyCtx, task)
	cancel()
	if err != nil {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return Route{}, ctxErr
		}
		return r.fallbackRoute(ctx)
	}

	if !validConfidence(verdict.Confidence) || verdict.Confidence < r.threshold {
		return r.fallbackRoute(ctx)
	}

	candidate, ok := r.routes[verdict.Category]
	if !ok {
		return r.fallbackRoute(ctx)
	}

	if err := r.admit(ctx, candidate); err != nil {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return Route{}, ctxErr
		}
		return r.fallbackRoute(ctx)
	}
	return candidate, nil
}

func (r *Router) fallbackRoute(ctx context.Context) (Route, error) {
	if err := r.admit(ctx, r.fallback); err != nil {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return Route{}, ctxErr
		}
		return Route{}, fmt.Errorf("%w: fallback route: %w", ErrNoRoute, err)
	}
	return r.fallback, nil
}

// admit applies the product constraints. It never grants access: every returned
// route passed the constraints, and any constraint failure rejects the route.
func (r *Router) admit(ctx context.Context, route Route) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if r.budget != nil {
		allowed, err := r.budget.Allow(ctx, route)
		if err != nil {
			return fmt.Errorf("%w: %w", ErrBudgetExceeded, err)
		}
		if !allowed {
			return ErrBudgetExceeded
		}
	}
	if r.permission != nil {
		allowed, err := r.permission.Allow(ctx, route)
		if err != nil {
			return fmt.Errorf("%w: %w", ErrPermissionDenied, err)
		}
		if !allowed {
			return ErrPermissionDenied
		}
	}
	return nil
}

func validConfidence(confidence float64) bool {
	return !math.IsNaN(confidence) && confidence >= 0 && confidence <= 1
}
