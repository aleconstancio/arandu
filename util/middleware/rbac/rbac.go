package rbac

import (
	"context"
	"net/http"

	"github.com/aleconstancio/thoth/go-libs/auth"
	"github.com/aleconstancio/thoth/go-libs/util/httperror"
)

// Constants for common role names. Callers are free to use their own.
const (
	RoleAdmin    = "admin"
	RoleLawyer   = "lawyer"
	RoleReviewer = "reviewer"
	RoleViewer   = "viewer"
	RoleSystem   = "system"
)

// GetRole retrieves the role from context via the stored JWT claims.
// Returns empty string if no claims are present.
func GetRole(ctx context.Context) string {
	if claims := auth.ClaimsFromContext(ctx); claims != nil {
		return claims.Role
	}
	return ""
}

// RequireRole returns middleware that rejects requests unless the caller's role
// (stored in context via auth middleware) is in the allowed list.
func RequireRole(allowedRoles ...string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			role := GetRole(r.Context())
			if role == "" {
				httperror.SendError(w, "ROLE_REQUIRED", "No role assigned", http.StatusForbidden)
				return
			}
			for _, allowed := range allowedRoles {
				if role == allowed {
					next.ServeHTTP(w, r)
					return
				}
			}
			httperror.SendError(w, "FORBIDDEN", "Insufficient permissions", http.StatusForbidden)
		})
	}
}
