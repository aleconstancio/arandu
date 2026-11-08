package run

import "errors"

var (
	// ErrRunNotFound is returned when a run does not exist for the tenant.
	ErrRunNotFound = errors.New("run not found")

	// ErrCheckpointNotFound is returned when a run has no checkpoints.
	ErrCheckpointNotFound = errors.New("checkpoint not found")

	// ErrInvalidRequest is returned when a required field is missing or malformed.
	ErrInvalidRequest = errors.New("invalid run request")

	// ErrInvalidStatus is returned for an undefined run status.
	ErrInvalidStatus = errors.New("invalid run status")

	// ErrInvalidTransition is returned when the state machine forbids a change.
	ErrInvalidTransition = errors.New("invalid run transition")

	// ErrRunTerminal is returned when an operation needs a non-final run.
	ErrRunTerminal = errors.New("run is terminal")

	// ErrLeaseRequired is returned when a transition tries to enter running
	// without claiming a lease.
	ErrLeaseRequired = errors.New("run lease required")

	// ErrLeaseHeld is returned when another owner holds an unexpired lease.
	ErrLeaseHeld = errors.New("run lease held by another owner")

	// ErrInvalidLease is returned when a lease owner or TTL is missing.
	ErrInvalidLease = errors.New("invalid run lease")

	// ErrAttemptsExhausted is returned when a run used its whole retry budget.
	ErrAttemptsExhausted = errors.New("run attempts exhausted")

	// ErrSnapshotChanged is returned when resume detects changed work or a
	// checkpoint the caller did not expect.
	ErrSnapshotChanged = errors.New("run snapshot changed")

	// ErrIdempotencyConflict is returned when a key is reused with a different
	// request.
	ErrIdempotencyConflict = errors.New("idempotency key reused with different request")

	// ErrInvalidCheckpoint is returned when checkpoint input is inconsistent.
	ErrInvalidCheckpoint = errors.New("invalid run checkpoint")

	// ErrInvalidEvent is returned when an event has no type.
	ErrInvalidEvent = errors.New("invalid run event")
)
