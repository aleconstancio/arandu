package security

import (
	"net/http"

	"github.com/urupedev/arandu/v2/infra/httperror"
)

type RequestIDFunc func() string

func isValidRequestID(id string) bool {
	if len(id) == 0 || len(id) > 128 {
		return false
	}
	for _, c := range id {
		if !((c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '-' || c == '_') {
			return false
		}
	}
	return true
}

func Headers(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
		w.Header().Set("X-Permitted-Cross-Domain-Policies", "none")
		w.Header().Set("Cross-Origin-Resource-Policy", "same-origin")
		w.Header().Set("X-DNS-Prefetch-Control", "off")
		w.Header().Set("Cache-Control", "no-store, max-age=0")
		// SEC-004: HSTS preload commitment.
		// The "preload" directive means this domain will be submitted to browser HSTS preload
		// lists (e.g. hstspreload.org). Once included, removal requires significant effort and
		// coordination with browser vendors. This also implies ALL subdomains must use HTTPS.
		// Verify this commitment is intentional before enabling in production.
		w.Header().Set("Strict-Transport-Security", "max-age=63072000; includeSubDomains; preload")

		// SEC-003: CSP unsafe-inline compromise.
		// The 'unsafe-inline' directive for both script-src and style-src is a known security
		// trade-off required by the application's inline scripts and styles. This weakens XSS
		// protections and should be migrated to nonces or hashes for stronger defense. The
		// current policy is acceptable for initial deployment but should be hardened before
		// production use.
		w.Header().Set("Content-Security-Policy", "default-src 'self'; script-src 'self' 'unsafe-inline'; style-src 'self' 'unsafe-inline' https://fonts.googleapis.com; font-src 'self' https://fonts.gstatic.com; img-src 'self' data:; connect-src 'self' ws: wss:;")
		w.Header().Set("Permissions-Policy", "camera=(), microphone=(), geolocation=()")
		next.ServeHTTP(w, r)
	})
}

func RequestID(newID RequestIDFunc) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			reqID := r.Header.Get("X-Request-ID")
			if !isValidRequestID(reqID) {
				if newID != nil {
					reqID = newID()
				} else {
					reqID = ""
				}
			}
			if reqID != "" {
				w.Header().Set("X-Request-ID", reqID)
				r = r.WithContext(httperror.WithRequestID(r.Context(), reqID))
			}
			next.ServeHTTP(w, r)
		})
	}
}
