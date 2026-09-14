package permission

import (
	"context"
	"errors"
)

var ErrPermissionDenied = errors.New("permission denied")

// PermissionMode controls how tool permissions are handled.
type PermissionMode string

const (
	ModeAlwaysAsk           PermissionMode = "always_ask"
	ModeAutoApproveReadOnly PermissionMode = "auto_approve_read_only"
	ModeAutoApproveSession  PermissionMode = "auto_approve_session"
	ModeDisabled            PermissionMode = "disabled"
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
	Request(ctx context.Context, req Request) bool
	GrantSession(sessionID string)
	IsSessionAutoApproved(sessionID string) bool
}
