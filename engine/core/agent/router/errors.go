package router

import "errors"

var (
	// ErrInvalidConfig reports a configuration the router cannot use.
	ErrInvalidConfig = errors.New("router: invalid config")
	// ErrNoRoute reports that no admissible route is available, usually because
	// the fallback route was rejected by a constraint.
	ErrNoRoute = errors.New("router: no route available")
	// ErrBudgetExceeded reports a route rejected by the budget constraint.
	ErrBudgetExceeded = errors.New("router: budget exceeded")
	// ErrPermissionDenied reports a route rejected by the permission constraint.
	ErrPermissionDenied = errors.New("router: permission denied")
)
