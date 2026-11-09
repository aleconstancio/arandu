package control

import (
	"context"
	"time"
)

// Action identifies one bounded control operation. Action values are also the
// tool names exposed to the model.
type Action string

const (
	ActionListRuns             Action = "list_runs"
	ActionStartRun             Action = "start_run"
	ActionFollowUpRun          Action = "follow_up_run"
	ActionCancelRun            Action = "cancel_run"
	ActionScheduleRoutine      Action = "schedule_routine"
	ActionListRoutines         Action = "list_routines"
	ActionInspectUsage         Action = "inspect_usage"
	ActionReadProjectKnowledge Action = "read_project_knowledge"
)

// Tool names exposed by the control surface.
const (
	ToolListRuns             = string(ActionListRuns)
	ToolStartRun             = string(ActionStartRun)
	ToolFollowUpRun          = string(ActionFollowUpRun)
	ToolCancelRun            = string(ActionCancelRun)
	ToolScheduleRoutine      = string(ActionScheduleRoutine)
	ToolListRoutines         = string(ActionListRoutines)
	ToolInspectUsage         = string(ActionInspectUsage)
	ToolReadProjectKnowledge = string(ActionReadProjectKnowledge)
)

// Valid reports whether a is a defined control action.
func (a Action) Valid() bool {
	switch a {
	case ActionListRuns, ActionStartRun, ActionFollowUpRun, ActionCancelRun,
		ActionScheduleRoutine, ActionListRoutines, ActionInspectUsage,
		ActionReadProjectKnowledge:
		return true
	default:
		return false
	}
}

// AuthorizationRequest is the bounded description passed to an Authorizer.
// TenantID always comes from the execution context, never from model input.
// Resource carries the kind, run ID, routine kind or project ID relevant to
// the action.
type AuthorizationRequest struct {
	Action   Action
	TenantID string
	RunID    string
	WorkID   string
	Resource string
	Reason   string
	Mutating bool
}

// Authorizer is the host policy hook. Returning nil allows the action; any
// error denies it. Mutating tools fail closed when no Authorizer is configured.
type Authorizer interface {
	Authorize(ctx context.Context, req *AuthorizationRequest) error
}

// AuthorizerFunc adapts a function to Authorizer.
type AuthorizerFunc func(ctx context.Context, req *AuthorizationRequest) error

// Authorize implements Authorizer.
func (f AuthorizerFunc) Authorize(ctx context.Context, req *AuthorizationRequest) error {
	return f(ctx, req)
}

// AuditOutcome is the phase/result recorded for one call.
type AuditOutcome string

const (
	// AuditAttempt is written before a mutating side effect. A failure to write
	// it aborts the operation.
	AuditAttempt AuditOutcome = "attempt"
	// AuditSucceeded reports a completed call.
	AuditSucceeded AuditOutcome = "succeeded"
	// AuditFailed reports a validation, dependency or execution failure.
	AuditFailed AuditOutcome = "failed"
	// AuditDenied reports a policy denial.
	AuditDenied AuditOutcome = "denied"
)

// AuditEvent is one bounded audit record. It never contains run payloads; it
// includes identifiers, a bounded cancel reason when supplied, and failure
// text.
type AuditEvent struct {
	Action      Action
	TenantID    string
	RunID       string
	ParentRunID string
	WorkID      string
	RoutineID   string
	Resource    string
	Reason      string
	Mutating    bool
	Outcome     AuditOutcome
	Error       string
	At          time.Time
}

// Auditor is the host audit hook. Mutating tools fail closed when no Auditor
// is configured. Audit calls run without the caller's cancellation so a
// canceled request still leaves a trace.
type Auditor interface {
	Record(ctx context.Context, event *AuditEvent) error
}

// AuditorFunc adapts a function to Auditor.
type AuditorFunc func(ctx context.Context, event *AuditEvent) error

// Record implements Auditor.
func (f AuditorFunc) Record(ctx context.Context, event *AuditEvent) error {
	return f(ctx, event)
}

var (
	_ Authorizer = AuthorizerFunc(nil)
	_ Auditor    = AuditorFunc(nil)
)

type tenantContextKey struct{}

// WithTenant binds the authenticated tenant to an execution context. The host
// must set it before invoking a control tool; model arguments can never
// override it.
func WithTenant(ctx context.Context, tenantID string) context.Context {
	return context.WithValue(ctx, tenantContextKey{}, tenantID)
}

// TenantFromContext returns the tenant bound by WithTenant, or an empty string.
func TenantFromContext(ctx context.Context) string {
	if ctx == nil {
		return ""
	}
	tenantID, _ := ctx.Value(tenantContextKey{}).(string)
	return tenantID
}
