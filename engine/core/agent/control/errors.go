package control

import "errors"

var (
	// ErrTenantRequired reports a call without a tenant in its context.
	ErrTenantRequired = errors.New("control: tenant is required")
	// ErrUnknownTool reports a tool name outside the bounded control surface.
	ErrUnknownTool = errors.New("control: unknown tool")
	// ErrInvalidInput reports malformed, missing or unknown tool arguments.
	ErrInvalidInput = errors.New("control: invalid input")
	// ErrForbiddenPayload reports payload content that asks for a forbidden
	// operation such as a shell command, URL or approval action.
	ErrForbiddenPayload = errors.New("control: forbidden payload operation")
	// ErrReservedKind reports a run or routine kind reserved by the hard
	// limits: approve, sign, file, delete, shell, exec or URL operations.
	ErrReservedKind = errors.New("control: reserved run kind")
	// ErrKindNotAllowed reports a kind outside the host allow-list.
	ErrKindNotAllowed = errors.New("control: run kind is not allowed")
	// ErrPolicyRequired reports a mutating call without an Authorizer.
	ErrPolicyRequired = errors.New("control: policy hook is required")
	// ErrPolicyDenied reports an action rejected by the Authorizer.
	ErrPolicyDenied = errors.New("control: action denied by policy")
	// ErrAuditRequired reports a mutating call without an Auditor.
	ErrAuditRequired = errors.New("control: audit hook is required")
	// ErrAuditFailed reports an Auditor failure. Mutating calls abort before
	// the side effect when the attempt cannot be audited.
	ErrAuditFailed = errors.New("control: audit hook failed")
	// ErrNotConfigured reports a tool whose injected dependency is nil.
	ErrNotConfigured = errors.New("control: dependency is not configured")
	// ErrTenantMismatch reports a dependency returning data for another tenant.
	ErrTenantMismatch = errors.New("control: tenant mismatch")
	// ErrInvalidResult reports a dependency returning inconsistent metadata.
	ErrInvalidResult = errors.New("control: invalid dependency result")
	// ErrLimitExceeded reports an input above a configured bound.
	ErrLimitExceeded = errors.New("control: limit exceeded")
	// ErrInvalidSchedule reports an unsupported or malformed routine schedule.
	ErrInvalidSchedule = errors.New("control: invalid routine schedule")
)
