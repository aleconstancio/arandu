package main

import (
	"context"
	"fmt"

	"github.com/aleconstancio/arandu"
	"github.com/aleconstancio/arandu/flow"
	"github.com/aleconstancio/arandu/guard"
	"github.com/aleconstancio/arandu/prompt"
	"github.com/aleconstancio/arandu/tool"
)

type lookupInput struct {
	CustomerID string `json:"customer_id" jsonschema:"description=Customer identifier"`
}

type lookupOutput struct {
	Plan string `json:"plan"`
}

type demoModel struct{ step int }

func (m *demoModel) Complete(_ context.Context, req arandu.CompletionRequest) (arandu.Completion, error) {
	m.step++
	if m.step == 1 {
		return arandu.Completion{
			ToolCalls: []arandu.ToolCall{{
				ID:        "call_1",
				Name:      "lookup_plan",
				Arguments: []byte(`{"customer_id":"cust_42"}`),
			}},
		}, nil
	}
	return arandu.Completion{Text: "Customer cust_42 is on the Pro plan."}, nil
}

func main() {
	reg := tool.NewRegistry()
	reg.Register(tool.New(tool.Spec{
		Name:        "lookup_plan",
		Description: "Look up a customer's subscription plan",
		Privilege:   arandu.PrivilegeReadOnly,
	}, func(_ context.Context, in lookupInput) (lookupOutput, error) {
		return lookupOutput{Plan: "Pro (" + in.CustomerID + ")"}, nil
	}))

	eng := prompt.NewEngine(
		prompt.WithSystemPrompt("Answer concisely using tool results."),
		prompt.WithAnonymizer(guard.NewAnonymizer(guard.LGPDProfile())),
	)

	g := flow.StandardPipeline(eng, nil, flow.LLMNodeConfig{
		Model: &demoModel{},
		Tools: reg,
	})

	res, err := g.Execute(context.Background(), arandu.Scope{TenantID: "demo"}, flow.PipelineState{
		Input: "Check plan for cust_42 (contact: user@example.com)",
	})
	if err != nil {
		panic(err)
	}
	fmt.Println(res.State.Output.Text)
}
