package authmw

import (
	"net/http"

	"github.com/urupedev/arandu/v2/infra/httperror"
)

func RequireOrganization(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		organizationID := GetOrganizationID(r.Context())
		if organizationID == "" {
			httperror.SendError(w, "ORGANIZATION_REQUIRED", "Organization ID not found in token", http.StatusUnauthorized)
			return
		}
		next.ServeHTTP(w, r)
	})
}
