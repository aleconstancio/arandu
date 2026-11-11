package arandu

import (
	"context"
	"testing"
)

// TestServerChat_DefaultPathDoesNotPanic is a regression test for a nil
// interface trap introduced with the compliance wiring.
//
// Server.complianceAnonymizer was a *compliance.PipelineAnonymizer. When
// compliance is disabled that is a nil pointer, and assigning it to the
// adapters.SimplePromptAssembler.Anonymizer interface field produces a
// non-nil interface holding a nil pointer. The assembler then checks
// "if a.Anonymizer != nil" (true), calls Anonymize, and dereferences nil.
//
// The result was a panic on the most common configuration: Chat with neither
// WithMemoryStore nor WithPromptEngine and no compliance profile. It shipped
// in v2.5.0.
func TestServerChat_DefaultPathDoesNotPanic(t *testing.T) {
	srv := NewServer(WithOpenRouter("test-key"))
	if err := srv.wire(); err != nil {
		t.Fatalf("wire: %v", err)
	}
	installCaptureLLM(srv, &captureLLM{})

	defer func() {
		if recovered := recover(); recovered != nil {
			t.Fatalf("default Chat path panicked: %v", recovered)
		}
	}()

	if _, err := srv.Chat(context.Background(), ChatRequest{Message: "ola"}); err != nil {
		t.Fatalf("Chat: %v", err)
	}
}

// TestWire_ComplianceDisabledLeavesNoAnonymizer asserts the field is a true nil
// interface when no profile is configured, which is the property that keeps the
// assembler's nil check honest.
func TestWire_ComplianceDisabledLeavesNoAnonymizer(t *testing.T) {
	srv := NewServer(WithOpenRouter("test-key"))
	if err := srv.wire(); err != nil {
		t.Fatalf("wire: %v", err)
	}
	if srv.complianceAnonymizer != nil {
		t.Fatalf("compliance disabled but anonymizer is non-nil (%T)", srv.complianceAnonymizer)
	}
}
