package service

import (
	"context"
	"database/sql"
	"time"

	authmw "github.com/aleconstancio/thoth/go-libs/util/middleware/auth"
)

type DossierService struct {
	db *sql.DB
}

func NewDossierService(db *sql.DB) *DossierService {
	return &DossierService{db: db}
}

func (s *DossierService) List(ctx context.Context) ([]Dossier, error) {
	tenantID := authmw.GetTenantID(ctx)
	if tenantID == "" {
		return nil, nil
	}

	rows, err := s.db.QueryContext(ctx,
		`SELECT id, processo_id, modo_sincronizacao, origem,
		        status_contexto, status_sync, updated_at
		 FROM dossiers
		 WHERE tenant_id = $1
		 ORDER BY updated_at DESC`, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var dossiers []Dossier
	for rows.Next() {
		var d Dossier
		var updatedAt time.Time
		err := rows.Scan(&d.ID, &d.ProcessoID, &d.ModoSincronizacao,
			&d.Origem, &d.StatusContexto, &d.StatusSync, &updatedAt)
		if err != nil {
			return nil, err
		}
		d.RecentArtifacts = []Artifact{}
		d.Device = DeviceInfo{}
		dossiers = append(dossiers, d)
	}
	return dossiers, rows.Err()
}
