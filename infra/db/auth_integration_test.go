//go:build integration

package db

import (
	"context"
	"embed"
	"testing"
	"time"

	"github.com/aleconstancio/talos/infra/db/dbtest"
	"github.com/google/uuid"
)

//go:embed migrations/*.sql
var integrationFS embed.FS

func withAuthDB(t *testing.T) (*AuthRepository, func()) {
	t.Helper()
	conn, cleanup := dbtest.StartPostgres(t)
	if err := MigrateFromFS(conn, integrationFS, "migrations"); err != nil {
		cleanup()
		t.Fatalf("migrate: %v", err)
	}
	return NewAuthRepository(conn), cleanup
}

func TestAuthIntegration_CreateUserAndGetByEmail(t *testing.T) {
	repo, cleanup := withAuthDB(t)
	defer cleanup()
	ctx := context.Background()

	id := uuid.NewString()
	err := repo.CreateUser(ctx, id, "alice@example.com", "hash123", "Alice")
	if err != nil {
		t.Fatalf("CreateUser: %v", err)
	}

	u, err := repo.GetUserByEmail(ctx, "alice@example.com")
	if err != nil {
		t.Fatalf("GetUserByEmail: %v", err)
	}
	if u == nil {
		t.Fatal("expected user, got nil")
	}
	if u.ID != id || u.Email != "alice@example.com" || u.Name != "Alice" || u.PasswordHash != "hash123" {
		t.Errorf("user fields mismatch: %+v", u)
	}
	if !u.IsActive {
		t.Error("expected is_active to be true")
	}
	if u.CreatedAt.IsZero() {
		t.Error("expected created_at to be set")
	}
}

func TestAuthIntegration_GetUserByEmail_missing(t *testing.T) {
	repo, cleanup := withAuthDB(t)
	defer cleanup()

	u, err := repo.GetUserByEmail(context.Background(), "nobody@example.com")
	if err != nil {
		t.Fatalf("GetUserByEmail: %v", err)
	}
	if u != nil {
		t.Fatal("expected nil for missing email")
	}
}

func TestAuthIntegration_CreateAndGetOrganization(t *testing.T) {
	repo, cleanup := withAuthDB(t)
	defer cleanup()
	ctx := context.Background()

	id := uuid.NewString()
	err := repo.CreateOrganization(ctx, id, "Test Org", "test-org")
	if err != nil {
		t.Fatalf("CreateOrganization: %v", err)
	}

	tn, err := repo.GetOrganizationBySlug(ctx, "test-org")
	if err != nil {
		t.Fatalf("GetOrganizationBySlug: %v", err)
	}
	if tn == nil {
		t.Fatal("expected organization, got nil")
	}
	if tn.ID != id || tn.Name != "Test Org" || tn.Slug != "test-org" {
		t.Errorf("organization fields mismatch: %+v", tn)
	}
}

func TestAuthIntegration_AddUserToOrganization(t *testing.T) {
	repo, cleanup := withAuthDB(t)
	defer cleanup()
	ctx := context.Background()

	uid := uuid.NewString()
	_ = repo.CreateUser(ctx, uid, "bob@example.com", "hash", "Bob")
	tid := uuid.NewString()
	_ = repo.CreateOrganization(ctx, tid, "Acme", "acme")

	err := repo.AddUserToOrganization(ctx, uid, tid, "admin")
	if err != nil {
		t.Fatalf("AddUserToOrganization: %v", err)
	}

	role, err := repo.UserInOrganization(ctx, uid, tid)
	if err != nil {
		t.Fatalf("UserInOrganization: %v", err)
	}
	if role != "admin" {
		t.Errorf("expected admin role, got %q", role)
	}
}

func TestAuthIntegration_UserInOrganization_nonMember(t *testing.T) {
	repo, cleanup := withAuthDB(t)
	defer cleanup()

	role, err := repo.UserInOrganization(context.Background(), "nonexistent-user", "nonexistent-organization")
	if err != nil {
		t.Fatalf("UserInOrganization: %v", err)
	}
	if role != "" {
		t.Errorf("expected empty role, got %q", role)
	}
}

