package db

import (
	"strconv"
	"testing"
)

func TestAtoi(t *testing.T) {
	n, err := strconv.Atoi("42")
	if err != nil {
		t.Fatal(err)
	}
	if n != 42 {
		t.Errorf("strconv.Atoi(42) = %d, want 42", n)
	}
	n, err = strconv.Atoi("001")
	if err != nil {
		t.Fatal(err)
	}
	if n != 1 {
		t.Errorf("strconv.Atoi(001) = %d, want 1", n)
	}
}

func TestMigrationFilePattern(t *testing.T) {
	tests := []struct {
		name        string
		shouldMatch bool
		version     int
		label       string
		direction   string
	}{
		{"000001_init_schema.up.sql", true, 1, "init_schema", "up"},
		{"000001_init_schema.down.sql", true, 1, "init_schema", "down"},
		{"000015_drop_unused_outbox.up.sql", true, 15, "drop_unused_outbox", "up"},
		{"README.md", false, 0, "", ""},
		{"init_schema.sql", false, 0, "", ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			matches := migrationFileRE.FindStringSubmatch(tt.name)
			if !tt.shouldMatch {
				if matches != nil {
					t.Errorf("expected no match, got %v", matches)
				}
				return
			}
			if matches == nil {
				t.Fatal("expected match")
			}
			got, err := strconv.Atoi(matches[1])
			if err != nil {
				t.Fatal(err)
			}
			if got != tt.version {
				t.Errorf("version = %d, want %d", got, tt.version)
			}
		})
	}
}
