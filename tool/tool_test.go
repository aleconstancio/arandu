package tool_test

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/aleconstancio/arandu"
	"github.com/aleconstancio/arandu/guard"
	"github.com/aleconstancio/arandu/tool"
)

type echoIn struct {
	Text string `json:"text"`
}

type echoOut struct {
	Echo string `json:"echo"`
}

type memSpill struct {
	saved map[string]string
}

func (m *memSpill) PutEvidence(_ context.Context, _ arandu.Scope, uri, content string, _ arandu.TrustLevel) (string, error) {
	id := "ev_1"
	m.saved[id] = uri + ":" + content
	return id, nil
}

type stubModel struct {
	calls []arandu.Completion
	idx   int
}

func (s *stubModel) Complete(_ context.Context, _ arandu.CompletionRequest) (arandu.Completion, error) {
	c := s.calls[s.idx]
	s.idx++
	return c, nil
}

func TestGenericToolAndSpill(t *testing.T) {
	reg := tool.NewRegistry()
	reg.Register(tool.New(tool.Spec{
		Name:          "fetch",
		Description:   "fetch text",
		Privilege:     arandu.PrivilegeReadOnly,
		TaintsSession: true,
	}, func(_ context.Context, in echoIn) (echoOut, error) {
		return echoOut{Echo: strings.Repeat(in.Text, 50)}, nil
	}))

	sp := &memSpill{saved: map[string]string{}}
	model := &stubModel{calls: []arandu.Completion{
		{ToolCalls: []arandu.ToolCall{{ID: "c1", Name: "fetch", Arguments: json.RawMessage(`{"text":"abcdef"}`)}}},
		{Text: "done"},
	}}

	var batches int
	runner := tool.NewRunner(model, reg,
		tool.WithMiddleware(tool.SpillMiddleware(sp, 64)),
		tool.WithOnToolBatch(func(_ context.Context, _ []arandu.Message) error {
			batches++
			return nil
		}),
	)

	ctx := arandu.WithScope(context.Background(), arandu.Scope{TenantID: "t1"})
	var events []arandu.Event
	res, err := runner.Run(ctx, arandu.CompletionRequest{
		Model:    "m1",
		Messages: []arandu.Message{{Role: arandu.RoleUser, Content: "hi"}},
	}, func(e arandu.Event) { events = append(events, e) })
	if err != nil {
		t.Fatal(err)
	}
	if res.Completion.Text != "done" || batches != 1 {
		t.Fatalf("unexpected result: text=%q batches=%d", res.Completion.Text, batches)
	}
	if res.Trust != arandu.TrustUntrustedExternal {
		t.Fatalf("expected tainted session trust, got %v", res.Trust)
	}
	if len(sp.saved) != 1 {
		t.Fatalf("expected 1 spilled evidence, got %d", len(sp.saved))
	}
	if len(events) < 4 {
		t.Fatalf("expected tool + text events, got %d", len(events))
	}
}

func TestWithApprovedCallsBypassesGateOnResume(t *testing.T) {
	reg := tool.NewRegistry()
	reg.Register(tool.New(tool.Spec{
		Name:      "send_notice",
		Privilege: arandu.PrivilegePrivileged,
	}, func(_ context.Context, _ echoIn) (echoOut, error) {
		return echoOut{Echo: "dispatched"}, nil
	}))

	req := arandu.CompletionRequest{
		Model: "m1",
		Messages: []arandu.Message{
			{Role: arandu.RoleUser, Content: "doc", Trust: arandu.TrustUntrustedExternal},
		},
	}

	callModel := func() *stubModel {
		return &stubModel{calls: []arandu.Completion{
			{ToolCalls: []arandu.ToolCall{{ID: "c1", Name: "send_notice", Arguments: json.RawMessage(`{"text":"x"}`)}}},
			{Text: "done"},
		}}
	}

	// Unapproved call must trigger HITL approval error.
	gateMW := tool.GateMiddleware(reg, &guard.IFCGate{}, func() arandu.TrustLevel { return arandu.TrustUntrustedExternal })
	unapproved := tool.NewRunner(callModel(), reg, tool.WithMiddleware(gateMW))
	if _, err := unapproved.Run(context.Background(), req, nil); !errors.Is(err, arandu.ErrApprovalRequired) {
		t.Fatalf("expected ErrApprovalRequired without approval, got %v", err)
	}

	// Same call with WithApprovedCalls must pass GateMiddleware on resume.
	approved := tool.NewRunner(callModel(), reg, tool.WithMiddleware(gateMW), tool.WithApprovedCalls("c1"))
	res, err := approved.Run(context.Background(), req, nil)
	if err != nil {
		t.Fatalf("expected approved call to execute, got %v", err)
	}
	if res.Completion.Text != "done" {
		t.Fatalf("unexpected completion %+v", res.Completion)
	}
}
