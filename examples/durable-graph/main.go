package main

import (
	"context"
	"fmt"

	"github.com/aleconstancio/arandu"
	"github.com/aleconstancio/arandu/flow"
	"github.com/aleconstancio/arandu/run"
)

type countState struct{ N int }

func main() {
	ctx := context.Background()
	st := run.NewMemoryStore()
	created, err := st.Create(ctx, &run.CreateRequest{TenantID: "demo", Kind: "counter"})
	if err != nil {
		panic(err)
	}
	g := flow.NewGraph[countState]("counter", flow.WithRunStore(st, created.Run.ID))
	g.AddNode("inc", func(_ context.Context, s *countState, _ func(arandu.Event)) (string, error) {
		s.N++
		if s.N < 3 {
			return "inc", nil
		}
		return "", nil
	})
	res, err := g.Execute(ctx, arandu.Scope{TenantID: "demo"}, countState{})
	if err != nil {
		panic(err)
	}
	fmt.Println("steps:", res.Steps, "N:", res.State.N)
}
