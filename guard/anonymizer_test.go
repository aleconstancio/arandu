package guard

import (
	"strings"
	"testing"
)

func TestAnonymizeEmail(t *testing.T) {
	a := NewAnonymizer(nil)
	input := "Contact me at joao@example.com for details"
	output, tm := a.AnonymizePII(input)

	if output == input {
		t.Fatal("expected output to differ from input")
	}
	if tm.Len() != 1 {
		t.Fatalf("expected 1 token, got %d", tm.Len())
	}
	if !strings.Contains(output, "{{PII_EMAIL_0}}") {
		t.Errorf("expected token in output, got: %s", output)
	}

	deanonymized := a.Deanonymize(output, tm)
	if deanonymized != input {
		t.Errorf("roundtrip failed: got %q, want %q", deanonymized, input)
	}
}

func TestAnonymizePhone(t *testing.T) {
	a := NewAnonymizer(nil)
	input := "Call (11) 99999-1234 for info"
	output, tm := a.AnonymizePII(input)

	if tm.Len() != 1 {
		t.Fatalf("expected 1 token, got %d", tm.Len())
	}

	deanonymized := a.Deanonymize(output, tm)
	if deanonymized != input {
		t.Errorf("roundtrip failed: got %q, want %q", deanonymized, input)
	}
}

func TestAnonymizeName(t *testing.T) {
	a := NewAnonymizer([]AnonymizeRule{NameRule()})
	input := "Maria Silva sent the report"
	output, tm := a.AnonymizePII(input)

	if tm.Len() != 1 {
		t.Fatalf("expected 1 token, got %d", tm.Len())
	}
	if !strings.Contains(output, "{{PII_NAME_0}}") {
		t.Errorf("expected name token, got: %s", output)
	}

	deanonymized := a.Deanonymize(output, tm)
	if deanonymized != input {
		t.Errorf("roundtrip failed: got %q, want %q", deanonymized, input)
	}
}

func TestAnonymizeMultiple(t *testing.T) {
	a := NewAnonymizer(LGPDProfile())
	input := "joao@email.com lives at Rua Augusta, 1200"
	output, tm := a.AnonymizePII(input)

	if tm.Len() < 2 {
		t.Fatalf("expected at least 2 tokens, got %d", tm.Len())
	}

	deanonymized := a.Deanonymize(output, tm)
	if deanonymized != input {
		t.Errorf("roundtrip failed: got %q, want %q", deanonymized, input)
	}
}

func TestAnonymizeNoPII(t *testing.T) {
	a := NewAnonymizer(nil)
	input := "The quick brown fox jumps over the lazy dog"
	output, tm := a.AnonymizePII(input)

	if output != input {
		t.Errorf("expected no change, got: %s", output)
	}
	if tm.Len() != 0 {
		t.Errorf("expected 0 tokens, got %d", tm.Len())
	}
}

func TestTokenMapAccessors(t *testing.T) {
	a := NewAnonymizer(nil)
	input := "Contact joao@example.com or call (11) 99999-1234"
	_, tm := a.AnonymizePII(input)

	if tm.Len() != 2 {
		t.Fatalf("expected 2 tokens, got %d", tm.Len())
	}

	count := 0
	tm.Range(func(token string, entry TokenEntry) {
		if entry.Original == "" {
			t.Errorf("empty original for token %s", token)
		}
		count++
	})
	if count != 2 {
		t.Errorf("Range visited %d entries, want 2", count)
	}
}

func TestDeanonymizeMissingToken(t *testing.T) {
	a := NewAnonymizer(nil)
	tm := NewTokenMap()

	input := "Hello {{PII_NAME_0}} world"
	output := a.Deanonymize(input, tm)

	if output != input {
		t.Errorf("expected missing token preserved, got: %s", output)
	}
}
