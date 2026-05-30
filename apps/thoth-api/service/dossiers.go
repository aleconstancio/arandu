package service

import (
	"context"
	"database/sql"
)

type DossierService struct {
	db *sql.DB
}

func NewDossierService(db *sql.DB) *DossierService {
	return &DossierService{db: db}
}

var mockDossiers = []Dossier{
	{
		ID:                "DOS-2026-0912",
		ProcessoID:        "1029381-45.2026.8.26.0100",
		ModoSincronizacao: "offline",
		Origem:            "obsidian",
		StatusContexto:    "completo",
		StatusSync:        "synced",
		RecentArtifacts: []Artifact{
			{Nome: "peticao_inicial.pdf", Categoria: "documento", Status: "sincronizado"},
			{Nome: "contrato_social.pdf", Categoria: "documento", Status: "sincronizado"},
			{Nome: "anotacoes_estrategia.md", Categoria: "nota", Status: "sincronizado"},
		},
		Device: DeviceInfo{
			Nome:      "XPS-15-Linux",
			Heartbeat: "2026-05-19T19:30:00Z",
			LastSync:  "2026-05-19T19:30:00Z",
			Health:    "online",
		},
	},
	{
		ID:                "DOS-2026-0915",
		ProcessoID:        "2019482-12.2026.8.26.0000",
		ModoSincronizacao: "cloud",
		Origem:            "thoth-sync",
		StatusContexto:    "parcial",
		StatusSync:        "synced",
		RecentArtifacts: []Artifact{
			{Nome: "decisao_liminar.pdf", Categoria: "documento", Status: "sincronizado"},
			{Nome: "manifestacao_autora.pdf", Categoria: "documento", Status: "pendente"},
		},
		Device: DeviceInfo{
			Nome:      "MacBook-Pro-M3",
			Heartbeat: "2026-05-19T19:15:00Z",
			LastSync:  "2026-05-19T18:45:00Z",
			Health:    "online",
		},
	},
}

func (s *DossierService) List(ctx context.Context) ([]Dossier, error) {
	return mockDossiers, nil
}
