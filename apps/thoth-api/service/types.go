package service

import "github.com/aleconstancio/thoth/apps/thoth-api/repository"

// Domain types re-exported from repository
type Event = repository.Event
type Dossier = repository.Dossier
type Artifact = repository.Artifact
type DeviceInfo = repository.DeviceInfo
type EmailSource = repository.EmailSource
type IngestionMetrics = repository.IngestionMetrics
type IngestionAlert = repository.IngestionAlert
type AuditLog = repository.AuditLog

// AuthService request/response DTOs
type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}
type LoginResponse struct {
	Token  string     `json:"token"`
	User   UserInfo   `json:"user"`
	Organization OrganizationInfo `json:"organization"`
}
type UserInfo struct {
	ID    string `json:"id"`
	Email string `json:"email"`
	Name  string `json:"name"`
	Role  string `json:"role"`
}
type OrganizationInfo struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Slug string `json:"slug"`
}

// EventService DTOs
type PromoteRequest struct {
	EventID string `json:"event_id"`
	CNJ     string `json:"cnj"`
}

// IngestionService DTOs
type IngestionData struct {
	Sources []EmailSource    `json:"sources"`
	Metrics IngestionMetrics `json:"metrics"`
	Alerts  []IngestionAlert `json:"alerts"`
}
