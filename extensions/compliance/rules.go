package compliance

import "regexp"

// DefaultRules returns the standard PII detection rules for Brazilian data.
func DefaultRules() []AnonymizeRule {
	return []AnonymizeRule{
		{
			Category: PIIEmail,
			Pattern:  regexp.MustCompile(`[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}`),
		},
		{
			Category: PIIPhone,
			Pattern:  regexp.MustCompile(`(?:\+55\s?)?\(?\d{2}\)?\s?\d{4,5}[\-\s]?\d{4}`),
		},
		{
			Category: PIIURL,
			Pattern:  regexp.MustCompile(`https?://[^\s<>\"']+`),
		},
		{
			Category: PIIAddress,
			Pattern:  regexp.MustCompile(`(?:Rua|Avenida|Av\.|Al\.|Rod\.|Estrada|Travessa|Tv\.)\s+[A-Za-zÀ-ú\s]+,?\s*\d+(?:\s*[-–]\s*\d+)?(?:\s*,?\s*(?:Bloco|Bloco|Sl\.|Sala|Ap\.|Apto\.?)\s*[A-Za-z0-9]+)?`),
		},
		{
			Category: PIIName,
			Pattern:  regexp.MustCompile(`\p{Lu}\p{Ll}+(?:\s+(?:de|da|do|dos|das|e)\s+\p{Lu}\p{Ll}+|\s+\p{Lu}\p{Ll}+)+`),
		},
	}
}

// LGPDProfile returns rules that strip all PII categories for LGPD compliance.
func LGPDProfile() []AnonymizeRule {
	return DefaultRules()
}

// VicoProfile returns Vico-specific compliance rules (LGPD + extended patterns).
func VicoProfile() []AnonymizeRule {
	rules := DefaultRules()

	// Add CPF pattern (Brazilian tax ID: XXX.XXX.XXX-XX)
	rules = append(rules, AnonymizeRule{
		Category: PIICategory("cpf"),
		Pattern:  regexp.MustCompile(`\d{3}\.\d{3}\.\d{3}-\d{2}`),
	})

	return rules
}
