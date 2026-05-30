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
	// UTC-3 → 15:30
	if bRT.Hour() != 15 {
		t.Errorf("InBrasilia() hour = %d, want 15", bRT.Hour())
	}
}

func TestToday(t *testing.T) {
	today := Today()
	if today == "" {
		t.Fatal("Today() returned empty string")
	}
	// Should be in YYYY-MM-DD format
	if len(today) != 10 {
		t.Errorf("Today() = %q, expected YYYY-MM-DD format", today)
	}
}

func TestFormatTime(t *testing.T) {
	loc, _ := time.LoadLocation("America/Sao_Paulo")
	ts := time.Date(2024, 6, 15, 14, 30, 0, 0, loc)
	got := FormatTime(ts)
	if got == "" {
		t.Error("FormatTime() returned empty string")
	}
	if got != "14:30" {
		t.Errorf("FormatTime() = %q, want %q", got, "14:30")
	}
}

func TestFormatDate(t *testing.T) {
	loc, _ := time.LoadLocation("America/Sao_Paulo")
	ts := time.Date(2024, 6, 15, 14, 30, 0, 0, loc)
	got := FormatDate(ts)
	if got == "" {
		t.Error("FormatDate() returned empty string")
	}
	if got != "15/06/2024" {
		t.Errorf("FormatDate() = %q, want %q", got, "15/06/2024")
	}
}

func TestFormatDateTime(t *testing.T) {
	loc, _ := time.LoadLocation("America/Sao_Paulo")
	ts := time.Date(2024, 6, 15, 14, 30, 0, 0, loc)
	got := FormatDateTime(ts)
	if got == "" {
		t.Error("FormatDateTime() returned empty string")
	}
	if got != "15/06/2024 14:30:00" {
		t.Errorf("FormatDateTime() = %q, want %q", got, "15/06/2024 14:30:00")
	}
}
