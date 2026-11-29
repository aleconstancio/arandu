package arandu

import "errors"

var (
	// ErrNotFound indicates a requested entity does not exist or is outside the caller's Scope.
	ErrNotFound = errors.New("arandu: not found")
	// ErrAlreadyExists indicates a conflicting entity already exists.
	ErrAlreadyExists = errors.New("arandu: already exists")
	// ErrConflict indicates an idempotency or version conflict.
	ErrConflict = errors.New("arandu: conflict")
	// ErrValidation indicates invalid caller input or schema mismatch.
	ErrValidation = errors.New("arandu: validation failed")
	// ErrBlocked indicates a deterministic gate or IFC policy blocked execution.
	ErrBlocked = errors.New("arandu: blocked by policy")
	// ErrApprovalRequired indicates execution suspended cleanly awaiting human approval.
	ErrApprovalRequired = errors.New("arandu: approval required")
	// ErrBudgetExceeded indicates a step, token, or micro-cent cost cap was reached.
	ErrBudgetExceeded = errors.New("arandu: budget exceeded")
	// ErrInvalidState indicates an illegal lifecycle state transition.
	ErrInvalidState = errors.New("arandu: invalid state transition")
	// ErrSnapshotChanged indicates work artifacts changed since the checkpoint was saved.
	ErrSnapshotChanged = errors.New("arandu: snapshot changed")
	// ErrLeaseHeld indicates another worker currently holds a valid lease.
	ErrLeaseHeld = errors.New("arandu: lease held")
	// ErrAttemptsExhausted indicates a durable run exhausted its retry budget.
	ErrAttemptsExhausted = errors.New("arandu: attempts exhausted")
)
