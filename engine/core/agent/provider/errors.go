package provider

import "errors"

var (
	// ErrInvalidInstance reports an instance descriptor that cannot be registered.
	ErrInvalidInstance = errors.New("provider: invalid instance")
	// ErrDuplicateInstance reports an instance ID already present in a registry.
	ErrDuplicateInstance = errors.New("provider: duplicate instance")
	// ErrUnknownInstance reports an instance ID absent from a registry.
	ErrUnknownInstance = errors.New("provider: unknown instance")
	// ErrInvalidCapabilities reports a malformed capability declaration.
	ErrInvalidCapabilities = errors.New("provider: invalid capabilities")
	// ErrCapabilityUnsupported reports a feature the instance does not declare.
	ErrCapabilityUnsupported = errors.New("provider: capability unsupported")
	// ErrInvalidFeature reports an unknown feature name.
	ErrInvalidFeature = errors.New("provider: unknown feature")
	// ErrInvalidAuthMode reports an unknown authentication mode.
	ErrInvalidAuthMode = errors.New("provider: unknown auth mode")
	// ErrAuthModeUnsupported reports an auth mode the instance does not declare.
	ErrAuthModeUnsupported = errors.New("provider: auth mode unsupported")
	// ErrAuthPending reports an auth flow already in progress.
	ErrAuthPending = errors.New("provider: auth already pending")
	// ErrAlreadyAuthorized reports a setup attempt on an authorized instance.
	ErrAlreadyAuthorized = errors.New("provider: auth already authorized")
	// ErrAuthNotPending reports completion of an auth flow that never started.
	ErrAuthNotPending = errors.New("provider: auth not pending")
	// ErrAuthRequired reports an operation that needs an explicit setup first.
	ErrAuthRequired = errors.New("provider: auth required")
	// ErrInvalidAuthState reports an auth state outside the protocol state machine.
	ErrInvalidAuthState = errors.New("provider: invalid auth state")
)

// UnsupportedError identifies the instance and feature that failed a capability
// gate. It matches ErrCapabilityUnsupported with errors.Is.
type UnsupportedError struct {
	Instance InstanceID
	Feature  Feature
}

func (e *UnsupportedError) Error() string {
	return "provider " + string(e.Instance) + " does not support " + string(e.Feature)
}

// Is lets errors.Is(err, ErrCapabilityUnsupported) succeed for a typed gate failure.
func (e *UnsupportedError) Is(target error) bool {
	return target == ErrCapabilityUnsupported
}
