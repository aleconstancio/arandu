package authmw

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/aleconstancio/thoth/infra/auth"
)

func TestAuthAllowsValidToken(t *testing.T) {
	secret := []byte("test-secret-32-chars-long-for-hmac!!")
	claims := auth.NewClaims("user1", "organization1", "admin")
	token, err := auth.GenerateToken(claims, secret)
	if err != nil {
		t.Fatal(err)
	}

	handler := Auth(secret)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		uid := GetUserID(r.Context())
		tid := GetOrganizationID(r.Context())
		if uid != "user1" {
			t.Errorf("UserID = %q, want %q", uid, "user1")
		}
		if tid != "organization1" {
			t.Errorf("OrganizationID = %q, want %q", tid, "organization1")
		}
		w.WriteHeader(http.StatusOK)
	}))

	w := httptest.NewRecorder()
	r := httptest.NewRequest("GET", "/", nil)
	r.Header.Set("Authorization", "Bearer "+token)
	handler.ServeHTTP(w, r)

	if w.Code != http.StatusOK {
		t.Errorf("status = %d, want 200", w.Code)
	}
}

func TestAuthRejectsMissingHeader(t *testing.T) {
	handler := Auth([]byte("secret"))(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	w := httptest.NewRecorder()
	r := httptest.NewRequest("GET", "/", nil)
	handler.ServeHTTP(w, r)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("status = %d, want 401", w.Code)
	}
}

func TestAuthRejectsInvalidToken(t *testing.T) {
	handler := Auth([]byte("secret"))(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	w := httptest.NewRecorder()
	r := httptest.NewRequest("GET", "/", nil)
	r.Header.Set("Authorization", "Bearer invalidtoken")
	handler.ServeHTTP(w, r)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("status = %d, want 401", w.Code)
	}
}

func TestGetUserIDEmptyContext(t *testing.T) {
	if uid := GetUserID(context.Background()); uid != "" {
		t.Errorf("expected empty, got %q", uid)
	}
}

func TestGetOrganizationIDEmptyContext(t *testing.T) {
	if tid := GetOrganizationID(context.Background()); tid != "" {
		t.Errorf("expected empty, got %q", tid)
	}
}

func TestGetRoleEmptyContext(t *testing.T) {
	if role := GetRole(context.Background()); role != "" {
		t.Errorf("expected empty, got %q", role)
	}
}

func TestAuthExtractsRole(t *testing.T) {
	secret := []byte("test-secret-32-chars-long-for-hmac!!")
	claims := auth.NewClaims("user1", "organization1", "admin")
	token, err := auth.GenerateToken(claims, secret)
	if err != nil {
		t.Fatal(err)
	}

	handler := Auth(secret)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		role := GetRole(r.Context())
		if role != "admin" {
			t.Errorf("Role = %q, want %q", role, "admin")
		}
		w.WriteHeader(http.StatusOK)
	}))

	w := httptest.NewRecorder()
	r := httptest.NewRequest("GET", "/", nil)
	r.Header.Set("Authorization", "Bearer "+token)
	handler.ServeHTTP(w, r)

	if w.Code != http.StatusOK {
		t.Errorf("status = %d, want 200", w.Code)
	}
}

func TestAuthTokenFromQueryParam(t *testing.T) {
	secret := []byte("test-secret-32-chars-long-for-hmac!!")
	claims := auth.NewClaims("sse_user", "sse_organization", "viewer")
	token, err := auth.GenerateToken(claims, secret)
	if err != nil {
		t.Fatal(err)
	}

	handler := Auth(secret)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		uid := GetUserID(r.Context())
		if uid != "sse_user" {
			t.Errorf("UserID = %q, want %q", uid, "sse_user")
		}
		w.WriteHeader(http.StatusOK)
	}))

	w := httptest.NewRecorder()
	r := httptest.NewRequest("GET", "/stream?token="+token, nil)
	handler.ServeHTTP(w, r)

	if w.Code != http.StatusOK {
		t.Errorf("status = %d, want 200", w.Code)
	}
}
