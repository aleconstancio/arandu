package chain

import (
	"context"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
)

// mockToolExecutor returns predefined results for tool calls.
type mockToolExecutor struct {
	results map[string]any
	errors  map[string]error
}

func newMockToolExecutor() *mockToolExecutor {
	return &mockToolExecutor{
		results: make(map[string]any),
		errors:  make(map[string]error),
	}
}

func (m *mockToolExecutor) Execute(_ context.Context, toolName string, _ map[string]any) (any, error) {
	if err, ok := m.errors[toolName]; ok {
		return nil, err
	}
	if result, ok := m.results[toolName]; ok {
		return result, nil
	}
	return nil, fmt.Errorf("unknown tool: %s", toolName)
}

func TestNewChainRegistry(t *testing.T) {
	r := NewChainRegistry()
	assert.NotNil(t, r)
	assert.Empty(t, r.ListChains())
}

func TestRegisterAndGetChain(t *testing.T) {
	r := NewChainRegistry()
	chain := &ChainDefinition{Name: "test-chain"}
	r.Register(chain)

	got, ok := r.GetChain("test-chain")
	assert.True(t, ok)
	assert.Equal(t, "test-chain", got.Name)
}

func TestGetChain_NotFound(t *testing.T) {
	r := NewChainRegistry()
	got, ok := r.GetChain("nonexistent")
	assert.False(t, ok)
	assert.Nil(t, got)
}

func TestListChains(t *testing.T) {
	r := NewChainRegistry()
	r.Register(&ChainDefinition{Name: "a"})
	r.Register(&ChainDefinition{Name: "b"})

	names := r.ListChains()
	assert.Len(t, names, 2)
	assert.Contains(t, names, "a")
	assert.Contains(t, names, "b")
}

func TestMatchChain_Exact(t *testing.T) {
	r := NewChainRegistry()
	r.Register(&ChainDefinition{
		Name:    "hello",
		Trigger: ChainTrigger{Exact: "hello world"},
	})

	m := r.MatchChain("Hello World")
	assert.NotNil(t, m)
	assert.Equal(t, "hello", m.Name)

	assert.Nil(t, r.MatchChain("goodbye"))
}

func TestMatchChain_Pattern(t *testing.T) {
	r := NewChainRegistry()
	r.Register(&ChainDefinition{
		Name:    "deploy",
		Trigger: ChainTrigger{Pattern: "deploy"},
	})

	assert.NotNil(t, r.MatchChain("please deploy this"))
	assert.NotNil(t, r.MatchChain("DEPLOY now"))
	assert.Nil(t, r.MatchChain("build the project"))
}

func TestMatchChainByKeywords(t *testing.T) {
	r := NewChainRegistry()
	r.Register(&ChainDefinition{
		Name:    "search",
		Trigger: ChainTrigger{Keywords: []string{"find", "search"}},
	})

	m := r.MatchChainByKeywords("can you find me something")
	assert.NotNil(t, m)
	assert.Equal(t, "search", m.Name)

	m = r.MatchChainByKeywords("SEARCH the web")
	assert.NotNil(t, m)

	assert.Nil(t, r.MatchChainByKeywords("hello there"))
}

func TestExecuteChain_Success(t *testing.T) {
	tools := newMockToolExecutor()
	tools.results["greet"] = "hello"
	tools.results["farewell"] = "bye"

	r := NewChainRegistry()
	r.Register(&ChainDefinition{
		Name: "greet-chain",
		Steps: []ChainStep{
			{Name: "step1", Tool: "greet"},
			{Name: "step2", Tool: "farewell"},
		},
	})

	exec := NewToolChainExecutor(r, tools)
	result, err := exec.ExecuteChain(context.Background(), "greet-chain", nil)

	assert.NoError(t, err)
	assert.True(t, result.Success)
	assert.Equal(t, "greet-chain", result.ChainName)
	assert.Len(t, result.Steps, 2)
	assert.Equal(t, "hello", result.Outputs["step1"])
	assert.Equal(t, "bye", result.Outputs["step2"])
}

func TestExecuteChain_NotFound(t *testing.T) {
	r := NewChainRegistry()
	exec := NewToolChainExecutor(r, newMockToolExecutor())

	result, err := exec.ExecuteChain(context.Background(), "missing", nil)
	assert.Error(t, err)
	assert.Nil(t, result)
	assert.Contains(t, err.Error(), "chain not found")
}

