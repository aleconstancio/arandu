package service

import (
	"context"
	"errors"
	"testing"

	"github.com/aleconstancio/thoth/apps/thoth-api/repository"
)

type mockIngestionRepo struct {
	repository.IngestionRepository
	sources       []EmailSource
	alerts        []IngestionAlert
	pendingTriage int
	eventsPerDay  int
}

func (m *mockIngestionRepo) ListSources(_ context.Context, organizationID string) ([]EmailSource, error) {
	if m.sources == nil {
		return nil, errors.New("db error")
	}
	return m.sources, nil
}

func (m *mockIngestionRepo) ListAlerts(_ context.Context, organizationID string) ([]IngestionAlert, error) {
	if m.alerts == nil {
		return nil, errors.New("db error")
	}
	return m.alerts, nil
}

func (m *mockIngestionRepo) CountPendingTriage(_ context.Context, organizationID string) (int, error) {
	return m.pendingTriage, nil
}

func (m *mockIngestionRepo) CountEventsPerDay(_ context.Context, organizationID string) (int, error) {
	return m.eventsPerDay, nil
}

func TestIngestionService_Get_Success(t *testing.T) {
	repo := &mockIngestionRepo{
		sources:       []EmailSource{{ID: "s1", Address: "mail@test.com", Provider: "gmail", Status: "active"}},
		alerts:        []IngestionAlert{{ID: "a1", Severity: "low", Title: "Test Alert"}},
		pendingTriage: 5,
		eventsPerDay:  12,
	}
	svc := NewIngestionService(repo)
	data, err := svc.Get(context.Background(), "organization-1")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if len(data.Sources) != 1 {
		t.Fatalf("expected 1 source, got %d", len(data.Sources))
	}
	if data.Metrics.PendingTriage != 5 {
		t.Fatalf("expected 5 pending triage, got %d", data.Metrics.PendingTriage)
	}
	if data.Metrics.EventsPerDay != 12 {
		t.Fatalf("expected 12 events per day, got %d", data.Metrics.EventsPerDay)
	}
	if len(data.Alerts) != 1 {
		t.Fatalf("expected 1 alert, got %d", len(data.Alerts))
	}
}

func TestIngestionService_Get_MissingOrganization(t *testing.T) {
	repo := &mockIngestionRepo{}
	svc := NewIngestionService(repo)
	_, err := svc.Get(context.Background(), "")
	if err == nil || err.Error() != "missing organization" {
		t.Fatalf("expected 'missing organization', got %v", err)
	}
}

func TestIngestionService_Get_SourcesError(t *testing.T) {
	repo := &mockIngestionRepo{}
	svc := NewIngestionService(repo)
	_, err := svc.Get(context.Background(), "organization-1")
	if err == nil {
		t.Fatal("expected error from sources")
	}
}
