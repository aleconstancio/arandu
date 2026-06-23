package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/aleconstancio/thoth/apps/thoth-api/repository"
	"github.com/aleconstancio/thoth/apps/thoth-api/service"
	"github.com/aleconstancio/thoth/infra/auth"
)

type handlerMockAuthRepo struct {
	loginUser *repository.UserRow
	organizations   []repository.OrganizationRow
	role      string
}

func (m *handlerMockAuthRepo) GetUserByEmail(_ context.Context, email string) (*repository.UserRow, error) {
	return m.loginUser, nil
}

func (m *handlerMockAuthRepo) ListOrganizationsForUser(_ context.Context, userID string) ([]repository.OrganizationRow, error) {
	return m.organizations, nil
}

func (m *handlerMockAuthRepo) UserInOrganization(_ context.Context, userID, organizationID string) (string, error) {
	return m.role, nil
}

func (m *handlerMockAuthRepo) CreateSession(_ context.Context, sessionID, userID, organizationID, token string, expiresAt time.Time) error {
	return nil
}

func (m *handlerMockAuthRepo) GetSessionByToken(_ context.Context, token string) (*repository.SessionRow, error) {
	return nil, nil
}

func (m *handlerMockAuthRepo) GetUser(_ context.Context, userID string) (*repository.UserRow, error) {
	return m.loginUser, nil
}

func (m *handlerMockAuthRepo) DeleteSession(_ context.Context, token string) error {
	return nil
}

func TestHealthEndpoint(t *testing.T) {
	req := httptest.NewRequest("GET", "/health", nil)
	w := httptest.NewRecorder()

	h := &Handler{}
	h.Health(w, req)

	resp := w.Result()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}
}

func TestLogin_InvalidBody(t *testing.T) {
	hash, _ := auth.HashPassword("pass123")
	repo := &handlerMockAuthRepo{
		loginUser: &repository.UserRow{ID: "u1", Email: "test@test.com", PasswordHash: hash},
		organizations:   []repository.OrganizationRow{{ID: "t1", Name: "Test", Slug: "test"}},
		role:      "admin",
	}
	authSvc := service.NewAuthService(repo, []byte("test-secret-key-32-chars-long!!"))
	h := New(Config{AuthService: authSvc})

	body := bytes.NewReader([]byte(`{invalid json`))
	req := httptest.NewRequest("POST", "/auth/login", body)
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	h.Login(w, req)

	resp := w.Result()
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", resp.StatusCode)
	}
}

func TestLogin_InvalidEmail(t *testing.T) {
	hash, _ := auth.HashPassword("pass123")
	repo := &handlerMockAuthRepo{
		loginUser: &repository.UserRow{ID: "u1", Email: "test@test.com", PasswordHash: hash},
		organizations:   []repository.OrganizationRow{{ID: "t1", Name: "Test", Slug: "test"}},
		role:      "admin",
	}
	authSvc := service.NewAuthService(repo, []byte("test-secret-key-32-chars-long!!"))
	h := New(Config{AuthService: authSvc})

	payload, _ := json.Marshal(service.LoginRequest{Email: "invalid", Password: "pass123"})
	req := httptest.NewRequest("POST", "/auth/login", bytes.NewReader(payload))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	h.Login(w, req)

	resp := w.Result()
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", resp.StatusCode)
	}
}

func TestLogin_Success(t *testing.T) {
	hash, _ := auth.HashPassword("pass123")
	repo := &handlerMockAuthRepo{
		loginUser: &repository.UserRow{ID: "u1", Email: "test@test.com", Name: "Test", PasswordHash: hash},
		organizations:   []repository.OrganizationRow{{ID: "t1", Name: "Test Organization", Slug: "test"}},
		role:      "admin",
	}
	authSvc := service.NewAuthService(repo, []byte("test-secret-key-32-chars-long!!"))
	h := New(Config{AuthService: authSvc})

	payload, _ := json.Marshal(service.LoginRequest{Email: "test@test.com", Password: "pass123"})
	req := httptest.NewRequest("POST", "/auth/login", bytes.NewReader(payload))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	h.Login(w, req)

	resp := w.Result()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}

	var loginResp service.LoginResponse
	if err := json.NewDecoder(resp.Body).Decode(&loginResp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if loginResp.Token == "" {
		t.Fatal("expected non-empty token")
	}
	if loginResp.User.Email != "test@test.com" {
		t.Fatalf("expected test@test.com, got %s", loginResp.User.Email)
	}
}
