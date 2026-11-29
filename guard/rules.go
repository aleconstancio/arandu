package guard

import (
	"regexp"
)

var (
	emailRegex = regexp.MustCompile(`[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}`)
	phoneRegex = regexp.MustCompile(`(?:\+\d{1,3}\s?\(?\d{2,3}\)?|\(\d{2,3}\)|\b\d{2,3})\s?\d{4,5}[\-\s]?\d{4}\b`)
	urlRegex   = regexp.MustCompile(`https?://[^\s<>\"']+`)
	addrRegex  = regexp.MustCompile(`(?:Rua|Avenida|Av\.|Al\.|Rod\.|Estrada|Travessa|Tv\.)\s+[A-Za-zÀ-ú\s]+,?\s*\d+(?:\s*[-–]\s*\d+)?(?:\s*,?\s*(?:Bloco|Sl\.|Sala|Ap\.|Apto\.?)\s*[A-Za-z0-9]+)?`)
	nameRegex  = regexp.MustCompile(
		`\p{Lu}\p{Ll}{2,}` +
			`(?:\s+` +
			`(?:de|da|do|dos|das|e)\s+` +
			`\p{Lu}\p{Ll}{2,}` +
			`|\s+\p{Lu}\p{Ll}{2,})` +
			`{1,3}`,
	)
)

// DefaultRules returns language-agnostic PII detection rules (email, phone, URL).
func DefaultRules() []AnonymizeRule {
	return []AnonymizeRule{
		{Category: PIIEmail, Pattern: emailRegex},
		{Category: PIIPhone, Pattern: phoneRegex},
		{Category: PIIURL, Pattern: urlRegex},
	}
}

// NameRule returns an opt-in heuristic rule for multi-word capitalized personal names.
func NameRule() AnonymizeRule {
	return AnonymizeRule{
		Category: PIIName,
		Pattern:  nameRegex,
	}
}

// LGPDProfile returns rules that strip PII categories (email, phone, URL, Brazilian addresses, CPF, and CNPJ).
func LGPDProfile() []AnonymizeRule {
	rules := append(DefaultRules(), AnonymizeRule{
		Category: PIIAddress,
		Pattern:  addrRegex,
	})
	return append(rules, identityDocumentRules()...)
}
