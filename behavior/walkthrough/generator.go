package walkthrough

import "context"

// Generator produces the stops for one walkthrough. Implementations may call a
// model or any other source; the engine itself never performs network or LLM
// calls. Generate receives a validated request and must not mutate it. Stops
// may be returned in any order: the engine validates, sorts and numbers them.
type Generator interface {
	Generate(ctx context.Context, req *Request) ([]Stop, error)
}
