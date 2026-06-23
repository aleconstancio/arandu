package repository

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

type eventRepo struct {
	db *sql.DB
}

type dossierRepo struct {
	db *sql.DB
}

type ingestionRepo struct {
	db *sql.DB
}

type auditRepo struct {
	db *sql.DB
}

type authRepo struct {
	db *sql.DB
}

func NewEventRepository(db *sql.DB) EventRepository {
	return &eventRepo{db: db}
}

func NewDossierRepository(db *sql.DB) DossierRepository {
	return &dossierRepo{db: db}
}

func NewIngestionRepository(db *sql.DB) IngestionRepository {
	return &ingestionRepo{db: db}
}

func NewAuditRepository(db *sql.DB) AuditRepository {
	return &auditRepo{db: db}
}

func NewAuthRepository(db *sql.DB) AuthRepository {
	return &authRepo{db: db}
}

// EventRepository

func (r *eventRepo) List(ctx context.Context, organizationID string, limit, offset int) ([]Event, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT id, assunto, remetente, recebido_em, teor, confianca,
		        COALESCE(processo_sugerido, '') AS processo_sugerido
		 FROM events
		 WHERE organization_id = $1 AND status = 'pending'
		 ORDER BY recebido_em DESC
		 LIMIT $2 OFFSET $3`, organizationID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to list events: %w", err)
	}
	defer rows.Close()

	var events []Event
	for rows.Next() {
		var e Event
		var recebidoEm time.Time
		err := rows.Scan(&e.ID, &e.Assunto, &e.Remetente, &recebidoEm, &e.Teor, &e.Confianca, &e.ProcessoSugerido)
		if err != nil {
			return nil, fmt.Errorf("failed to scan event: %w", err)
		}
		e.RecebidoEm = recebidoEm.Format(time.RFC3339)
		events = append(events, e)
	}
	return events, rows.Err()
}

func (r *eventRepo) Promote(ctx context.Context, id, cnj, organizationID string) error {
	result, err := r.db.ExecContext(ctx,
		`UPDATE events SET status = 'promoted', cnj = $1, promoted_at = NOW()
		 WHERE id = $2 AND organization_id = $3`, cnj, id, organizationID)
	if err != nil {
		return fmt.Errorf("failed to promote event: %w", err)
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to check rows affected: %w", err)
	}
	if rows == 0 {
		return fmt.Errorf("event not found or already promoted")
	}
	return nil
}

// DossierRepository

func (r *dossierRepo) List(ctx context.Context, organizationID string, limit, offset int) ([]Dossier, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT id, processo_id, modo_sincronizacao, origem,
		        status_contexto, status_sync, updated_at
		 FROM dossiers
		 WHERE organization_id = $1
		 ORDER BY updated_at DESC
		 LIMIT $2 OFFSET $3`, organizationID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to list dossiers: %w", err)
	}
	defer rows.Close()

	var dossiers []Dossier
	for rows.Next() {
		var d Dossier
		var updatedAt time.Time
		err := rows.Scan(&d.ID, &d.ProcessoID, &d.ModoSincronizacao,
			&d.Origem, &d.StatusContexto, &d.StatusSync, &updatedAt)
		if err != nil {
			return nil, fmt.Errorf("failed to scan dossier: %w", err)
		}
		d.RecentArtifacts = []Artifact{}
		d.Device = DeviceInfo{}
		dossiers = append(dossiers, d)
	}
	return dossiers, rows.Err()
}

// IngestionRepository

func (r *ingestionRepo) ListSources(ctx context.Context, organizationID string) ([]EmailSource, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT id, address, provider, status,
		        COALESCE(last_success, created_at) AS last_success,
		        mode, ownership
		 FROM ingestion_sources
		 WHERE organization_id = $1
		 ORDER BY created_at DESC`, organizationID)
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

func (r *ingestionRepo) ListAlerts(ctx context.Context, organizationID string) ([]IngestionAlert, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT id, severity, title, description, source, created_at
		 FROM ingestion_alerts
		 WHERE organization_id = $1
		 ORDER BY created_at DESC
		 LIMIT 20`, organizationID)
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

