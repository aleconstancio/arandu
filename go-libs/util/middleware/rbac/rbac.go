package rbac

import (
	"context"
	"net/http"
)

type contextKey string

const roleKey contextKey = "role"

// Constants for common role names. Callers are free to use their own.
const (
	RoleAdmin    = "admin"
	RoleLawyer   = "lawyer"
	RoleReviewer = "reviewer"
	RoleViewer   = "viewer"
	RoleSystem   = "system"
)

// WithRole stores a role in the context.
func WithRole(ctx context.Context, role string) context.Context {
	return context.WithValue(ctx, roleKey, role)
}

// GetRole retrieves the role from context. Returns empty string if no role set.
func GetRole(ctx context.Context) string {
	if role, ok := ctx.Value(roleKey).(string); ok {
		return role
	}
	return ""
}

// RequireRole returns middleware that rejects requests unless the caller's role
// (stored in context via WithRole) is in the allowed list.
func RequireRole(allowedRoles ...string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			role := GetRole(r.Context())
			if role == "" {
				http.Error(w, `{"code":"ROLE_REQUIRED","message":"No role assigned"}`, http.StatusForbidden)
				return
			}
			for _, allowed := range allowedRoles {
				if role == allowed {
					next.ServeHTTP(w, r)
					return
				}
			}
			http.Error(w, `{"code":"FORBIDDEN","message":"Insufficient permissions"}`, http.StatusForbidden)
		})
	}
}
