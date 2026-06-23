package service

import (
	"context"
	"errors"
	"testing"

	"github.com/aleconstancio/thoth/apps/thoth-api/repository"
)

type mockEventRepo struct {
	repository.EventRepository
	events     []Event
	promoteErr error
}

func (m *mockEventRepo) List(_ context.Context, organizationID string, limit, offset int) ([]Event, error) {
	if m.events == nil {
		return nil, errors.New("db error")
	}
	return m.events, nil
}

func (m *mockEventRepo) Promote(_ context.Context, id, cnj, organizationID string) error {
	return m.promoteErr
}

func TestEventService_List_Success(t *testing.T) {
	repo := &mockEventRepo{
		events: []Event{
			{ID: "e1", Assunto: "Test Event", Remetente: "sender@test.com"},
		},
	}
	svc := NewEventService(repo)
	events, err := svc.List(context.Background(), "organization-1", 50, 0)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if len(events) != 1 {
		t.Fatalf("expected 1 event, got %d", len(events))
	}
	if events[0].ID != "e1" {
		t.Fatalf("expected e1, got %s", events[0].ID)
	}
}

func TestEventService_List_DBError(t *testing.T) {
	repo := &mockEventRepo{}
	svc := NewEventService(repo)
	_, err := svc.List(context.Background(), "organization-1", 50, 0)
	if err == nil {
		t.Fatal("expected error from db")
	}
}

func TestEventService_List_MissingOrganization(t *testing.T) {
	repo := &mockEventRepo{events: []Event{{ID: "e1"}}}
	svc := NewEventService(repo)
	_, err := svc.List(context.Background(), "", 50, 0)
	if err == nil || err.Error() != "missing organization" {
		t.Fatalf("expected 'missing organization', got %v", err)
	}
}

func TestEventService_Promote_Success(t *testing.T) {
	repo := &mockEventRepo{}
	svc := NewEventService(repo)
	err := svc.Promote(context.Background(), "organization-1", PromoteRequest{EventID: "e1", CNJ: "1234567-89.2026.8.26.0000"})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
}

func TestEventService_Promote_DBError(t *testing.T) {
	repo := &mockEventRepo{promoteErr: errors.New("update failed")}
	svc := NewEventService(repo)
	err := svc.Promote(context.Background(), "organization-1", PromoteRequest{EventID: "e1", CNJ: "cnj"})
	if err == nil {
		t.Fatal("expected error from db")
	}
}

func TestEventService_Promote_MissingOrganization(t *testing.T) {
	repo := &mockEventRepo{}
	svc := NewEventService(repo)
	err := svc.Promote(context.Background(), "", PromoteRequest{EventID: "e1", CNJ: "cnj"})
	if err == nil || err.Error() != "missing organization" {
		t.Fatalf("expected 'missing organization', got %v", err)
	}
}
