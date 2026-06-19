package idgen

import (
	"strings"
	"testing"
)

func TestNewID(t *testing.T) {
	id := NewID()
	if id == "" {
		t.Fatal("NewID() returned empty string")
	}
	if len(id) != 36 {
		t.Errorf("NewID() length = %d, want 36 (UUID format)", len(id))
	}
}

func TestNewPrefixedID(t *testing.T) {
	tests := []struct {
		prefix string
		want   string
	}{
		{"msg", "msg_"},
		{"user", "user_"},
		{"", "_"},
	}

	for _, tt := range tests {
		t.Run("prefix_"+tt.prefix, func(t *testing.T) {
			id := NewPrefixedID(tt.prefix)
			if !strings.HasPrefix(id, tt.want) {
				t.Errorf("NewPrefixedID(%q) = %q, want prefix %q", tt.prefix, id, tt.want)
			}
			// prefix (len) + underscore + 12 chars of UUID
			expectedLen := len(tt.prefix) + 1 + 12
			if len(id) != expectedLen {
				t.Errorf("NewPrefixedID(%q) length = %d, want %d", tt.prefix, len(id), expectedLen)
			}
		})
	}

	t.Run("unique values", func(t *testing.T) {
		ids := make(map[string]bool)
		for i := 0; i < 100; i++ {
			id := NewPrefixedID("test")
			if ids[id] {
				t.Fatalf("duplicate ID generated: %s", id)
			}
			ids[id] = true
		}
	})
}
