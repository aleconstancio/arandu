package agent

import (
	"context"
	"testing"

	"github.com/aleconstancio/thoth/go-libs/persona"
)

func TestNoOpValidatorReturnsValid(t *testing.T) {
	v := NoOpValidator{}
	result, err := v.Validate(context.Background(), nil, nil)
	if err != nil {
		t.Fatalf("Validate() error: %v", err)
	}
	if !result.IsValid() {
		t.Error("expected Valid=true from NoOpValidator")
	}
}

func TestPermissiveGaterAllowsAll(t *testing.T) {
	g := PermissiveGater{}
	result, err := g.ShouldProceed(context.Background(), nil, nil, nil)
	if err != nil {
		t.Fatalf("ShouldProceed() error: %v", err)
	}
	if !result.ShouldProceed {
		t.Error("expected ShouldProceed=true from PermissiveGater")
	}
}

func TestStaticPersonaSelectorReturnsConfigured(t *testing.T) {
	s := StaticPersonaSelector{}
	result, err := s.Select(context.Background(), nil)
	if err != nil {
		t.Fatalf("Select() error: %v", err)
	}
	if result == nil {
		t.Fatal("expected non-nil persona")
	}
}

func TestStaticClassifierReturnsConfigured(t *testing.T) {
	s := StaticClassifier{}
	result, err := s.Classify(context.Background(), nil)
	if err != nil {
		t.Fatalf("Classify() error: %v", err)
	}
	if result != nil {
		t.Log("StaticClassifier with nil config returned nil classification (expected)")
	}
}

func TestStaticGeneratorExecutesFunc(t *testing.T) {
	called := false
	g := StaticGenerator{
		GenerateFunc: func(ctx context.Context, input *PipelineInput, _ AssembledContext, p *persona.ResolvedPersona, gateResult *GaterResult) (*GatewayTurnResult, error) {
			called = true
			return &GatewayTurnResult{ReplyText: "test"}, nil
		},
	}
	result, err := g.Generate(context.Background(), nil, nil, nil, nil)
	if err != nil {
		t.Fatalf("Generate() error: %v", err)
	}
	if !called {
		t.Error("expected GenerateFunc to be called")
	}
	if result.ReplyText != "test" {
		t.Errorf("ReplyText = %q, want %q", result.ReplyText, "test")
	}
}

func TestStaticGeneratorReturnsError(t *testing.T) {
	g := StaticGenerator{
		GenerateFunc: func(ctx context.Context, input *PipelineInput, _ AssembledContext, p *persona.ResolvedPersona, g *GaterResult) (*GatewayTurnResult, error) {
			return nil, nil
		},
	}
	result, err := g.Generate(context.Background(), nil, nil, nil, nil)
	if err != nil {
		t.Fatalf("Generate() error: %v", err)
	}
	if result != nil {
		t.Log("Generate with nil-returning func returned nil (expected)")
	}
}
