package rbac

import (
	"net/http"

	"github.com/urupedev/arandu/v2/infra/httperror"
	authmw "github.com/urupedev/arandu/v2/infra/middleware/auth"
)

// Constants for common role names. Callers are free to use their own.
const (
	RoleAdmin  = "admin"
	RoleSystem = "system"
)

// RequireRole returns middleware that rejects requests unless the caller's role
// (stored in context via auth middleware) is in the allowed list.
func RequireRole(allowedRoles ...string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			role := authmw.GetRole(r.Context())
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
