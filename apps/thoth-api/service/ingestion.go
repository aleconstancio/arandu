package service

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	authmw "github.com/aleconstancio/thoth/go-libs/util/middleware/auth"
)

type IngestionService struct {
	db *sql.DB
}

func NewIngestionService(db *sql.DB) *IngestionService {
	return &IngestionService{db: db}
}

func (s *IngestionService) Get(ctx context.Context) (*IngestionData, error) {
	tenantID := authmw.GetTenantID(ctx)
	if tenantID == "" {
		return nil, errors.New("missing tenant in context")
	}

	sources, err := s.listSources(ctx, tenantID)
	if err != nil {
		return nil, err
	}

	alerts, err := s.listAlerts(ctx, tenantID)
	if err != nil {
		return nil, err
	}

	metrics, err := s.computeMetrics(ctx, tenantID)
	if err != nil {
		return nil, err
	}

	return &IngestionData{
		Sources: sources,
		Metrics: metrics,
		Alerts:  alerts,
	}, nil
}

func (s *IngestionService) listSources(ctx context.Context, tenantID string) ([]EmailSource, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT id, address, provider, status,
		        COALESCE(last_success, created_at) AS last_success,
		        mode, ownership
		 FROM ingestion_sources
		 WHERE tenant_id = $1
		 ORDER BY created_at DESC`, tenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to list ingestion sources: %w", err)
	}
	defer rows.Close()

	var sources []EmailSource
	for rows.Next() {
		var src EmailSource
		var lastSuccess time.Time
		err := rows.Scan(&src.ID, &src.Address, &src.Provider, &src.Status,
			&lastSuccess, &src.Mode, &src.Ownership)
		if err != nil {
			return nil, fmt.Errorf("failed to scan ingestion source: %w", err)
		}
		src.LastSuccess = lastSuccess.Format(time.RFC3339)
		sources = append(sources, src)
	}
	return sources, rows.Err()
}

func (s *IngestionService) listAlerts(ctx context.Context, tenantID string) ([]IngestionAlert, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT id, severity, title, description, source, created_at
		 FROM ingestion_alerts
		 WHERE tenant_id = $1
		 ORDER BY created_at DESC
		 LIMIT 20`, tenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to list ingestion alerts: %w", err)
	}
	defer rows.Close()

	var alerts []IngestionAlert
	for rows.Next() {
		var a IngestionAlert
		var createdAt time.Time
		err := rows.Scan(&a.ID, &a.Severity, &a.Title, &a.Description, &a.Source, &createdAt)
		if err != nil {
			return nil, fmt.Errorf("failed to scan ingestion alert: %w", err)
		}
		a.CreatedAt = createdAt.Format(time.RFC3339)
		alerts = append(alerts, a)
	}
	return alerts, rows.Err()
}

func (s *IngestionService) computeMetrics(ctx context.Context, tenantID string) (IngestionMetrics, error) {
	var m IngestionMetrics

	err := s.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM events WHERE tenant_id = $1 AND status = 'pending'`, tenantID).Scan(&m.PendingTriage)
	if err != nil {
		return m, fmt.Errorf("failed to compute pending triage metric: %w", err)
	}

	err = s.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM events WHERE tenant_id = $1 AND recebido_em > NOW() - INTERVAL '24 hours'`, tenantID).Scan(&m.EventsPerDay)
	if err != nil {
		return m, fmt.Errorf("failed to compute events per day metric: %w", err)
	}

	m.ParseFailures = 0
	m.AvgLatency = "< 1s"
	return m, nil
}
