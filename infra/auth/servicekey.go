package auth

import (
	"crypto/subtle"
	"net/http"

	"github.com/urupedev/arandu/v2/infra/httperror"
)

// ServiceKeyAuth returns HTTP middleware that validates a static API key
// from the X-Service-Key header. Used for internal service-to-service auth.
func ServiceKeyAuth(expectedKey string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			key := r.Header.Get("X-Service-Key")
			if key == "" || subtle.ConstantTimeCompare([]byte(key), []byte(expectedKey)) != 1 {
				httperror.SendError(w, "INVALID_SERVICE_KEY", "Invalid service key", http.StatusUnauthorized)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
