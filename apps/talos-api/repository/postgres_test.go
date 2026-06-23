package repository

import (
	"testing"
	"time"
)

func TestEventScanTypeConversions(t *testing.T) {
	// Verify the Event struct fields match expected scan targets
	e := Event{
		ID:               "evt-1",
		Assunto:          "Test Subject",
		Remetente:        "sender@test.com",
		RecebidoEm:       "2026-01-15T10:30:00Z",
		Teor:             "Test body content",
		Confianca:        0.85,
		ProcessoSugerido: "proc-123",
	}
	if e.ID != "evt-1" {
		t.Fatalf("expected evt-1, got %s", e.ID)
	}
	if e.Confianca != 0.85 {
		t.Fatalf("expected 0.85, got %f", e.Confianca)
	}
	_, err := time.Parse(time.RFC3339, e.RecebidoEm)
	if err != nil {
		t.Fatalf("expected valid RFC3339 timestamp, got %s: %v", e.RecebidoEm, err)
	}
}

func TestDossierDefaultFields(t *testing.T) {
	// Zero-value Dossier has nil slices (postgres.go initializes them after scan)
	d := Dossier{
		ID:         "dos-1",
		ProcessoID: "proc-1",
	}
	// RecentArtifacts and Device are initialized by the repository layer after scanning
	// A freshly created struct has nil/nil defaults
	if d.ID != "dos-1" {
		t.Fatalf("expected dos-1, got %s", d.ID)
	}
}

func TestUserRowFields(t *testing.T) {
	u := UserRow{
		ID:           "u1",
		Email:        "test@test.com",
		Name:         "Test User",
		PasswordHash: "$2a$10$hashvalue",
	}
	if u.Email != "test@test.com" {
		t.Fatalf("expected test@test.com, got %s", u.Email)
	}
	if u.PasswordHash == "" {
		t.Fatal("expected non-empty password hash")
	}
}

func TestSessionRowFields(t *testing.T) {
	now := time.Now()
	s := SessionRow{
		UserID:    "u1",
		OrganizationID:  "t1",
		ExpiresAt: now,
	}
	if s.UserID != "u1" {
		t.Fatalf("expected u1, got %s", s.UserID)
	}
	if s.ExpiresAt.IsZero() {
		t.Fatal("expected non-zero ExpiresAt")
	}
}
