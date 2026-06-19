package authmw

import (
	"net/http"

	"github.com/aleconstancio/thoth/go-libs/util/httperror"
)

func RequireTenant(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		tenantID := GetTenantID(r.Context())
		if tenantID == "" {
			httperror.SendError(w, "TENANT_REQUIRED", "Tenant ID not found in token", http.StatusUnauthorized)
			return
		}
		next.ServeHTTP(w, r)
	})
}
