package guard

import "regexp"

var (
	cpfFormattedRegex = regexp.MustCompile(`\d{3}\.\d{3}\.\d{3}-\d{2}`)
	cnpjFormattedRe   = regexp.MustCompile(`\d{2}\.\d{3}\.\d{3}/\d{4}-\d{2}`)
	cpfRawRegex       = regexp.MustCompile(`\b\d{11}\b`)
	cnpjRawRegex      = regexp.MustCompile(`\b\d{14}\b`)
)

// identityDocumentRules detects formatted and check-digit-valid raw CPF/CNPJ numbers.
func identityDocumentRules() []AnonymizeRule {
	return []AnonymizeRule{
		{
			Category: PIICategory("cpf"),
			Pattern:  cpfFormattedRegex,
		},
		{
			Category: PIICategory("cnpj"),
			Pattern:  cnpjFormattedRe,
		},
		{
			Category:   PIICategory("cpf"),
			Pattern:    cpfRawRegex,
			FilterFunc: func(s string) bool { return !isValidCPF(s) },
		},
		{
			Category:   PIICategory("cnpj"),
			Pattern:    cnpjRawRegex,
			FilterFunc: func(s string) bool { return !isValidCNPJ(s) },
		},
	}
}

func isValidCPF(digits string) bool {
	if len(digits) != 11 {
		return false
	}
	allSame := true
	for i := 1; i < 11; i++ {
		if digits[i] != digits[0] {
			allSame = false
			break
		}
	}
	if allSame {
		return false
	}
	sum := 0
	for i := 0; i < 9; i++ {
		sum += int(digits[i]-'0') * (10 - i)
	}
	d1 := (sum * 10) % 11
	if d1 == 10 {
		d1 = 0
	}
	if d1 != int(digits[9]-'0') {
		return false
	}
	sum = 0
	for i := 0; i < 10; i++ {
		sum += int(digits[i]-'0') * (11 - i)
	}
	d2 := (sum * 10) % 11
	if d2 == 10 {
		d2 = 0
	}
	return d2 == int(digits[10]-'0')
}

func isValidCNPJ(digits string) bool {
	if len(digits) != 14 {
		return false
	}
	allSame := true
	for i := 1; i < 14; i++ {
		if digits[i] != digits[0] {
			allSame = false
			break
		}
	}
	if allSame {
		return false
	}
	w1 := []int{5, 4, 3, 2, 9, 8, 7, 6, 5, 4, 3, 2}
	sum := 0
	for i := 0; i < 12; i++ {
		sum += int(digits[i]-'0') * w1[i]
	}
	d1 := sum % 11
	if d1 < 2 {
		d1 = 0
	} else {
		d1 = 11 - d1
	}
	if d1 != int(digits[12]-'0') {
		return false
	}
	w2 := []int{6, 5, 4, 3, 2, 9, 8, 7, 6, 5, 4, 3, 2}
	sum = 0
	for i := 0; i < 13; i++ {
		sum += int(digits[i]-'0') * w2[i]
	}
	d2 := sum % 11
	if d2 < 2 {
		d2 = 0
	} else {
		d2 = 11 - d2
	}
	return d2 == int(digits[13]-'0')
}
