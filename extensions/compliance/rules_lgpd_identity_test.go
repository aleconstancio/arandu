package compliance

import (
	"strings"
	"testing"
)

// TestLGPDProfileWithIdentityDocuments_RedactsCPFAndCNPJ pins the composition
// the façade uses for WithCompliance("lgpd").
func TestLGPDProfileWithIdentityDocuments_RedactsCPFAndCNPJ(t *testing.T) {
	a := NewAnonymizer(LGPDProfileWithIdentityDocuments())

	input := "CPF 123.456.789-09, CNPJ 12.345.678/0001-90, email joao@example.com"
	output, tm := a.AnonymizePII(input)

	for _, pii := range []string{"123.456.789-09", "12.345.678/0001-90", "joao@example.com"} {
		if strings.Contains(output, pii) {
			t.Errorf("LGPD profile did not redact %q: %s", pii, output)
		}
	}
	for _, token := range []string{"{{PII_CPF_", "{{PII_CNPJ_", "{{PII_EMAIL_"} {
		if !strings.Contains(output, token) {
			t.Errorf("expected %s token in %q", token, output)
		}
	}

	if got := a.Deanonymize(output, tm); got != input {
		t.Errorf("roundtrip failed: got %q, want %q", got, input)
	}
}