func TestExecuteChain_StepError(t *testing.T) {
	tools := newMockToolExecutor()
	tools.results["ok-tool"] = "ok"
	tools.errors["fail-tool"] = fmt.Errorf("tool failed")

	r := NewChainRegistry()
	r.Register(&ChainDefinition{
		Name: "err-chain",
		Steps: []ChainStep{
			{Name: "good", Tool: "ok-tool"},
			{Name: "bad", Tool: "fail-tool"},
			{Name: "never", Tool: "ok-tool"},
		},
	})

	exec := NewToolChainExecutor(r, tools)
	result, err := exec.ExecuteChain(context.Background(), "err-chain", nil)

	assert.Error(t, err)
	assert.False(t, result.Success)
	assert.Len(t, result.Steps, 2) // only good + bad ran
	assert.True(t, result.Steps[0].Success)
	assert.False(t, result.Steps[1].Success)
}

func TestExecuteChain_Retry(t *testing.T) {
	attempts := 0
	tools := newMockToolExecutor()
	tools.results["flaky"] = "eventually ok"

	// Override Execute for flaky tool
	realTools := &flakyToolExecutor{
		underlying: tools,
		tool:       "flaky",
		failUntil:  2,
		attempts:   &attempts,
	}

	r := NewChainRegistry()
	r.Register(&ChainDefinition{
		Name: "retry-chain",
		Steps: []ChainStep{
			{
				Name:  "retry-step",
				Tool:  "flaky",
				Retry: &RetryConfig{MaxAttempts: 3},
			},
		},
	})

	exec := NewToolChainExecutor(r, realTools)
	result, err := exec.ExecuteChain(context.Background(), "retry-chain", nil)

	assert.NoError(t, err)
	assert.True(t, result.Success)
	assert.Equal(t, 3, attempts)
}

type flakyToolExecutor struct {
	underlying *mockToolExecutor
	tool       string
	failUntil  int
	attempts   *int
}

func (f *flakyToolExecutor) Execute(ctx context.Context, toolName string, params map[string]any) (any, error) {
	if toolName == f.tool {
		*f.attempts++
		if *f.attempts <= f.failUntil {
			return nil, fmt.Errorf("transient error %d", *f.attempts)
		}
	}
	return f.underlying.Execute(ctx, toolName, params)
}

func TestExecuteChain_Condition_SkipStep(t *testing.T) {
	tools := newMockToolExecutor()
	tools.results["a"] = "outputA"

	r := NewChainRegistry()
	r.Register(&ChainDefinition{
		Name: "cond-chain",
		Steps: []ChainStep{
			{Name: "step_a", Tool: "a"},
			{Name: "step_b", Tool: "b", Condition: "!step_a"},
		},
	})

	exec := NewToolChainExecutor(r, tools)
	result, err := exec.ExecuteChain(context.Background(), "cond-chain", nil)

	assert.NoError(t, err)
	assert.True(t, result.Success)
	assert.Len(t, result.Steps, 1) // step_b skipped because step_a exists
}

func TestExecuteChain_Condition_RunStep(t *testing.T) {
	tools := newMockToolExecutor()
	tools.results["a"] = "outputA"

	r := NewChainRegistry()
	r.Register(&ChainDefinition{
		Name: "cond-chain",
		Steps: []ChainStep{
			{Name: "step_a", Tool: "a"},
			{Name: "step_b", Tool: "a", Condition: "step_a"},
		},
	})

	exec := NewToolChainExecutor(r, tools)
	result, err := exec.ExecuteChain(context.Background(), "cond-chain", nil)

	assert.NoError(t, err)
	assert.True(t, result.Success)
	assert.Len(t, result.Steps, 2)
}

func TestMatchAndExecute(t *testing.T) {
	tools := newMockToolExecutor()
	tools.results["act"] = "done"

	r := NewChainRegistry()
	r.Register(&ChainDefinition{
		Name:    "action",
		Trigger: ChainTrigger{Exact: "do something"},
		Steps:   []ChainStep{{Name: "s", Tool: "act"}},
	})

	exec := NewToolChainExecutor(r, tools)

	result, matched, err := exec.MatchAndExecute(context.Background(), "do something", nil)
	assert.NoError(t, err)
	assert.True(t, matched)
	assert.True(t, result.Success)

	result, matched, err = exec.MatchAndExecute(context.Background(), "nothing here", nil)
	assert.NoError(t, err)
	assert.False(t, matched)
	assert.Nil(t, result)
}

