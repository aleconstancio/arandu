package compliance

import (
	"context"
	"testing"
)

func TestPipelineAnonymizePrompt(t *testing.T) {
	a := NewAnonymizer(nil)
	p := NewPipelineAnonymizer(a)

	input := "Olá, sou Maria Silva e meu email é maria@test.com"
	anonymized, tm := p.AnonymizePrompt(input)

	if anonymized == input {
		t.Error("expected prompt to be anonymized")
	}
	if tm.Len() == 0 {
		t.Error("expected tokens to be returned")
	}
}

func TestPipelineDeanonymizeResponse(t *testing.T) {
	a := NewAnonymizer(nil)
	p := NewPipelineAnonymizer(a)

	input := "Olá, sou Maria Silva e meu email é maria@test.com"
	_, tm := p.AnonymizePrompt(input)

	response := "Olá {{PII_NAME_1}}, sua solicitação foi enviada para {{PII_EMAIL_0}}"
	deanonymized := p.DeanonymizeResponse(response, tm)

	expected := "Olá Maria Silva, sua solicitação foi enviada para maria@test.com"
	if deanonymized != expected {
		t.Errorf("got %q, want %q", deanonymized, expected)
	}
}

func TestPipelineRoundTrip(t *testing.T) {
	a := NewAnonymizer(nil)
	p := NewPipelineAnonymizer(a)

	original := "João Silva (joao@vico.ai) ligou ontem"
	anonymized, tm := p.AnonymizePrompt(original)

	llmResponse := "Resposta para " + anonymized
	response := p.DeanonymizeResponse(llmResponse, tm)

	if response != "Resposta para "+original {
		t.Errorf("roundtrip failed: got %q, want %q", response, "Resposta para "+original)
	}
}

func TestPIIRedactionHook(t *testing.T) {
	a := NewAnonymizer(nil)
	hook := NewPIIRedactionHook(a)

	if hook.Name() != "pii-redaction" {
		t.Errorf("expected name pii-redaction, got %q", hook.Name())
	}
}

func TestPIIRedactionHookDeanonymizes(t *testing.T) {
	a := NewAnonymizer(nil)
	hook := NewPIIRedactionHook(a)

	input := "Olá, sou Maria Silva e meu email é maria@test.com"
	anonymized, tm := a.AnonymizePII(input)

	ctx := ContextWithTokenMap(context.Background(), tm)

	result, err := hook.AfterGeneration(ctx, anonymized, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result != input {
		t.Errorf("got %q, want %q", result, input)
	}
}

func TestPIIRedactionHookNoopWithoutTokenMap(t *testing.T) {
	a := NewAnonymizer(nil)
	hook := NewPIIRedactionHook(a)

	output := "no PII here"
	result, err := hook.AfterGeneration(context.Background(), output, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result != output {
		t.Errorf("expected unchanged output, got %q", result)
	}
}
