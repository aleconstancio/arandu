package rbac

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/aleconstancio/thoth/go-libs/auth"
)

func TestWithAndGetRole(t *testing.T) {
	claims := &auth.Claims{Role: "admin"}
	ctx := auth.WithClaims(t.Context(), claims)
	role := GetRole(ctx)
	if role != "admin" {
		t.Errorf("GetRole = %q, want %q", role, "admin")
	}
}

func TestGetRoleEmpty(t *testing.T) {
	role := GetRole(t.Context())
	if role != "" {
		t.Errorf("GetRole = %q, want empty", role)
	}
}

func TestRequireRoleAllows(t *testing.T) {
	handler := RequireRole("admin", "reviewer")(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	w := httptest.NewRecorder()
	r := httptest.NewRequest("GET", "/", nil)
	r = r.WithContext(auth.WithClaims(r.Context(), &auth.Claims{Role: "admin"}))
	handler.ServeHTTP(w, r)

	if w.Code != http.StatusOK {
		t.Errorf("status = %d, want 200", w.Code)
	}
}

func TestRequireRoleBlocksWrongRole(t *testing.T) {
	handler := RequireRole("admin")(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	w := httptest.NewRecorder()
	r := httptest.NewRequest("GET", "/", nil)
	r = r.WithContext(auth.WithClaims(r.Context(), &auth.Claims{Role: "viewer"}))
	handler.ServeHTTP(w, r)

	if w.Code != http.StatusForbidden {
		t.Errorf("status = %d, want 403", w.Code)
	}
}

func TestRequireRoleBlocksNoRole(t *testing.T) {
	handler := RequireRole("admin")(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	w := httptest.NewRecorder()
	r := httptest.NewRequest("GET", "/", nil)
	handler.ServeHTTP(w, r)

	if w.Code != http.StatusForbidden {
		t.Errorf("status = %d, want 403", w.Code)
	}
}
