package compliance

import (
	"testing"
)

func TestGroundingValidator_AllFactsPresent(t *testing.T) {
	v := NewGroundingValidator(GroundingConfig{
		Facts: []ImmutableFact{
			{Category: "company", Values: []string{"Maze", "Vico"}},
			{Category: "regulation", Values: []string{"LGPD"}},
		},
	})

	result := v.Validate("We comply with LGPD at Maze.")
	if !result.Valid {
		t.Errorf("expected valid, got missing=%v fabricated=%v", result.MissingFacts, result.Fabricated)
	}
}

func TestGroundingValidator_MissingFact(t *testing.T) {
	v := NewGroundingValidator(GroundingConfig{
		Facts: []ImmutableFact{
			{Category: "company", Values: []string{"Maze", "Vico"}},
		},
	})

	result := v.Validate("We comply with GDPR at Acme.")
	if result.Valid {
		t.Error("expected invalid — missing company fact")
	}
	if len(result.MissingFacts) == 0 {
		t.Error("expected MissingFacts to be non-empty")
	}
}

func TestGroundingValidator_FabricatedTerm(t *testing.T) {
	v := NewGroundingValidator(GroundingConfig{
		Facts: []ImmutableFact{
			{Category: "company", Values: []string{"Maze"}},
		},
		MaxFabricated: 0,
	})

	result := v.Validate("Maze works with QuantumCorp on AI.")
	if result.Valid {
		t.Error("expected invalid — fabricated term")
	}
	if len(result.Fabricated) == 0 {
		t.Error("expected Fabricated to be non-empty")
	}
}

func TestGroundingValidator_ForbiddenString(t *testing.T) {
	v := NewGroundingValidator(GroundingConfig{
		Facts: []ImmutableFact{
			{Category: "company", Values: []string{"Maze"}},
		},
		Forbidden: []string{"secret", "confidential"},
	})

	result := v.Validate("Maze shared secret data.")
	if result.Valid {
		t.Error("expected invalid — forbidden string found")
	}
	if len(result.ForbiddenFound) == 0 {
		t.Error("expected ForbiddenFound to be non-empty")
	}
}

func TestGroundingValidator_MaxFabricatedAllowance(t *testing.T) {
	v := NewGroundingValidator(GroundingConfig{
		Facts: []ImmutableFact{
			{Category: "company", Values: []string{"Maze"}},
		},
		MaxFabricated: 2,
	})

	result := v.Validate("Maze uses Kubernetes for deployment.")
	if !result.Valid {
		t.Errorf("expected valid (within allowance), got fabricated=%v", result.Fabricated)
	}
}

func TestGroundingValidator_MaxFabricatedExceeded(t *testing.T) {
	v := NewGroundingValidator(GroundingConfig{
		Facts: []ImmutableFact{
			{Category: "company", Values: []string{"Maze"}},
		},
		MaxFabricated: 1,
	})

	result := v.Validate("Maze uses Kubernetes and Terraform for deployment.")
	if result.Valid {
		t.Error("expected invalid — exceeded fabrication allowance")
	}
}

func TestGroundingValidator_NilOutput(t *testing.T) {
	v := NewGroundingValidator(GroundingConfig{
		Facts: []ImmutableFact{
			{Category: "company", Values: []string{"Maze"}},
		},
	})

	result := v.Validate("")
	if result.Valid {
		t.Error("expected invalid for empty output")
	}
}
