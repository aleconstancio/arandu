package auth

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

func TestExtractBearerToken(t *testing.T) {
	tests := []struct {
		name    string
		header  string
		want    string
	}{
		{"valid token", "Bearer my-api-key-123", "my-api-key-123"},
		{"empty header", "", ""},
		{"no bearer prefix", "Token abc", ""},
		{"bearer only", "Bearer ", ""},
		{"case sensitive prefix", "bearer abc", ""},
		{"extra spaces", "Bearer  abc", " abc"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := httptest.NewRequest(http.MethodGet, "/", nil)
			if tt.header != "" {
				r.Header.Set("Authorization", tt.header)
			}
			got := extractBearerToken(r)
			if got != tt.want {
				t.Errorf("extractBearerToken() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestWithOrganizationID(t *testing.T) {
	ctx := context.Background()
	ctx = WithOrganizationID(ctx, "org_123")

	if got := OrganizationIDFromContext(ctx); got != "org_123" {
		t.Errorf("OrganizationIDFromContext() = %q, want %q", got, "org_123")
	}
}

func TestOrganizationIDFromContextMissing(t *testing.T) {
	ctx := context.Background()
	if got := OrganizationIDFromContext(ctx); got != "" {
		t.Errorf("OrganizationIDFromContext() = %q, want empty string", got)
	}
}

func TestAPIKeyAuthSuccess(t *testing.T) {
	apiKey := "test-api-key-abc"
	hash := sha256.Sum256([]byte(apiKey))
	keyHash := hex.EncodeToString(hash[:])

	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer db.Close()

	rows := sqlmock.NewRows([]string{"organization_id"}).AddRow("org_456")
	mock.ExpectQuery(`SELECT organization_id FROM api_keys WHERE key_hash = \$1`).
		WithArgs(keyHash).
		WillReturnRows(rows)

	inner := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		orgID := OrganizationIDFromContext(r.Context())
		w.Header().Set("X-Org-ID", orgID)
		w.WriteHeader(http.StatusOK)
	})

	handler := APIKeyAuth(db)(inner)

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	req.Header.Set("Authorization", "Bearer test-api-key-abc")
	w := httptest.NewRecorder()

	handler.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("status = %d, want %d", w.Code, http.StatusOK)
	}
	if w.Header().Get("X-Org-ID") != "org_456" {
		t.Errorf("org ID in context = %q, want %q", w.Header().Get("X-Org-ID"), "org_456")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestAPIKeyAuthMissingHeader(t *testing.T) {
	db, _, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer db.Close()

	called := false
	inner := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
	})

	handler := APIKeyAuth(db)(inner)

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	w := httptest.NewRecorder()

	handler.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("status = %d, want %d", w.Code, http.StatusUnauthorized)
	}
	if called {
		t.Error("inner handler should not be called on missing header")
	}
}

func TestAPIKeyAuthInvalidKey(t *testing.T) {
	apiKey := "wrong-key"
	hash := sha256.Sum256([]byte(apiKey))
	keyHash := hex.EncodeToString(hash[:])

	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer db.Close()

	mock.ExpectQuery(`SELECT organization_id FROM api_keys WHERE key_hash = \$1`).
		WithArgs(keyHash).
		WillReturnRows(sqlmock.NewRows([]string{"organization_id"}))

	inner := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Error("inner handler should not be called on invalid key")
	})

	handler := APIKeyAuth(db)(inner)

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	req.Header.Set("Authorization", "Bearer wrong-key")
	w := httptest.NewRecorder()

	handler.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("status = %d, want %d", w.Code, http.StatusUnauthorized)
	}
}

func TestAPIKeyAuthErrorResponse(t *testing.T) {
	db, _, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer db.Close()

	inner := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {})

	handler := APIKeyAuth(db)(inner)

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	w := httptest.NewRecorder()

	handler.ServeHTTP(w, req)

	var body struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	}
	if err := json.NewDecoder(w.Body).Decode(&body); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if body.Code != "AUTH_REQUIRED" {
		t.Errorf("error code = %q, want %q", body.Code, "AUTH_REQUIRED")
	}
}