func TestChainEmitter(t *testing.T) {
	tools := newMockToolExecutor()
	tools.results["t"] = "ok"

	var events []ChainEvent
	emitter := ChainEmitterFunc(func(e ChainEvent) {
		events = append(events, e)
	})

	r := NewChainRegistry()
	r.Register(&ChainDefinition{
		Name:  "emit-chain",
		Steps: []ChainStep{{Name: "s", Tool: "t"}},
	})

	exec := NewToolChainExecutor(r, tools).WithEmitter(emitter)
	_, err := exec.ExecuteChain(context.Background(), "emit-chain", nil)

	assert.NoError(t, err)
	assert.NotEmpty(t, events)
	// Should have chain_start, step_start, step_complete, chain_complete
	types := make(map[ChainEventType]int)
	for _, e := range events {
		types[e.Type]++
	}
	assert.Equal(t, 1, types[ChainEventChainStart])
	assert.Equal(t, 1, types[ChainEventStepStart])
	assert.Equal(t, 1, types[ChainEventStepComplete])
	assert.Equal(t, 1, types[ChainEventChainComplete])
}

func TestEvalCondition(t *testing.T) {
	tests := []struct {
		name      string
		condition string
		outputs   map[string]any
		want      bool
	}{
		{"exists", "step1", map[string]any{"step1": "x"}, true},
		{"not exists", "step1", map[string]any{}, false},
		{"negate exists", "!step1", map[string]any{"step1": "x"}, false},
		{"negate not exists", "!step1", map[string]any{}, true},
		{"dotted field exists", "step1.field", map[string]any{"step1": "x"}, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, evalCondition(tt.condition, tt.outputs))
		})
	}
}

func TestParallelToolSteps(t *testing.T) {
	tools := newMockToolExecutor()
	tools.results["tool_a"] = "resultA"
	tools.results["tool_b"] = "resultB"

	steps := []ChainStep{
		{Name: "a", Tool: "tool_a"},
		{Name: "b", Tool: "tool_b"},
	}

	results := ExecuteParallelToolSteps(context.Background(), tools, steps, nil)
	assert.Len(t, results, 2)
	for _, r := range results {
		assert.True(t, r.Success)
	}
}

func TestParallelToolSteps_Error(t *testing.T) {
	tools := newMockToolExecutor()
	tools.results["ok"] = "good"
	tools.errors["bad"] = fmt.Errorf("fail")

	steps := []ChainStep{
		{Name: "s1", Tool: "ok"},
		{Name: "s2", Tool: "bad"},
	}

	results := ExecuteParallelToolSteps(context.Background(), tools, steps, nil)
	assert.Len(t, results, 2)
	assert.True(t, results[0].Success)
	assert.False(t, results[1].Success)
	assert.Contains(t, results[1].Error.Error(), "fail")
}

func TestStepResult_Fields(t *testing.T) {
	tools := newMockToolExecutor()
	tools.results["tool"] = "output"

	r := NewChainRegistry()
	r.Register(&ChainDefinition{
		Name:  "step-fields",
		Steps: []ChainStep{{Name: "my-step", Tool: "tool"}},
	})

	exec := NewToolChainExecutor(r, tools)
	result, err := exec.ExecuteChain(context.Background(), "step-fields", nil)

	assert.NoError(t, err)
	assert.Len(t, result.Steps, 1)
	assert.Equal(t, "my-step", result.Steps[0].StepName)
	assert.True(t, result.Steps[0].Success)
	assert.Equal(t, "output", result.Steps[0].Output)
}

func TestExecuteChain_ParamsMerge(t *testing.T) {
	var capturedParams map[string]any
	tools := &capturingToolExecutor{capture: &capturedParams}

	r := NewChainRegistry()
	r.Register(&ChainDefinition{
		Name: "param-chain",
		Steps: []ChainStep{
			{Name: "s", Tool: "t", Params: map[string]any{"from_step": true}},
		},
	})

	exec := NewToolChainExecutor(r, tools)
	_, err := exec.ExecuteChain(context.Background(), "param-chain", map[string]any{"from_call": true})

	assert.NoError(t, err)
	assert.Equal(t, true, capturedParams["from_step"])
	assert.Equal(t, true, capturedParams["from_call"])
}

type capturingToolExecutor struct {
	capture *map[string]any
}

func (c *capturingToolExecutor) Execute(_ context.Context, _ string, params map[string]any) (any, error) {
	*c.capture = params
	return "ok", nil
}
