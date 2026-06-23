package service

import (
	"context"
	"errors"
	"testing"

	"github.com/aleconstancio/talos/apps/talos-api/repository"
)

type mockDossierRepo struct {
	repository.DossierRepository
	dossiers []Dossier
}

func (m *mockDossierRepo) List(_ context.Context, organizationID string, limit, offset int) ([]Dossier, error) {
	if m.dossiers == nil {
		return nil, errors.New("db error")
	}
	return m.dossiers, nil
}

func TestDossierService_List_Success(t *testing.T) {
	repo := &mockDossierRepo{
		dossiers: []Dossier{
			{ID: "d1", ProcessoID: "proc-1", StatusContexto: "active"},
		},
	}
	svc := NewDossierService(repo)
	dossiers, err := svc.List(context.Background(), "organization-1", 50, 0)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if len(dossiers) != 1 {
		t.Fatalf("expected 1 dossier, got %d", len(dossiers))
	}
	if dossiers[0].ID != "d1" {
		t.Fatalf("expected d1, got %s", dossiers[0].ID)
	}
}

func TestDossierService_List_DBError(t *testing.T) {
	repo := &mockDossierRepo{}
	svc := NewDossierService(repo)
	_, err := svc.List(context.Background(), "organization-1", 50, 0)
	if err == nil {
		t.Fatal("expected error from db")
	}
}

func TestDossierService_List_MissingOrganization(t *testing.T) {
	repo := &mockDossierRepo{dossiers: []Dossier{{ID: "d1"}}}
	svc := NewDossierService(repo)
	_, err := svc.List(context.Background(), "", 50, 0)
	if err == nil || err.Error() != "missing organization" {
		t.Fatalf("expected 'missing organization', got %v", err)
	}
}
