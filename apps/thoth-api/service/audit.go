package service

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	authmw "github.com/aleconstancio/thoth/go-libs/util/middleware/auth"
)

type AuditService struct {
	db *sql.DB
}

func NewAuditService(db *sql.DB) *AuditService {
	return &AuditService{db: db}
}

func (s *AuditService) List(ctx context.Context) ([]AuditLog, error) {
	tenantID := authmw.GetTenantID(ctx)
	if tenantID == "" {
		return nil, errors.New("missing tenant in context")
	}

	rows, err := s.db.QueryContext(ctx,
		`SELECT id, processo, action, detail, operator, integrity, status, created_at
		 FROM audit_logs
		 WHERE tenant_id = $1
		 ORDER BY created_at DESC
		 LIMIT 50`, tenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to list audit logs: %w", err)
	}
	defer rows.Close()

	var logs []AuditLog
	for rows.Next() {
		var l AuditLog
		var createdAt time.Time
		err := rows.Scan(&l.ID, &l.Processo, &l.Action, &l.Detail, &l.Operator, &l.Integrity, &l.Status, &createdAt)
		if err != nil {
			return nil, fmt.Errorf("failed to scan audit log: %w", err)
		}
		l.Timestamp = createdAt.Format(time.RFC3339)
		logs = append(logs, l)
	}
	return logs, rows.Err()
}
