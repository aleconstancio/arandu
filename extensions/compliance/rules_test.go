package compliance

import (
	"testing"
)

func TestDefaultRules_ContainsAllCategories(t *testing.T) {
	rules := DefaultRules()
	categories := make(map[PIICategory]bool)
	for _, r := range rules {
		categories[r.Category] = true
	}

	for _, cat := range []PIICategory{PIIName, PIIEmail, PIIPhone, PIIAddress, PIIURL} {
		if !categories[cat] {
			t.Errorf("missing rule for category %q", cat)
		}
	}
}

func TestDefaultRules_AllPatternsCompile(t *testing.T) {
	rules := DefaultRules()
	for i, r := range rules {
		if r.Pattern == nil {
			t.Errorf("rule %d: nil Pattern", i)
		}
		if r.Category == "" {
			t.Errorf("rule %d: empty Category", i)
		}
	}
}

func TestLGPDProfile_StripsAll(t *testing.T) {
	rules := LGPDProfile()
	a := NewAnonymizer(rules)

	input := "João Silva (joao@email.com) call (11) 99999-1234"
	output, tm := a.AnonymizePII(input)

	if tm.Len() < 2 {
		t.Errorf("expected at least 2 tokens, got %d: %s", tm.Len(), output)
	}

	deanonymized := a.Deanonymize(output, tm)
	if deanonymized != input {
		t.Errorf("roundtrip failed: got %q, want %q", deanonymized, input)
	}
}

func TestVicoProfile_InheritsLGPD(t *testing.T) {
	rules := VicoProfile()
	a := NewAnonymizer(rules)

	input := "Contact Maria at maria@vico.ai or (11) 88888-5555"
	output, tm := a.AnonymizePII(input)

	if tm.Len() < 2 {
		t.Errorf("expected at least 2 tokens, got %d: %s", tm.Len(), output)
	}

	deanonymized := a.Deanonymize(output, tm)
	if deanonymized != input {
		t.Errorf("roundtrip failed: got %q, want %q", deanonymized, input)
	}
}