func TestAuthIntegration_CreateSessionAndGetByToken(t *testing.T) {
	repo, cleanup := withAuthDB(t)
	defer cleanup()
	ctx := context.Background()

	uid := uuid.NewString()
	_ = repo.CreateUser(ctx, uid, "carol@example.com", "hash", "Carol")
	tid := uuid.NewString()
	_ = repo.CreateOrganization(ctx, tid, "Beta", "beta")

	err := repo.CreateSession(ctx, uuid.NewString(), uid, tid, "token-abc", time.Now().Add(1*time.Hour))
	if err != nil {
		t.Fatalf("CreateSession: %v", err)
	}

	s, err := repo.GetSessionByToken(ctx, "token-abc")
	if err != nil {
		t.Fatalf("GetSessionByToken: %v", err)
	}
	if s == nil {
		t.Fatal("expected session, got nil")
	}
	if s.UserID != uid || s.OrganizationID != tid || s.Token != "token-abc" {
		t.Errorf("session fields mismatch: %+v", s)
	}
}

func TestAuthIntegration_GetSessionByToken_expired(t *testing.T) {
	repo, cleanup := withAuthDB(t)
	defer cleanup()
	ctx := context.Background()

	uid := uuid.NewString()
	_ = repo.CreateUser(ctx, uid, "dave@example.com", "hash", "Dave")
	tid := uuid.NewString()
	_ = repo.CreateOrganization(ctx, tid, "Gamma", "gamma")

	err := repo.CreateSession(ctx, uuid.NewString(), uid, tid, "token-expired", time.Now().Add(-1*time.Hour))
	if err != nil {
		t.Fatalf("CreateSession: %v", err)
	}

	s, err := repo.GetSessionByToken(ctx, "token-expired")
	if err != nil {
		t.Fatalf("GetSessionByToken: %v", err)
	}
	if s != nil {
		t.Fatal("expected nil for expired session")
	}
}

func TestAuthIntegration_ListOrganizationsForUser(t *testing.T) {
	repo, cleanup := withAuthDB(t)
	defer cleanup()
	ctx := context.Background()

	uid := uuid.NewString()
	_ = repo.CreateUser(ctx, uid, "eve@example.com", "hash", "Eve")

	t1, t2 := uuid.NewString(), uuid.NewString()
	_ = repo.CreateOrganization(ctx, t1, "Org A", "org-a")
	_ = repo.CreateOrganization(ctx, t2, "Org B", "org-b")

	_ = repo.AddUserToOrganization(ctx, uid, t1, "viewer")
	_ = repo.AddUserToOrganization(ctx, uid, t2, "editor")

	organizations, err := repo.ListOrganizationsForUser(ctx, uid)
	if err != nil {
		t.Fatalf("ListOrganizationsForUser: %v", err)
	}
	if len(organizations) != 2 {
		t.Fatalf("expected 2 organizations, got %d", len(organizations))
	}
}

func TestAuthIntegration_DuplicateEmail(t *testing.T) {
	repo, cleanup := withAuthDB(t)
	defer cleanup()
	ctx := context.Background()

	_ = repo.CreateUser(ctx, uuid.NewString(), "dup@example.com", "hash1", "User1")
	err := repo.CreateUser(ctx, uuid.NewString(), "dup@example.com", "hash2", "User2")
	if err == nil {
		t.Fatal("expected error for duplicate email")
	}
}

func TestAuthIntegration_DeleteSession(t *testing.T) {
	repo, cleanup := withAuthDB(t)
	defer cleanup()
	ctx := context.Background()

	uid := uuid.NewString()
	_ = repo.CreateUser(ctx, uid, "frank@example.com", "hash", "Frank")
	tid := uuid.NewString()
	_ = repo.CreateOrganization(ctx, tid, "Delta", "delta")

	_ = repo.CreateSession(ctx, uuid.NewString(), uid, tid, "token-del", time.Now().Add(1*time.Hour))

	s, _ := repo.GetSessionByToken(ctx, "token-del")
	if s == nil {
		t.Fatal("expected session before delete")
	}

	err := repo.DeleteSession(ctx, "token-del")
	if err != nil {
		t.Fatalf("DeleteSession: %v", err)
	}

	s, _ = repo.GetSessionByToken(ctx, "token-del")
	if s != nil {
		t.Fatal("expected nil after delete")
	}
}
