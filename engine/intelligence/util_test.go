package intelligence

import (
	"testing"
)

func TestTokenize(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  []string
	}{
		{"empty", "", nil},
		{"simple", "hello world", []string{"hello", "world"}},
		{"punctuation", "hello, world!", []string{"hello", "world"}},
		{"parentheses", "(test) phrase", []string{"test", "phrase"}},
		{"quotes", `"hello" there`, []string{"hello", "there"}},
		{"newlines", "line1\nline2\rline3", []string{"line1", "line2", "line3"}},
		{"mixed", "Hello! How are (you)?", []string{"hello", "how", "are", "you"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Tokenize(tt.input)
			if len(got) != len(tt.want) {
				t.Errorf("Tokenize() = %v (len=%d), want %v (len=%d)", got, len(got), tt.want, len(tt.want))
				return
			}
			for i := range got {
				if got[i] != tt.want[i] {
					t.Errorf("Tokenize()[%d] = %q, want %q", i, got[i], tt.want[i])
				}
			}
		})
	}
}

func TestCollapseWhitespace(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{"empty", "", ""},
		{"already clean", "hello world", "hello world"},
		{"extra spaces", "hello   world", "hello world"},
		{"tabs and newlines", "hello\t\nworld\n", "hello world"},
		{"leading/trailing", "  hello world  ", "hello world"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := CollapseWhitespace(tt.input); got != tt.want {
				t.Errorf("CollapseWhitespace() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestLevenshteinDistance(t *testing.T) {
	tests := []struct {
		name string
		s, t string
		want int
	}{
		{"empty to empty", "", "", 0},
		{"empty to non-empty", "", "abc", 3},
		{"non-empty to empty", "abc", "", 3},
		{"identical", "hello", "hello", 0},
		{"one substitution", "cat", "car", 1},
		{"one insertion", "cat", "cats", 1},
		{"one deletion", "cats", "cat", 1},
		{"transposition", "book", "back", 2},
		{"unicode", "café", "cafe", 1},
		{"completely different", "abc", "xyz", 3},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := LevenshteinDistance(tt.s, tt.t); got != tt.want {
				t.Errorf("LevenshteinDistance(%q, %q) = %d, want %d", tt.s, tt.t, got, tt.want)
			}
		})
	}
}

func TestFuzzyMatchToken(t *testing.T) {
	tests := []struct {
		name  string
		token string
		kw    string
		want  bool
	}{
		{"exact match", "philosophy", "philosophy", true},
		{"small typo", "philosphy", "philosophy", true},
		{"two char diff", "abce", "abxy", false},
		{"short token <4", "cat", "dog", false},
		{"short kw <4", "dog", "cat", false},
		{"length diff >3", "short", "thisislonger", false},
		{"empty token", "", "test", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := FuzzyMatchToken(tt.token, tt.kw); got != tt.want {
				t.Errorf("FuzzyMatchToken(%q, %q) = %v, want %v", tt.token, tt.kw, got, tt.want)
			}
		})
	}
}

func TestContainsAny(t *testing.T) {
	tests := []struct {
		name    string
		text    string
		phrases []string
		want    bool
	}{
		{"empty text", "", []string{"test"}, false},
		{"empty phrases", "test", nil, false},
		{"found", "hello world", []string{"world"}, true},
		{"not found", "hello world", []string{"xyz"}, false},
		{"multiple", "hello world", []string{"xyz", "world"}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ContainsAny(tt.text, tt.phrases); got != tt.want {
				t.Errorf("ContainsAny(%q, %v) = %v, want %v", tt.text, tt.phrases, got, tt.want)
			}
		})
	}
}

func TestMin(t *testing.T) {
	tests := []struct {
		name          string
		a, b, c, want int
	}{
		{"a is min", 1, 5, 10, 1},
		{"b is min", 10, 2, 5, 2},
		{"c is min", 10, 5, 3, 3},
		{"all equal", 5, 5, 5, 5},
		{"negative", -5, 0, 10, -5},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := min(tt.a, tt.b, tt.c); got != tt.want {
				t.Errorf("min(%d, %d, %d) = %d, want %d", tt.a, tt.b, tt.c, got, tt.want)
			}
		})
	}
}
