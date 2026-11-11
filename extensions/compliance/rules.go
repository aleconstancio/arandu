package compliance

import (
	"regexp"
	"strings"
)

// commonLegalTerms contains Portuguese legal terms that should not be treated as names.
var commonLegalTerms = map[string]bool{
	"art": true, "lei": true, "decreto": true, "portaria": true,
	"resolução": true, "instrução": true, "norma": true, "regulamento": true,
	"ato": true, "código": true, "constituição": true, "medida": true,
	"tratado": true, "convenção": true, "protocolo": true, "acordo": true,
	"termo": true, "compromisso": true, "pacto": true, "convenio": true,
	"estatuto": true, "plano": true, "programa": true, "projeto": true,
	"tribunal": true, "justiça": true, "direito": true, "processo": true,
	"jurisprudência": true, "doutrina": true, "precedente": true,
	"recurso": true, "ação": true, "petição": true, "sentença": true,
	"despacho": true, "acórdão": true, "ementa": true, "súmula": true,
	"comarca": true, "vara": true, "circunscrição": true,
	"requerente": true, "requerido": true, "autora": true, "réu": true,
	"apelante": true, "apelado": true, "embargante": true, "embargado": true,
}

// isLegalTerm checks if a name-like match is actually a common legal term.
func isLegalTerm(match string) bool {
	// Extract the first word (before any space)
	firstWord := match
	if idx := strings.IndexByte(match, ' '); idx > 0 {
		firstWord = match[:idx]
	}
	firstWord = strings.ToLower(firstWord)
	return commonLegalTerms[firstWord]
}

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
			// Require 2-4 words, each word 3+ characters (1 uppercase + 2 lowercase minimum).
			// This avoids matching single capitalized words ("Lei", "Art", "§") and
			// short abbreviations. Prepositions (de/da/do/dos/das/e) are allowed between words.
			// Common legal terms are filtered out via FilterFunc.
			Pattern: regexp.MustCompile(
				`\p{Lu}\p{Ll}{2,}` + // first word: uppercase + at least 2 lowercase
					`(?:\s+` + // space
					`(?:de|da|do|dos|das|e)\s+` + // optional preposition
					`\p{Lu}\p{Ll}{2,}` + // next word
					`|\s+\p{Lu}\p{Ll}{2,})` + // OR just next word (no preposition)
					`{1,3}`, // 1-3 more words (total 2-4)
			),
			FilterFunc: isLegalTerm, // skip common legal terms
		},
	}
}

// LGPDProfile returns rules that strip all PII categories for LGPD compliance.
func LGPDProfile() []AnonymizeRule {
	return DefaultRules()
}

// VicoProfile returns Vico-specific compliance rules (LGPD + extended patterns).
//
// Deprecated: the Vico profile belongs to Vico's pack. Arandu core should not
// name a vertical product; use a product-defined compliance profile instead.
func VicoProfile() []AnonymizeRule {
	rules := DefaultRules()

	// Add CPF pattern (Brazilian tax ID: XXX.XXX.XXX-XX)
	rules = append(rules, AnonymizeRule{
		Category: PIICategory("cpf"),
		Pattern:  regexp.MustCompile(`\d{3}\.\d{3}\.\d{3}-\d{2}`),
	})

	return rules
}
