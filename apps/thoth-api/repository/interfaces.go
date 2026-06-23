package repository

import (
	"context"
	"time"
)

// Domain types

type Event struct {
	ID               string  `json:"id"`
	Assunto          string  `json:"assunto"`
	Remetente        string  `json:"remetente"`
	RecebidoEm       string  `json:"recebido_em"`
	Teor             string  `json:"teor"`
	Confianca        float64 `json:"confianca"`
	ProcessoSugerido string  `json:"processo_sugerido"`
}

type Dossier struct {
	ID                string     `json:"id"`
	ProcessoID        string     `json:"processo_id"`
	ModoSincronizacao string     `json:"modo_sincronizacao"`
	Origem            string     `json:"origem"`
	StatusContexto    string     `json:"status_contexto"`
	StatusSync        string     `json:"status_sync"`
	RecentArtifacts   []Artifact `json:"recent_artifacts"`
	Device            DeviceInfo `json:"device"`
}

type Artifact struct {
	Nome      string `json:"nome"`
	Categoria string `json:"categoria"`
	Status    string `json:"status"`
}

type DeviceInfo struct {
	Nome      string `json:"nome"`
	Heartbeat string `json:"heartbeat"`
	LastSync  string `json:"last_sync"`
	Health    string `json:"health"`
	Failure   string `json:"failure,omitempty"`
}

type EmailSource struct {
	ID          string `json:"id"`
	Address     string `json:"address"`
	Provider    string `json:"provider"`
	Status      string `json:"status"`
	LastSuccess string `json:"last_success"`
	Mode        string `json:"mode"`
	Ownership   string `json:"ownership"`
}

type IngestionMetrics struct {
	PendingTriage int    `json:"pendingTriage"`
	EventsPerDay  int    `json:"eventsPerDay"`
	ParseFailures int    `json:"parseFailures"`
	AvgLatency    string `json:"avgLatency"`
}

type IngestionAlert struct {
	ID          string `json:"id"`
	Severity    string `json:"severity"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Source      string `json:"source"`
	CreatedAt   string `json:"created_at"`
}

type AuditLog struct {
	ID        string `json:"id"`
	Processo  string `json:"processo"`
	Action    string `json:"action"`
	Detail    string `json:"detail"`
	Operator  string `json:"operator"`
	Timestamp string `json:"timestamp"`
	Integrity string `json:"integrity"`
	Status    string `json:"status"`
}

// Auth types

type UserRow struct {
	ID           string
	Email        string
	Name         string
	PasswordHash string
}

type OrganizationRow struct {
	ID   string
	Name string
	Slug string
}

type SessionRow struct {
	UserID    string
	OrganizationID  string
	ExpiresAt time.Time
}

// Repository interfaces

type EventRepository interface {
	List(ctx context.Context, organizationID string, limit, offset int) ([]Event, error)
	Promote(ctx context.Context, id, cnj, organizationID string) error
}

type DossierRepository interface {
	List(ctx context.Context, organizationID string, limit, offset int) ([]Dossier, error)
}

type IngestionRepository interface {
	ListSources(ctx context.Context, organizationID string) ([]EmailSource, error)
	ListAlerts(ctx context.Context, organizationID string) ([]IngestionAlert, error)
	CountPendingTriage(ctx context.Context, organizationID string) (int, error)
	CountEventsPerDay(ctx context.Context, organizationID string) (int, error)
}

type AuditRepository interface {
	List(ctx context.Context, organizationID string, limit, offset int) ([]AuditLog, error)
}

type AuthRepository interface {
	GetUserByEmail(ctx context.Context, email string) (*UserRow, error)
	ListOrganizationsForUser(ctx context.Context, userID string) ([]OrganizationRow, error)
	UserInOrganization(ctx context.Context, userID, organizationID string) (string, error)
	CreateSession(ctx context.Context, sessionID, userID, organizationID, token string, expiresAt time.Time) error
	GetSessionByToken(ctx context.Context, token string) (*SessionRow, error)
	GetUser(ctx context.Context, userID string) (*UserRow, error)
	DeleteSession(ctx context.Context, token string) error
}
