package adapters

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"

	"github.com/aleconstancio/arandu/v2/domain"
	"github.com/aleconstancio/arandu/v2/engine/core/agent"
	"github.com/aleconstancio/arandu/v2/engine/core/agent/tools"
)

func TestStaticIngesterWithString(t *testing.T) {
	si := &StaticIngester{}
	result, err := si.Ingest(context.Background(), "hello world")
	if err != nil {
		t.Fatalf("Ingest() error: %v", err)
	}
	if result.Content != "hello world" {
		t.Errorf("Content = %q, want %q", result.Content, "hello world")
	}
}

func TestStaticIngesterWithNonString(t *testing.T) {
	si := &StaticIngester{}
	result, err := si.Ingest(context.Background(), 42)
	if err != nil {
		t.Fatalf("Ingest() error: %v", err)
	}
	if result.Content != "42" {
		t.Errorf("Content = %q, want %q", result.Content, "42")
	}
}

func TestSimplePromptAssemblerReturnsRawInput(t *testing.T) {
	a := &SimplePromptAssembler{SystemPrompt: "You are helpful."}
	input := &agent.PipelineInput{Content: "user question"}
	result, err := a.Assemble(context.Background(), input)
	if err != nil {
		t.Fatalf("Assemble() error: %v", err)
	}
	if result.Preamble != "You are helpful." {
		t.Errorf("Preamble = %q, want %q", result.Preamble, "You are helpful.")
	}
	if result.Prompt != "user question" {
		t.Errorf("Prompt = %q, want %q", result.Prompt, "user question")
	}
}

func TestSimplePromptAssemblerEmptyPrompt(t *testing.T) {
	a := &SimplePromptAssembler{}
	input := &agent.PipelineInput{Content: "test"}
	result, err := a.Assemble(context.Background(), input)
	if err != nil {
		t.Fatalf("Assemble() error: %v", err)
	}
	if result.Preamble != "" {
		t.Errorf("Preamble = %q, want empty", result.Preamble)
	}
	if result.Prompt != "test" {
		t.Errorf("Prompt = %q, want %q", result.Prompt, "test")
	}
}

func TestStaticPersonaAdapterReturnsConfiguredPersona(t *testing.T) {
	p := &domain.ResolvedPersona{ID: "p1", Name: "test-persona"}
	a := &StaticPersonaAdapter{Persona: p}
	result, err := a.Select(context.Background(), &agent.PipelineInput{Content: "hi"})
	if err != nil {
		t.Fatalf("Select() error: %v", err)
	}
	if result.ID != "p1" {
		t.Errorf("ID = %q, want %q", result.ID, "p1")
	}
	if result.Name != "test-persona" {
		t.Errorf("Name = %q, want %q", result.Name, "test-persona")
	}
}

func TestStaticPersonaAdapterWithNilInput(t *testing.T) {
	p := &domain.ResolvedPersona{ID: "p2", Name: "another"}
	a := &StaticPersonaAdapter{Persona: p}
	result, err := a.Select(context.Background(), nil)
	if err != nil {
		t.Fatalf("Select() error: %v", err)
	}
	if result.ID != "p2" {
		t.Errorf("ID = %q, want %q", result.ID, "p2")
	}
}

func TestBaseToolAdapterDelegatesToInner(t *testing.T) {
	inner := tools.NewFuncTool(
		tools.ToolInfo{Name: "echo", Description: "echoes input", Parameters: map[string]any{"type": "object"}},
		func(_ context.Context, input json.RawMessage) (tools.ToolResponse, error) {
			return tools.TextResponse(string(input)), nil
		},
	)
	a := &BaseToolAdapter{Inner: inner}

	if a.Name() != "echo" {
		t.Errorf("Name() = %q, want %q", a.Name(), "echo")
	}
	if a.Description() != "echoes input" {
		t.Errorf("Description() = %q, want %q", a.Description(), "echoes input")
	}
	if a.Schema() == nil {
		t.Fatal("Schema() returned nil")
	}
}

func TestBaseToolAdapterExecuteSuccess(t *testing.T) {
	inner := tools.NewFuncTool(
		tools.ToolInfo{Name: "greet"},
		func(_ context.Context, _ json.RawMessage) (tools.ToolResponse, error) {
			return tools.TextResponse("hello"), nil
		},
	)
	a := &BaseToolAdapter{Inner: inner}
	raw, _ := json.Marshal(map[string]string{"name": "world"})

	result, err := a.Execute(context.Background(), raw)
	if err != nil {
		t.Fatalf("Execute() error: %v", err)
	}
	if result.IsError {
		t.Error("expected IsError=false")
	}
}

func TestBaseToolAdapterExecuteRunError(t *testing.T) {
	inner := tools.NewFuncTool(
		tools.ToolInfo{Name: "fail"},
		func(_ context.Context, _ json.RawMessage) (tools.ToolResponse, error) {
			return tools.ToolResponse{}, fmt.Errorf("tool failed")
		},
	)
	a := &BaseToolAdapter{Inner: inner}
	raw, _ := json.Marshal(map[string]string{})

	result, err := a.Execute(context.Background(), raw)
	if err != nil {
		t.Fatalf("Execute() error: %v", err)
	}
	if !result.IsError {
		t.Error("expected IsError=true when Run returns error")
	}
}
