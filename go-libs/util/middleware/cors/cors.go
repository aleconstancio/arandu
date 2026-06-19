package cors

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/aleconstancio/thoth/go-libs/util/httperror"
)

// ErrOriginNotAllowed is returned when a request origin is not in the allowed list.
var ErrOriginNotAllowed = fmt.Errorf("cors: origin not allowed")

type Options struct {
	AllowedOrigins   []string
	AllowedMethods   []string
	AllowedHeaders   []string
	AllowCredentials bool
	MaxAge           int
}

func DefaultOptions() Options {
	return Options{
		AllowedOrigins:   nil,
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Authorization", "Content-Type", "X-Request-ID", "Last-Event-ID", "Accept"},
		AllowCredentials: true,
		MaxAge:           86400,
	}
}

func Middleware(opts Options) func(http.Handler) http.Handler {
	allowedMethods := strings.Join(opts.AllowedMethods, ", ")
	allowedHeaders := strings.Join(opts.AllowedHeaders, ", ")
	maxAge := strconv.Itoa(opts.MaxAge)
	originSet := make(map[string]bool, len(opts.AllowedOrigins))
	for _, origin := range opts.AllowedOrigins {
		originSet[strings.TrimRight(origin, "/")] = true
	}

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Vary", "Origin")
			reqOrigin := r.Header.Get("Origin")
			if reqOrigin == "" {
				next.ServeHTTP(w, r)
				return
			}
			reqOrigin = strings.TrimRight(reqOrigin, "/")
			var allowedOrigin string
			if originSet[reqOrigin] {
				allowedOrigin = reqOrigin
			}
			if allowedOrigin == "" {
				httperror.SendError(w, "CORS_DENIED", fmt.Sprintf("Origin %q not allowed", reqOrigin), http.StatusForbidden)
				return
			}
			w.Header().Set("Access-Control-Allow-Origin", allowedOrigin)
			w.Header().Set("Access-Control-Allow-Methods", allowedMethods)
			w.Header().Set("Access-Control-Allow-Headers", allowedHeaders)
			w.Header().Set("Access-Control-Max-Age", maxAge)
			if opts.AllowCredentials {
				w.Header().Set("Access-Control-Allow-Credentials", "true")
			}
			if r.Method == http.MethodOptions {
				w.WriteHeader(http.StatusNoContent)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
