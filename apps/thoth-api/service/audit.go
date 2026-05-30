package service

import (
	"context"
	"database/sql"
)

type AuditService struct {
	db *sql.DB
}

func NewAuditService(db *sql.DB) *AuditService {
	return &AuditService{db: db}
}

var mockAuditLogs = []AuditLog{
	{
		ID:        "AUD-20260519-001",
		Processo:  "1029381-45.2026.8.26.0100",
		Action:    "context.promote",
		Detail:    "Evento EVT-2026-0041 promovido a contexto do processo",
		Operator:  "ale@thoth.adv.br",
		Timestamp: "2026-05-19T19:30:00Z",
		Integrity: "sha256:abcd1234",
		Status:    "success",
	},
	{
		ID:        "AUD-20260519-002",
		Processo:  "2019482-12.2026.8.26.0000",
		Action:    "dossier.sync",
		Detail:    "Sincronização manual acionada para dispositivo MacBook-Pro-M3",
		Operator:  "ale@thoth.adv.br",
		Timestamp: "2026-05-19T18:45:00Z",
		Integrity: "sha256:efgh5678",
		Status:    "success",
	},
	{
		ID:        "AUD-20260519-003",
		Processo:  "",
		Action:    "ingestion.source.error",
		Detail:    "Falha de conexão com Outlook (SRC-002): Microsoft Graph API 429",
		Operator:  "system",
		Timestamp: "2026-05-19T18:30:00Z",
		Integrity: "sha256:ijkl9012",
		Status:    "warning",
	},
}

func (s *AuditService) List(ctx context.Context) ([]AuditLog, error) {
	return mockAuditLogs, nil
}
