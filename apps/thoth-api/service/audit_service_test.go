package service

import (
	"context"
	"errors"
	"testing"

	"github.com/aleconstancio/thoth/apps/thoth-api/repository"
)

type mockAuditRepo struct {
	repository.AuditRepository
	logs []AuditLog
}

func (m *mockAuditRepo) List(_ context.Context, organizationID string, limit, offset int) ([]AuditLog, error) {
	if m.logs == nil {
		return nil, errors.New("db error")
	}
	return m.logs, nil
}

func TestAuditService_List_Success(t *testing.T) {
	repo := &mockAuditRepo{
		logs: []AuditLog{
			{ID: "a1", Action: "login", Operator: "admin", Status: "success"},
		},
	}
	svc := NewAuditService(repo)
	logs, err := svc.List(context.Background(), "organization-1", 50, 0)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if len(logs) != 1 {
		t.Fatalf("expected 1 log, got %d", len(logs))
	}
	if logs[0].ID != "a1" {
		t.Fatalf("expected a1, got %s", logs[0].ID)
	}
}

func TestAuditService_List_DBError(t *testing.T) {
	repo := &mockAuditRepo{}
	svc := NewAuditService(repo)
	_, err := svc.List(context.Background(), "organization-1", 50, 0)
	if err == nil {
		t.Fatal("expected error from db")
	}
}

func TestAuditService_List_MissingOrganization(t *testing.T) {
	repo := &mockAuditRepo{logs: []AuditLog{{ID: "a1"}}}
	svc := NewAuditService(repo)
	_, err := svc.List(context.Background(), "", 50, 0)
	if err == nil || err.Error() != "missing organization" {
		t.Fatalf("expected 'missing organization', got %v", err)
	}
}
