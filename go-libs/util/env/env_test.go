package env

import (
	"os"
	"testing"
)

func TestFirstNonEmpty(t *testing.T) {
	tests := []struct {
		name string
		vals []string
		want string
	}{
		{"first non-empty", []string{"a", "b", "c"}, "a"},
		{"skips empty", []string{"", "b", "c"}, "b"},
		{"all empty", []string{"", "", ""}, ""},
		{"single value", []string{"hello"}, "hello"},
		{"empty input", []string{}, ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := FirstNonEmpty(tt.vals...); got != tt.want {
				t.Errorf("FirstNonEmpty() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestDefaultString(t *testing.T) {
	t.Run("returns env value when set", func(t *testing.T) {
		t.Setenv("TEST_ENV_VAR", "from-env")
		if got := DefaultString("TEST_ENV_VAR", "fallback"); got != "from-env" {
			t.Errorf("DefaultString() = %q, want %q", got, "from-env")
		}
	})

	t.Run("returns fallback when not set", func(t *testing.T) {
		os.Unsetenv("TEST_ENV_MISSING")
		if got := DefaultString("TEST_ENV_MISSING", "fallback"); got != "fallback" {
			t.Errorf("DefaultString() = %q, want %q", got, "fallback")
		}
	})

	t.Run("returns fallback when empty", func(t *testing.T) {
		t.Setenv("TEST_ENV_EMPTY", "")
		if got := DefaultString("TEST_ENV_EMPTY", "fallback"); got != "fallback" {
			t.Errorf("DefaultString() = %q, want %q", got, "fallback")
		}
	})
}
