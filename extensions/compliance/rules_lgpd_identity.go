package compliance

import "regexp"

// LGPDProfileWithIdentityDocuments returns the LGPD profile with the Brazilian
// identity-document rules (CPF and CNPJ) appended.
//
// CPF is personal data under LGPD, but the generic DefaultRules set has no rule
// for it. The identity-document rules live in their own file so the composition
// is explicit and reviewable, and so a caller that needs the historical profile
// can keep using LGPDProfile.
func LGPDProfileWithIdentityDocuments() []AnonymizeRule {
	rules := LGPDProfile()
	return append(rules, identityDocumentRules()...)
}

// identityDocumentRules detects formatted CPF (XXX.XXX.XXX-XX) and CNPJ
// (XX.XXX.XXX/XXXX-XX).
func identityDocumentRules() []AnonymizeRule {
	return []AnonymizeRule{
		{
			Category: PIICategory("cpf"),
			Pattern:  regexp.MustCompile(`\d{3}\.\d{3}\.\d{3}-\d{2}`),
		},
		{
			Category: PIICategory("cnpj"),
			Pattern:  regexp.MustCompile(`\d{2}\.\d{3}\.\d{3}/\d{4}-\d{2}`),
		},
	}
}
