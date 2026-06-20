package compliance

import "sync"

type Anonymizer struct{}

func NewAnonymizer(rules []Rule) *Anonymizer { return &Anonymizer{} }
func (a *Anonymizer) Anonymize(text string) (string, *TokenMap) { return text, &TokenMap{} }

type Rule struct{}
func VicoProfile() []Rule { return nil }

type PipelineAnonymizer struct{ a *Anonymizer }
func NewPipelineAnonymizer(a *Anonymizer) *PipelineAnonymizer { return &PipelineAnonymizer{a: a} }
func (p *PipelineAnonymizer) AnonymizePrompt(text string) (string, *TokenMap) { return text, &TokenMap{} }
func (p *PipelineAnonymizer) DeanonymizeResponse(text string, tm *TokenMap) string { return text }

type TokenMap struct {
	mu     sync.RWMutex
	tokens map[string]TokenEntry
}
func (tm *TokenMap) Len() int { return 0 }
func (tm *TokenMap) Range(fn func(token string, entry TokenEntry)) {}

type TokenEntry struct {
	Category string
}
