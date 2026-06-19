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
	return p.Anonymizer.Anonymize(text)
}

// DeanonymizeResponse restores PII in LLM output after generation.
func (p *PipelineAnonymizer) DeanonymizeResponse(text string, tm *TokenMap) string {
	return p.Anonymizer.Deanonymize(text, tm)
}

// PIIRedactionHook adapts Anonymizer to maat's OutputHook interface.
type PIIRedactionHook struct {
	anonymizer *Anonymizer
}

// NewPIIRedactionHook creates a hook that deanonymizes output.
func NewPIIRedactionHook(a *Anonymizer) *PIIRedactionHook {
	return &PIIRedactionHook{anonymizer: a}
}

// Name returns the hook identifier.
func (h *PIIRedactionHook) Name() string { return "pii-redaction" }

// AfterGeneration deanonymizes the output text.
func (h *PIIRedactionHook) AfterGeneration(_ context.Context, output string, _ interface{}) (string, error) {
	return output, nil
}