func (r *ingestionRepo) CountPendingTriage(ctx context.Context, organizationID string) (int, error) {
	var count int
	err := r.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM events WHERE organization_id = $1 AND status = 'pending'`, organizationID).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("failed to count pending triage: %w", err)
	}
	return count, nil
}

func (r *ingestionRepo) CountEventsPerDay(ctx context.Context, organizationID string) (int, error) {
	var count int
	err := r.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM events WHERE organization_id = $1 AND recebido_em > NOW() - INTERVAL '24 hours'`, organizationID).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("failed to count events per day: %w", err)
	}
	return count, nil
}

// AuditRepository

func (r *auditRepo) List(ctx context.Context, organizationID string, limit, offset int) ([]AuditLog, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT id, processo, action, detail, operator, integrity, status, created_at
		 FROM audit_logs
		 WHERE organization_id = $1
		 ORDER BY created_at DESC
		 LIMIT $2 OFFSET $3`, organizationID, limit, offset)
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

// AuthRepository

func (r *authRepo) GetUserByEmail(ctx context.Context, email string) (*UserRow, error) {
	u := &UserRow{}
	err := r.db.QueryRowContext(ctx,
		`SELECT id, email, password_hash, name FROM users WHERE email = $1`,
		email,
	).Scan(&u.ID, &u.Email, &u.PasswordHash, &u.Name)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get user by email: %w", err)
	}
	return u, nil
}

func (r *authRepo) ListOrganizationsForUser(ctx context.Context, userID string) ([]OrganizationRow, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT t.id, t.name, t.slug FROM organizations t
		 JOIN user_organizations ut ON ut.organization_id = t.id
		 WHERE ut.user_id = $1 ORDER BY t.name`,
		userID,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to list organizations for user: %w", err)
	}
	defer rows.Close()

	var organizations []OrganizationRow
	for rows.Next() {
		var t OrganizationRow
		if err := rows.Scan(&t.ID, &t.Name, &t.Slug); err != nil {
			return nil, fmt.Errorf("failed to scan organization: %w", err)
		}
		organizations = append(organizations, t)
	}
	return organizations, rows.Err()
}

func (r *authRepo) UserInOrganization(ctx context.Context, userID, organizationID string) (string, error) {
	var role string
	err := r.db.QueryRowContext(ctx,
		`SELECT role FROM user_organizations WHERE user_id = $1 AND organization_id = $2`,
		userID, organizationID,
	).Scan(&role)
	if err == sql.ErrNoRows {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("failed to get user role in organization: %w", err)
	}
	return role, nil
}

func (r *authRepo) CreateSession(ctx context.Context, sessionID, userID, organizationID, token string, expiresAt time.Time) error {
	_, err := r.db.ExecContext(ctx,
		`INSERT INTO sessions (id, user_id, organization_id, token, expires_at) VALUES ($1, $2, $3, $4, $5)`,
		sessionID, userID, organizationID, token, expiresAt,
	)
	if err != nil {
		return fmt.Errorf("failed to create session: %w", err)
	}
	return nil
}

func (r *authRepo) GetSessionByToken(ctx context.Context, token string) (*SessionRow, error) {
	s := &SessionRow{}
	err := r.db.QueryRowContext(ctx,
		`SELECT user_id, organization_id, expires_at FROM sessions WHERE token = $1 AND expires_at > NOW()`,
		token,
	).Scan(&s.UserID, &s.OrganizationID, &s.ExpiresAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get session by token: %w", err)
	}
	return s, nil
}

func (r *authRepo) GetUser(ctx context.Context, userID string) (*UserRow, error) {
	u := &UserRow{}
	err := r.db.QueryRowContext(ctx,
		`SELECT id, email, password_hash, name FROM users WHERE id = $1`,
		userID,
	).Scan(&u.ID, &u.Email, &u.PasswordHash, &u.Name)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get user: %w", err)
	}
	return u, nil
}

func (r *authRepo) DeleteSession(ctx context.Context, token string) error {
	_, err := r.db.ExecContext(ctx, `DELETE FROM sessions WHERE token = $1`, token)
	if err != nil {
		return fmt.Errorf("failed to delete session: %w", err)
	}
	return nil
}
