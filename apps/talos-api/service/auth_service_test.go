package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/aleconstancio/talos/apps/talos-api/repository"
	"github.com/aleconstancio/talos/infra/auth"
)

type mockAuthRepo struct {
	repository.AuthRepository
	users    map[string]*repository.UserRow
	sessions map[string]*repository.SessionRow
	organizations  map[string][]repository.OrganizationRow
	roles    map[string]string
}

func newMockAuthRepo() *mockAuthRepo {
	return &mockAuthRepo{
		users:    make(map[string]*repository.UserRow),
		sessions: make(map[string]*repository.SessionRow),
		organizations:  make(map[string][]repository.OrganizationRow),
		roles:    make(map[string]string),
	}
}

func (m *mockAuthRepo) GetUserByEmail(_ context.Context, email string) (*repository.UserRow, error) {
	for _, u := range m.users {
		if u.Email == email {
			return u, nil
		}
	}
	return nil, nil
}

func (m *mockAuthRepo) ListOrganizationsForUser(_ context.Context, userID string) ([]repository.OrganizationRow, error) {
	return m.organizations[userID], nil
}

func (m *mockAuthRepo) UserInOrganization(_ context.Context, userID, organizationID string) (string, error) {
	return m.roles[userID+":"+organizationID], nil
}

func (m *mockAuthRepo) CreateSession(_ context.Context, sessionID, userID, organizationID, token string, expiresAt time.Time) error {
	m.sessions[sessionID] = &repository.SessionRow{UserID: userID, OrganizationID: organizationID}
	return nil
}

func (m *mockAuthRepo) GetSessionByToken(_ context.Context, token string) (*repository.SessionRow, error) {
	return nil, nil
}

func (m *mockAuthRepo) GetUser(_ context.Context, userID string) (*repository.UserRow, error) {
	return m.users[userID], nil
}

func (m *mockAuthRepo) DeleteSession(_ context.Context, token string) error {
	return nil
}

func TestAuthService_Login_Success(t *testing.T) {
	repo := newMockAuthRepo()
	hash, _ := auth.HashPassword("password123")
	repo.users["u1"] = &repository.UserRow{ID: "u1", Email: "test@example.com", Name: "Test", PasswordHash: hash}
	repo.organizations["u1"] = []repository.OrganizationRow{{ID: "t1", Name: "Test Organization", Slug: "test"}}
	repo.roles["u1:t1"] = "admin"

	svc := NewAuthService(repo, []byte("test-secret-key-32-chars-long!!"))
	resp, err := svc.Login(context.Background(), LoginRequest{Email: "test@example.com", Password: "password123"})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if resp.Token == "" {
		t.Fatal("expected non-empty token")
	}
	if resp.User.Email != "test@example.com" {
		t.Fatalf("expected test@example.com, got %s", resp.User.Email)
	}
	if resp.Organization.Name != "Test Organization" {
		t.Fatalf("expected Test Organization, got %s", resp.Organization.Name)
	}
}

func TestAuthService_Login_InvalidPassword(t *testing.T) {
	repo := newMockAuthRepo()
	hash, _ := auth.HashPassword("password123")
	repo.users["u1"] = &repository.UserRow{ID: "u1", Email: "test@example.com", Name: "Test", PasswordHash: hash}
	repo.organizations["u1"] = []repository.OrganizationRow{{ID: "t1", Name: "Test Organization", Slug: "test"}}
	repo.roles["u1:t1"] = "admin"

	svc := NewAuthService(repo, []byte("test-secret-key-32-chars-long!!"))
	_, err := svc.Login(context.Background(), LoginRequest{Email: "test@example.com", Password: "wrongpassword"})
	if !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("expected ErrInvalidCredentials, got %v", err)
	}
}

func TestAuthService_Login_UserNotFound(t *testing.T) {
	repo := newMockAuthRepo()
	svc := NewAuthService(repo, []byte("test-secret-key-32-chars-long!!"))
	_, err := svc.Login(context.Background(), LoginRequest{Email: "nonexistent@example.com", Password: "password123"})
	if !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("expected ErrInvalidCredentials, got %v", err)
	}
}

func TestAuthService_Login_NoOrganization(t *testing.T) {
	repo := newMockAuthRepo()
	hash, _ := auth.HashPassword("password123")
	repo.users["u1"] = &repository.UserRow{ID: "u1", Email: "test@example.com", Name: "Test", PasswordHash: hash}

	svc := NewAuthService(repo, []byte("test-secret-key-32-chars-long!!"))
	_, err := svc.Login(context.Background(), LoginRequest{Email: "test@example.com", Password: "password123"})
	if err == nil || err.Error() != "user has no organization" {
		t.Fatalf("expected 'user has no organization', got %v", err)
	}
}

func TestAuthService_Logout_Success(t *testing.T) {
	repo := newMockAuthRepo()
	svc := NewAuthService(repo, []byte("test-secret-key-32-chars-long!!"))
	err := svc.Logout(context.Background(), "test-token")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
}

func TestAuthService_RefreshToken_InvalidToken(t *testing.T) {
	repo := newMockAuthRepo()
	svc := NewAuthService(repo, []byte("test-secret-key-32-chars-long!!"))
	_, err := svc.RefreshToken(context.Background(), "invalid-token")
	if err == nil {
		t.Fatal("expected error for invalid token")
	}
}
