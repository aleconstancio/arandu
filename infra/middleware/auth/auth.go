package authmw

import (
	"context"
	"net/http"

	"github.com/urupedev/arandu/v2/infra/auth"
	"github.com/urupedev/arandu/v2/infra/httperror"
)

// Auth returns HTTP middleware that validates a Bearer JWT token and injects
// the parsed claims (user_id, organization_id, role) into the request context.
// The token is extracted from the Authorization header (Bearer <token>) or
// the "token" query parameter (for SSE EventSource compatibility).
// If the token is missing or invalid, it responds with 401 Unauthorized.
func Auth(jwtSecret []byte) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			tokenString := extractToken(r)
			if tokenString == "" {
				httperror.SendError(w, "AUTH_REQUIRED", "Missing authorization header", http.StatusUnauthorized)
				return
			}

			claims, err := auth.ValidateToken(tokenString, jwtSecret)
			if err != nil {
				httperror.SendError(w, "INVALID_TOKEN", "Invalid or expired token", http.StatusUnauthorized)
				return
			}

			ctx := auth.WithClaims(r.Context(), claims)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func extractToken(r *http.Request) string {
	// 1. Authorization header (Bearer <token>)
	if authHeader := r.Header.Get("Authorization"); authHeader != "" {
		prefix := "Bearer "
		if len(authHeader) > len(prefix) && authHeader[:len(prefix)] == prefix {
			return authHeader[len(prefix):]
		}
	}
	// 2. Query parameter (for SSE EventSource compatibility)
	if token := r.URL.Query().Get("token"); token != "" {
		return token
	}
	// 3. Cookie (for browser-based auth)
	if cookie, err := r.Cookie("access_token"); err == nil && cookie.Value != "" {
		return cookie.Value
	}
	return ""
}

// GetUserID extracts the authenticated user ID from the context.
func GetUserID(ctx context.Context) string {
	if claims := auth.ClaimsFromContext(ctx); claims != nil {
		return claims.UserID
	}
	return ""
}

// GetOrganizationID extracts the organization ID from the context.
func GetOrganizationID(ctx context.Context) string {
	if claims := auth.ClaimsFromContext(ctx); claims != nil {
		return claims.OrganizationID
	}
	return ""
}

// GetRole extracts the role from the context.
func GetRole(ctx context.Context) string {
	if claims := auth.ClaimsFromContext(ctx); claims != nil {
		return claims.Role
	}
	return ""
}


