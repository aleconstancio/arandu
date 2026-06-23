package permission

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"

	"github.com/aleconstancio/thoth/core/gateway"
	"github.com/aleconstancio/thoth/providers/llmiface"
)

// contextKey is used to pass session ID through context.
type contextKey string

const SessionIDKey contextKey = "session_id"

// WithSessionID adds a session ID to the context.
func WithSessionID(ctx context.Context, sessionID string) context.Context {
	return context.WithValue(ctx, SessionIDKey, sessionID)
}

// SessionIDFromContext extracts the session ID from context.
func SessionIDFromContext(ctx context.Context) string {
	v, _ := ctx.Value(SessionIDKey).(string)
	return v
}

// PermissionMiddleware wraps a ToolExecutor and checks permissions before execution.
type PermissionMiddleware struct {
	inner  gateway.ToolExecutor
	svc    Service
	logger *slog.Logger
}

// NewPermissionMiddleware creates a middleware that checks permissions.
func NewPermissionMiddleware(inner gateway.ToolExecutor, svc Service, logger *slog.Logger) *PermissionMiddleware {
	if logger == nil {
		logger = slog.Default()
	}
	return &PermissionMiddleware{
		inner:  inner,
		svc:    svc,
		logger: logger,
	}
}

func (m *PermissionMiddleware) ExecuteTool(ctx context.Context, call llmiface.ToolCall) (llmiface.ToolResult, error) {
	sessionID := SessionIDFromContext(ctx)
	isReadOnly := isReadOnlyTool(call.Function.Name)

	req := Request{
		SessionID:   sessionID,
		ToolName:    call.Function.Name,
		Action:      classifyActionName(call.Function.Name, isReadOnly),
		Description: fmt.Sprintf("Execute tool: %s", call.Function.Name),
		ReadOnly:    isReadOnly,
	}

	if !m.svc.Request(ctx, req) {
		m.logger.Warn("permission denied",
			"tool", call.Function.Name,
			"session", sessionID,
		)
		return llmiface.ToolResult{
			Output:  marshalOrError("permission denied by user"),
			IsError: true,
		}, nil
	}

	return m.inner.ExecuteTool(ctx, call)
}

// isReadOnlyTool returns true for tools that only read data.
func isReadOnlyTool(name string) bool {
	switch name {
	case "glob", "grep", "ls", "view", "diagnostics", "read_file":
		return true
	case "bash":
		// Bash read-only check is done at execution time with command analysis
		return false
	default:
		return false
	}
}

func classifyActionName(toolName string, readOnly bool) string {
	if readOnly {
		return "read"
	}
	return "execute"
}

func marshalOrError(v any) json.RawMessage {
	raw, err := json.Marshal(v)
	if err != nil {
		return json.RawMessage(`"marshal error"`)
	}
	return raw
}
