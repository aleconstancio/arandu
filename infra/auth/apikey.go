package auth

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"net/http"

	"github.com/aleconstancio/thoth/util/ctxutil"
	"github.com/aleconstancio/thoth/util/httperror"
)

const orgIDKey = "auth.org_id"

// WithOrganizationID stores the organization ID in the context (used by API key auth).
func WithOrganizationID(ctx context.Context, orgID string) context.Context {
	return ctxutil.WithValue(ctx, orgIDKey, orgID)
}

// OrganizationIDFromContext extracts the organization ID stored by API key auth.
// Returns empty string if not present.
func OrganizationIDFromContext(ctx context.Context) string {
	id, _ := ctxutil.GetValue[string](ctx, orgIDKey)
	return id
}

// APIKeyAuth returns HTTP middleware that validates a Bearer API key by hashing
// it and looking it up in the api_keys table. On success it injects the
// organization ID into the request context.
func APIKeyAuth(db *sql.DB) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			token := extractBearerToken(r)
			if token == "" {
				httperror.SendError(w, "AUTH_REQUIRED", "Missing authorization header", http.StatusUnauthorized)
				return
			}

			hash := sha256.Sum256([]byte(token))
			keyHash := hex.EncodeToString(hash[:])

			var orgID string
			err := db.QueryRowContext(r.Context(),
				`SELECT organization_id FROM api_keys WHERE key_hash = $1`,
				keyHash,
			).Scan(&orgID)
			if err != nil {
				httperror.SendError(w, "INVALID_API_KEY", "Invalid API key", http.StatusUnauthorized)
				return
			}

			ctx := WithOrganizationID(r.Context(), orgID)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func extractBearerToken(r *http.Request) string {
	authHeader := r.Header.Get("Authorization")
	if authHeader == "" {
		return ""
	}
	prefix := "Bearer "
	if len(authHeader) > len(prefix) && authHeader[:len(prefix)] == prefix {
		return authHeader[len(prefix):]
	}
	return ""
}
