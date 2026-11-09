package goal

import "errors"

var (
	// ErrGoalNotFound is returned when a run has no goal for the tenant.
	ErrGoalNotFound = errors.New("goal not found")

	// ErrGoalExists is returned when a run already has a goal.
	ErrGoalExists = errors.New("goal already exists for run")

	// ErrInvalidRequest is returned when a start request is missing a required
	// field or has a negative budget or policy value.
	ErrInvalidRequest = errors.New("invalid goal request")

	// ErrGoalTerminal is returned when an operation needs a non-final goal.
	ErrGoalTerminal = errors.New("goal is terminal")

	// ErrInvalidVerdict is returned when an auditor produces an unknown verdict.
	ErrInvalidVerdict = errors.New("invalid goal verdict")

	// ErrNoAuditor is returned when Step runs without an injected auditor.
	ErrNoAuditor = errors.New("goal auditor is not configured")

	// ErrGoalBusy is returned when Step is called while another audit for the
	// same goal is still running.
	ErrGoalBusy = errors.New("goal audit already in progress")
)
