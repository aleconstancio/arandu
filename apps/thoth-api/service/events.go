package service

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	authmw "github.com/aleconstancio/thoth/go-libs/util/middleware/auth"
)

type EventService struct {
	db *sql.DB
}

func NewEventService(db *sql.DB) *EventService {
	return &EventService{db: db}
}

func scanEvent(scanner interface {
	Scan(dest ...any) error
}) (Event, error) {
	var e Event
	var recebidoEm time.Time
	err := scanner.Scan(&e.ID, &e.Assunto, &e.Remetente, &recebidoEm, &e.Teor, &e.Confianca, &e.ProcessoSugerido)
	if err != nil {
		return e, err
	}
	e.RecebidoEm = recebidoEm.Format(time.RFC3339)
	return e, nil
}

func (s *EventService) List(ctx context.Context) ([]Event, error) {
	tenantID := authmw.GetTenantID(ctx)
	if tenantID == "" {
		return nil, errors.New("missing tenant in context")
	}

	rows, err := s.db.QueryContext(ctx,
		`SELECT id, assunto, remetente, recebido_em, teor, confianca,
		        COALESCE(processo_sugerido, '') AS processo_sugerido
		 FROM events
		 WHERE tenant_id = $1 AND status = 'pending'
		 ORDER BY recebido_em DESC`, tenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to list events: %w", err)
	}
	defer rows.Close()

	var events []Event
	for rows.Next() {
		e, err := scanEvent(rows)
		if err != nil {
			return nil, fmt.Errorf("failed to scan event: %w", err)
		}
		events = append(events, e)
	}
	return events, rows.Err()
}

func (s *EventService) Promote(ctx context.Context, req PromoteRequest) error {
	tenantID := authmw.GetTenantID(ctx)
	if tenantID == "" {
		return errors.New("missing tenant in context")
	}

	_, err := s.db.ExecContext(ctx,
		`UPDATE events SET status = 'promoted', cnj = $1, promoted_at = NOW()
		 WHERE id = $2 AND tenant_id = $3`, req.CNJ, req.EventID, tenantID)
	if err != nil {
		return fmt.Errorf("failed to promote event: %w", err)
	}
	return nil
}
