package guard

import (
	"strings"
	"testing"
)

func TestDefaultRules_ContainsAllCategories(t *testing.T) {
	rules := DefaultRules()
	categories := make(map[PIICategory]bool)
	for _, r := range rules {
		categories[r.Category] = true
	}

	for _, cat := range []PIICategory{PIIEmail, PIIPhone, PIIURL} {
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

	input := "joao@email.com call (11) 99999-1234"
	output, tm := a.AnonymizePII(input)

	if tm.Len() < 2 {
		t.Errorf("expected at least 2 tokens, got %d: %s", tm.Len(), output)
	}

	deanonymized := a.Deanonymize(output, tm)
	if deanonymized != input {
		t.Errorf("roundtrip failed: got %q, want %q", deanonymized, input)
	}
}

func TestPhoneRegexPreservesHexCitationIDs(t *testing.T) {
	a := NewAnonymizer(LGPDProfile())
	input := "Cite [clm-a489c654a3d612235985251fb75b5159] [clm-612235985251f] [clm-a612235985251] or call +55 11 99999-1234"
	output, _ := a.AnonymizePII(input)
	for _, id := range []string{"[clm-a489c654a3d612235985251fb75b5159]", "[clm-612235985251f]", "[clm-a612235985251]"} {
		if !strings.Contains(output, id) {
			t.Fatalf("citation anchor %s corrupted by PII anonymizer: %q", id, output)
		}
	}
	if strings.Contains(output, "99999-1234") {
		t.Fatalf("expected phone number to be anonymized: %q", output)
	}
}
