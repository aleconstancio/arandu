package compliance

type Anonymizer struct{}

func NewAnonymizer() *Anonymizer { return &Anonymizer{} }

func (a *Anonymizer) Anonymize(text string) (string, error) {
	return text, nil
}
