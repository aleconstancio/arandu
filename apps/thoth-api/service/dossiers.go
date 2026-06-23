package service

import (
	"context"
	"errors"

	"github.com/aleconstancio/thoth/apps/thoth-api/repository"
)

type DossierService struct {
	repo repository.DossierRepository
}

func NewDossierService(repo repository.DossierRepository) *DossierService {
	return &DossierService{repo: repo}
}

func (s *DossierService) List(ctx context.Context, organizationID string, limit, offset int) ([]Dossier, error) {
	if organizationID == "" {
		return nil, errors.New("missing organization")
	}
	return s.repo.List(ctx, organizationID, limit, offset)
}
