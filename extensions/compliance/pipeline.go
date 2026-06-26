package compliance

import "context"

// PipelineAnonymizer wraps Anonymizer as a composable for agent pipelines.
type PipelineAnonymizer struct {
	Anonymizer *Anonymizer
}

// NewPipelineAnonymizer creates a pipeline composable from an Anonymizer.
func NewPipelineAnonymizer(a *Anonymizer) *PipelineAnonymizer {
	return &PipelineAnonymizer{Anonymizer: a}
}

// AnonymizePrompt strips PII from user input before LLM call.
func (p *PipelineAnonymizer) AnonymizePrompt(text string) (string, *TokenMap) {
	return p.Anonymizer.AnonymizePII(text)
}

// Anonymize anonymizes PII in text and discards the token map.
// This satisfies the compliance.Anonymizer interface.
func (p *PipelineAnonymizer) Anonymize(ctx context.Context, text string) (string, error) {
	return p.Anonymizer.Anonymize(ctx, text)
}

// DeanonymizeResponse restores PII in LLM output after generation.
func (p *PipelineAnonymizer) DeanonymizeResponse(text string, tm *TokenMap) string {
	return p.Anonymizer.Deanonymize(text, tm)
}

// PIIRedactionHook adapts Anonymizer to prompt's OutputHook interface.
// It restores PII tokens in LLM output by reading the TokenMap from the context.
type PIIRedactionHook struct {
	anonymizer *Anonymizer
}

// NewPIIRedactionHook creates a hook that deanonymizes output.
func NewPIIRedactionHook(a *Anonymizer) *PIIRedactionHook {
	return &PIIRedactionHook{anonymizer: a}
}

// Name returns the hook identifier.
func (h *PIIRedactionHook) Name() string { return "pii-redaction" }

// AfterGeneration restores PII tokens in the LLM output using the TokenMap
// stored in the context via ContextWithTokenMap. If no TokenMap is present,
// the output is returned unchanged.
func (h *PIIRedactionHook) AfterGeneration(ctx context.Context, output string, _ interface{}) (string, error) {
	tm, ok := TokenMapFromContext(ctx)
	if !ok || tm == nil {
		return output, nil
	}
	return h.anonymizer.Deanonymize(output, tm), nil
}
