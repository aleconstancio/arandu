package permission

import "errors"

var ErrPermissionDenied = errors.New("permission denied")

// PermissionMode controls how tool permissions are handled.
type PermissionMode string

const (
	// ModeAlwaysAsk requires approval for every dangerous operation.
	ModeAlwaysAsk PermissionMode = "always_ask"
	// ModeAutoApproveReadOnly auto-approves read-only operations.
	ModeAutoApproveReadOnly PermissionMode = "auto_approve_read_only"
	// ModeAutoApproveSession auto-approves all operations for a session.
	ModeAutoApproveSession PermissionMode = "auto_approve_session"
	// ModeDisabled disables permission checks entirely.
	ModeDisabled PermissionMode = "disabled"
)

// Request represents a permission request for a tool operation.
type Request struct {
	ID          string `json:"id"`
	SessionID   string `json:"session_id"`
	ToolName    string `json:"tool_name"`
	Action      string `json:"action"`
	Description string `json:"description"`
	Path        string `json:"path,omitempty"`
	ReadOnly    bool   `json:"read_only"`
}

// Service manages tool permission requests and approvals.
type Service interface {
	// Request blocks until the permission is granted or denied.
	// Returns true if granted, false if denied.
	Request(ctx interface{}, req Request) bool
	// GrantSession approves all future requests for a session.
	GrantSession(sessionID string)
	// IsSessionAutoApproved returns true if a session has auto-approval.
	IsSessionAutoApproved(sessionID string) bool
}
