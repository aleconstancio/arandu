package agent

// Router determines which stage to run next after a stage completes.
// Return the stage name to jump to, or "" to proceed to the next sequential stage.
// Return "end" to short-circuit the pipeline (no error, partial result).
type Router interface {
	Next(currentStage string, state *PipelineState) (string, error)
}

// StaticRouter is a Router backed by a fixed transition map.
// Keys are stage names, values are the next stage to run.
// A missing key means "proceed to next sequential stage".
// A value of "end" means "stop the pipeline now".
type StaticRouter struct {
	transitions map[string]string
}

func NewStaticRouter(transitions map[string]string) *StaticRouter {
	return &StaticRouter{transitions: transitions}
}

func (r *StaticRouter) Next(currentStage string, state *PipelineState) (string, error) {
	if r.transitions == nil {
		return "", nil
	}
	if target, ok := r.transitions[currentStage]; ok {
		return target, nil
	}
	return "", nil
}
