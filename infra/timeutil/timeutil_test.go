package timeutil

import (
	"testing"
	"time"
)

func TestBrasiliaLocation(t *testing.T) {
	if BrasiliaLocation == nil {
		t.Fatal("BrasiliaLocation is nil")
	}
	if BrasiliaLocation.String() != "America/Sao_Paulo" {
		t.Errorf("BrasiliaLocation = %q, want %q", BrasiliaLocation.String(), "America/Sao_Paulo")
	}
}

func TestNow(t *testing.T) {
	now := Now()
	if now.IsZero() {
		t.Fatal("Now() returned zero time")
	}
	if now.Location() != BrasiliaLocation {
		t.Errorf("Now() location = %v, want BrasiliaLocation", now.Location())
	}
}

func TestInBrasilia(t *testing.T) {
	utc := time.Date(2024, 6, 15, 18, 30, 0, 0, time.UTC)
	bRT := InBrasilia(utc)
	if bRT.Location() != BrasiliaLocation {
		t.Errorf("InBrasilia() location = %v, want BrasiliaLocation", bRT.Location())
	}
	if bRT.Hour() != 15 {
		t.Errorf("InBrasilia() hour = %d, want 15", bRT.Hour())
	}
}
