package packs

import (
	"errors"
	"slices"
	"testing"
)

func TestExtractPlaceholders(t *testing.T) {
	tests := []struct {
		name    string
		content string
		want    []string
		wantErr bool
	}{
		{name: "none", content: "plain text", want: nil},
		{name: "simple", content: "Hello {{name}}", want: []string{"name"}},
		{name: "whitespace", content: "Hello {{ name }}", want: []string{"name"}},
		{name: "multiple", content: "{{a}} and {{b}}", want: []string{"a", "b"}},
		{name: "duplicates", content: "{{a}} then {{a}}", want: []string{"a"}},
		{name: "underscore and digits", content: "{{_item2}}", want: []string{"_item2"}},
		{name: "empty", content: "{{}}", wantErr: true},
		{name: "blank", content: "{{   }}", wantErr: true},
		{name: "space in name", content: "{{bad name}}", wantErr: true},
		{name: "leading digit", content: "{{1bad}}", wantErr: true},
		{name: "hyphen in name", content: "{{bad-name}}", wantErr: true},
		{name: "unclosed", content: "Hello {{name", wantErr: true},
		{name: "json example", content: `{"a":{"b":1}}`, want: nil},
		{name: "literal closing braces", content: "}} {{name}}", want: []string{"name"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ExtractPlaceholders(tt.content)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("ExtractPlaceholders(%q) = %v, want error", tt.content, got)
				}
				if !errors.Is(err, ErrInvalidPlaceholder) {
					t.Errorf("error = %v, want ErrInvalidPlaceholder", err)
				}
				return
			}
			if err != nil {
				t.Fatalf("ExtractPlaceholders(%q): %v", tt.content, err)
			}
			if !slices.Equal(got, tt.want) {
				t.Errorf("placeholders = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestValidatePlaceholders(t *testing.T) {
	tests := []struct {
		name    string
		content string
		values  map[string]string
		wantErr bool
	}{
		{
			name:    "all supplied",
			content: "Hello {{name}}",
			values:  map[string]string{"name": "Ada"},
		},
		{
			name:    "missing",
			content: "Hello {{name}}",
			wantErr: true,
		},
		{
			name:    "missing one of two",
			content: "{{a}} {{b}}",
			values:  map[string]string{"a": "1"},
			wantErr: true,
		},
		{
			name:    "unknown value",
			content: "{{a}}",
			values:  map[string]string{"a": "1", "b": "2"},
			wantErr: true,
		},
		{
			name:    "no placeholders",
			content: "plain text",
		},
		{
			name:    "values without placeholders",
			content: "plain text",
			values:  map[string]string{"a": "1"},
			wantErr: true,
		},
		{
			name:    "malformed content",
			content: "{{a",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidatePlaceholders(tt.content, tt.values)
			if tt.wantErr {
				if err == nil {
					t.Fatal("ValidatePlaceholders returned nil, want error")
				}
				if !errors.Is(err, ErrInvalidPlaceholder) {
					t.Errorf("error = %v, want ErrInvalidPlaceholder", err)
				}
				return
			}
			if err != nil {
				t.Fatalf("ValidatePlaceholders: %v", err)
			}
		})
	}
}

func TestPromptPlaceholders(t *testing.T) {
	p := Prompt{
		ID:      "greeting",
		Version: mustVersion(t, "1.0.0"),
		Content: "Hello {{name}}, welcome to {{ topic }}. Hello again {{name}}.",
	}
	got, err := p.Placeholders()
	if err != nil {
		t.Fatalf("Placeholders: %v", err)
	}
	want := []string{"name", "topic"}
	if !slices.Equal(got, want) {
		t.Errorf("placeholders = %v, want %v", got, want)
	}
}

func TestPackRejectsInvalidPlaceholder(t *testing.T) {
	p := Pack{
		ID:      "builtin",
		Version: mustVersion(t, "1.0.0"),
		Scope:   ScopeBuiltin,
		Prompts: []Prompt{{
			ID:      "greeting",
			Version: mustVersion(t, "1.0.0"),
			Content: "Hello {{name",
		}},
	}
	err := p.Validate()
	if !errors.Is(err, ErrInvalidPack) {
		t.Errorf("error = %v, want ErrInvalidPack", err)
	}
	if !errors.Is(err, ErrInvalidPlaceholder) {
		t.Errorf("error = %v, want ErrInvalidPlaceholder", err)
	}
}
