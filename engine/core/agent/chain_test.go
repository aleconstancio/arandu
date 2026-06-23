package agent

import (
	"context"
	"fmt"
	"sync"
	"testing"
	"time"
)

// mockToolExecutor implements ToolExecutor for testing.
type mockToolExecutor struct {
	tools      map[string]func(ctx context.Context, params map[string]any) (any, error)
	executeFunc func(ctx context.Context, name string, params map[string]any) (any, error)
}

func (m *mockToolExecutor) ExecuteTool(ctx context.Context, name string, params map[string]any) (any, error) {
	if m.executeFunc != nil {
		return m.executeFunc(ctx, name, params)
	}
	if fn, ok := m.tools[name]; ok {
		return fn(ctx, params)
	}
	return nil, fmt.Errorf("tool %q not found", name)
}

func TestChainRegistry_RegisterAndMatch(t *testing.T) {
	r := NewChainRegistry()

	r.Register(&ChainDefinition{
		Name:        "analyze_publication",
		Description: "Analyze a legal publication",
		Trigger:     `(analise|analisar).*(publicacao|publicação|intimacao|intimação)`,
		Steps: []ChainStep{
			{Tool: "explain_publication", Description: "Explain publication"},
			{Tool: "extract_dates", Description: "Extract dates"},
		},
	})

	r.Register(&ChainDefinition{
		Name:        "generate_draft",
		Description: "Generate a draft petition",
		Trigger:     `(gere|gerar|crie|criar).*(minuta|peticao|petição)`,
		Steps: []ChainStep{
			{Tool: "explain_publication", Description: "Analyze"},
			{Tool: "generate_draft", Description: "Generate"},
		},
	})

	tests := []struct {
		name    string
		message string
		want    string
	}{
		{"analyze pt-br", "analise a publicação", "analyze_publication"},
		{"analyze variant", "por favor, analisar intimação", "analyze_publication"},
		{"generate", "gere uma minuta de petição", "generate_draft"},
		{"no match", "olá, tudo bem?", ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			chain := r.MatchChain(tt.message)
			if tt.want == "" {
				if chain != nil {
					t.Errorf("expected no match, got %q", chain.Name)
				}
			} else {
				if chain == nil {
					t.Errorf("expected match for %q", tt.want)
				} else if chain.Name != tt.want {
					t.Errorf("chain = %q, want %q", chain.Name, tt.want)
				}
			}
		})
	}
}

func TestChainRegistry_GetChain(t *testing.T) {
	r := NewChainRegistry()
	r.Register(&ChainDefinition{
		Name:  "test_chain",
		Steps: []ChainStep{{Tool: "test_tool"}},
	})

	chain, ok := r.GetChain("test_chain")
	if !ok {
		t.Fatal("expected chain to exist")
	}
	if chain.Name != "test_chain" {
		t.Errorf("name = %q, want test_chain", chain.Name)
	}

	_, ok = r.GetChain("nonexistent")
	if ok {
		t.Error("expected chain not to exist")
	}
}

func TestChainRegistry_ListChains(t *testing.T) {
	r := NewChainRegistry()
	r.Register(&ChainDefinition{Name: "chain_a"})
	r.Register(&ChainDefinition{Name: "chain_b"})
	r.Register(&ChainDefinition{Name: "chain_c"})

	names := r.ListChains()
	if len(names) != 3 {
		t.Errorf("expected 3 chains, got %d", len(names))
	}
}

func TestChainRegistry_MatchChainByKeywords(t *testing.T) {
	r := NewChainRegistry()
	r.Register(&ChainDefinition{
		Name:    "verify_deadline",
		Trigger: `(verifique|verificar|confirme|confirmar).*(prazo|deadline)`,
	})

	tests := []struct {
		name    string
		message string
		want    string
	}{
		{"match", "por favor verifique o prazo", "verify_deadline"},
		{"partial", "confirme o prazo da causa", "verify_deadline"},
		{"match alt", "verificar prazo de recurso", "verify_deadline"},
		{"no match", "olá mundo", ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			chain := r.MatchChainByKeywords(tt.message)
			if tt.want == "" {
				if chain != nil {
					t.Errorf("expected no match, got %q", chain.Name)
				}
			} else {
				if chain == nil {
					t.Errorf("expected match for %q", tt.want)
				}
			}
		})
	}
}

func TestChainRegistry_NilAndEmptyRegistration(t *testing.T) {
	r := NewChainRegistry()
	r.Register(nil)
	r.Register(&ChainDefinition{})

	if len(r.ListChains()) != 0 {
		t.Error("expected no chains registered")
	}
}

func TestExtractKeywords(t *testing.T) {
	tests := []struct {
		pattern string
		want    int
	}{
		{`(analise|analisar).*(publicacao|publicação)`, 4},
		{`(gere|gerar|crie|criar).*(minuta|peticao|petição)`, 7},
		{`simple_pattern`, 1},
	}

	for _, tt := range tests {
		keywords := extractKeywords(tt.pattern)
		if len(keywords) != tt.want {
			t.Errorf("extractKeywords(%q) = %v (len %d), want %d", tt.pattern, keywords, len(keywords), tt.want)
		}
	}
}

// --- Chain Execution Tests ---

func TestToolChainExecutor_BasicExecution(t *testing.T) {
	registry := NewChainRegistry()
	registry.Register(&ChainDefinition{
		Name:  "test_chain",
		Steps: []ChainStep{{Tool: "echo", Description: "Echo tool"}},
	})

	executor := &mockToolExecutor{
		tools: map[string]func(context.Context, map[string]any) (any, error){
			"echo": func(_ context.Context, params map[string]any) (any, error) {
				return params["input"], nil
			},
		},
	}

	chainExec := NewToolChainExecutor(registry, executor)
	result, err := chainExec.ExecuteChain(context.Background(), "test_chain", map[string]any{"input": "hello"})
	if err != nil {
		t.Fatalf("ExecuteChain() error: %v", err)
	}
	if result.Error != nil {
		t.Fatalf("chain error: %v", result.Error)
	}
	if len(result.Steps) != 1 {
		t.Errorf("expected 1 step, got %d", len(result.Steps))
	}
}

func TestToolChainExecutor_ChainNotFound(t *testing.T) {
	registry := NewChainRegistry()
	executor := &mockToolExecutor{tools: map[string]func(context.Context, map[string]any) (any, error){}}
	chainExec := NewToolChainExecutor(registry, executor)

	_, err := chainExec.ExecuteChain(context.Background(), "nonexistent", nil)
	if err == nil {
		t.Fatal("expected error for nonexistent chain")
	}
}

func TestToolChainExecutor_ToolError(t *testing.T) {
	registry := NewChainRegistry()
	registry.Register(&ChainDefinition{
		Name:  "fail_chain",
		Steps: []ChainStep{{Tool: "fail", OnError: "abort"}},
	})

	executor := &mockToolExecutor{
		tools: map[string]func(context.Context, map[string]any) (any, error){
			"fail": func(_ context.Context, _ map[string]any) (any, error) {
				return nil, fmt.Errorf("tool failed")
			},
		},
	}

	chainExec := NewToolChainExecutor(registry, executor)
	result, err := chainExec.ExecuteChain(context.Background(), "fail_chain", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Error == nil {
		t.Fatal("expected chain error")
	}
}

func TestToolChainExecutor_RetryOnFailure(t *testing.T) {
	registry := NewChainRegistry()
	attempts := 0
	registry.Register(&ChainDefinition{
		Name: "retry_chain",
		Steps: []ChainStep{
			{Tool: "flaky", OnError: "retry", MaxRetries: 2},
		},
	})

	executor := &mockToolExecutor{
		tools: map[string]func(context.Context, map[string]any) (any, error){
			"flaky": func(_ context.Context, _ map[string]any) (any, error) {
				attempts++
				if attempts < 3 {
					return nil, fmt.Errorf("transient failure")
				}
				return "success", nil
			},
		},
	}

	chainExec := NewToolChainExecutor(registry, executor)
	result, err := chainExec.ExecuteChain(context.Background(), "retry_chain", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Error != nil {
		t.Fatalf("chain error: %v", result.Error)
	}
	if attempts != 3 {
		t.Errorf("expected 3 attempts, got %d", attempts)
	}
}

func TestToolChainExecutor_SkipOnError(t *testing.T) {
	registry := NewChainRegistry()
	registry.Register(&ChainDefinition{
		Name: "skip_chain",
		Steps: []ChainStep{
			{Tool: "first", OnError: "skip"},
			{Tool: "second"},
		},
	})

	executor := &mockToolExecutor{
		tools: map[string]func(context.Context, map[string]any) (any, error){
			"first": func(_ context.Context, _ map[string]any) (any, error) {
				return nil, fmt.Errorf("first failed")
			},
			"second": func(_ context.Context, _ map[string]any) (any, error) {
				return "ok", nil
			},
		},
	}

	chainExec := NewToolChainExecutor(registry, executor)
	result, err := chainExec.ExecuteChain(context.Background(), "skip_chain", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Error != nil {
		t.Fatalf("chain error: %v", result.Error)
	}
	if len(result.Steps) != 2 {
		t.Errorf("expected 2 steps, got %d", len(result.Steps))
	}
}

func TestToolChainExecutor_ConditionalStep(t *testing.T) {
	registry := NewChainRegistry()
	registry.Register(&ChainDefinition{
		Name: "cond_chain",
		Steps: []ChainStep{
			{Tool: "check"},
			{Tool: "action", Condition: "check == yes"},
		},
	})

	executor := &mockToolExecutor{
		tools: map[string]func(context.Context, map[string]any) (any, error){
			"check": func(_ context.Context, _ map[string]any) (any, error) {
				return "no", nil
			},
			"action": func(_ context.Context, _ map[string]any) (any, error) {
				return "executed", nil
			},
		},
	}

	chainExec := NewToolChainExecutor(registry, executor)
	result, err := chainExec.ExecuteChain(context.Background(), "cond_chain", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(result.Steps) != 2 {
		t.Errorf("expected 2 steps, got %d", len(result.Steps))
	}
	if !result.Steps[1].Skipped {
		t.Error("expected second step to be skipped")
	}
}

func TestToolChainExecutor_MatchAndExecute(t *testing.T) {
	registry := NewChainRegistry()
	registry.Register(&ChainDefinition{
		Name:    "analyze",
		Trigger: `(analise|analisar).*(publicacao|publicação)`,
		Steps:   []ChainStep{{Tool: "analyze"}},
	})

	executor := &mockToolExecutor{
		tools: map[string]func(context.Context, map[string]any) (any, error){
			"analyze": func(_ context.Context, _ map[string]any) (any, error) {
				return "analyzed", nil
			},
		},
	}

	chainExec := NewToolChainExecutor(registry, executor)
	result, matched, err := chainExec.MatchAndExecute(context.Background(), "analise a publicação", nil)
	if err != nil {
		t.Fatalf("MatchAndExecute() error: %v", err)
	}
	if !matched {
		t.Fatal("expected chain to match")
	}
	if result.Error != nil {
		t.Fatalf("chain error: %v", result.Error)
	}
}

func TestToolChainExecutor_MatchAndExecute_NoMatch(t *testing.T) {
	registry := NewChainRegistry()
	executor := &mockToolExecutor{tools: map[string]func(context.Context, map[string]any) (any, error){}}
	chainExec := NewToolChainExecutor(registry, executor)

	_, matched, err := chainExec.MatchAndExecute(context.Background(), "hello world", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if matched {
		t.Error("expected no match")
	}
}

func TestToolChainExecutor_Em(t *testing.T) {
	var events []ChainEvent
	registry := NewChainRegistry()
	registry.Register(&ChainDefinition{
		Name:  "emit_chain",
		Steps: []ChainStep{{Tool: "echo"}},
	})

	executor := &mockToolExecutor{
		tools: map[string]func(context.Context, map[string]any) (any, error){
			"echo": func(_ context.Context, _ map[string]any) (any, error) {
				return "ok", nil
			},
		},
	}

	chainExec := NewToolChainExecutor(registry, executor).WithEmitter(ChainEmitterFunc(func(e ChainEvent) {
		events = append(events, e)
	}))

	_, err := chainExec.ExecuteChain(context.Background(), "emit_chain", nil)
	if err != nil {
		t.Fatalf("error: %v", err)
	}

	if len(events) < 2 {
		t.Errorf("expected at least 2 events, got %d", len(events))
	}
}

func TestEvalCondition(t *testing.T) {
	outputs := map[string]any{
		"confidence": 0.9,
		"status":     "approved",
		"count":      5,
	}

	tests := []struct {
		condition string
		want      bool
	}{
		{"confidence == 0.9", true},
		{"confidence == 0.5", false},
		{"status == approved", true},
		{"status == rejected", false},
		{"confidence > 0.5", true},
		{"count > 10", false},
		{"nonexistent", false},
	}

	for _, tt := range tests {
		got := evalCondition(tt.condition, outputs)
		if got != tt.want {
			t.Errorf("evalCondition(%q) = %v, want %v", tt.condition, got, tt.want)
		}
	}
}

func TestExecuteParallelToolSteps(t *testing.T) {
	executor := &mockToolExecutor{
		tools: map[string]func(context.Context, map[string]any) (any, error){
			"a": func(_ context.Context, _ map[string]any) (any, error) {
				time.Sleep(10 * time.Millisecond)
				return "a_result", nil
			},
			"b": func(_ context.Context, _ map[string]any) (any, error) {
				time.Sleep(10 * time.Millisecond)
				return "b_result", nil
			},
		},
	}

	steps := []ChainStep{
		{Tool: "a"},
		{Tool: "b"},
	}

	start := time.Now()
	results := ExecuteParallelToolSteps(context.Background(), executor, steps, nil)
	elapsed := time.Since(start)

	if len(results) != 2 {
		t.Fatalf("expected 2 results, got %d", len(results))
	}
	for _, r := range results {
		if r.Error != nil {
			t.Errorf("step %q error: %v", r.Tool, r.Error)
		}
	}
	// Parallel should be faster than sequential
	if elapsed > 50*time.Millisecond {
		t.Errorf("parallel execution took too long: %v", elapsed)
	}
}

func TestChainStep_ParallelExecution(t *testing.T) {
	chain := &ChainDefinition{
		Name: "parallel_chain",
		Steps: []ChainStep{
			{Tool: "tool1", Parallel: true},
			{Tool: "tool2", Parallel: true},
			{Tool: "tool3", Parallel: false},
		},
	}

	registry := NewChainRegistry()
	registry.Register(chain)

	var mu sync.Mutex
	var order []string
	var concurrentCount int
	var maxConcurrent int

	executor := &mockToolExecutor{
		executeFunc: func(ctx context.Context, name string, params map[string]any) (any, error) {
			mu.Lock()
			order = append(order, name+"_start")
			concurrentCount++
			if concurrentCount > maxConcurrent {
				maxConcurrent = concurrentCount
			}
			mu.Unlock()

			time.Sleep(10 * time.Millisecond)

			mu.Lock()
			order = append(order, name+"_end")
			concurrentCount--
			mu.Unlock()

			return name + "_result", nil
		},
	}

	chainExec := NewToolChainExecutor(registry, executor)
	start := time.Now()
	result, err := chainExec.ExecuteChain(context.Background(), "parallel_chain", nil)
	elapsed := time.Since(start)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Error != nil {
		t.Fatalf("chain error: %v", result.Error)
	}
	if len(result.Steps) != 3 {
		t.Errorf("expected 3 steps, got %d", len(result.Steps))
	}

	// Verify parallel execution: tool1 and tool2 ran concurrently
	if maxConcurrent < 2 {
		t.Errorf("expected at least 2 concurrent goroutines, got %d", maxConcurrent)
	}

	// Verify total time is less than sequential (3 * 10ms = 30ms)
	// Parallel: max(tool1,tool2) + tool3 = ~20ms
	if elapsed > 25*time.Millisecond {
		t.Errorf("parallel execution took too long: %v (expected < 25ms)", elapsed)
	}
}

func TestChainStep_ParallelExecution_ErrorAggregation(t *testing.T) {
	chain := &ChainDefinition{
		Name: "parallel_fail_chain",
		Steps: []ChainStep{
			{Tool: "fail1", Parallel: true},
			{Tool: "fail2", Parallel: true},
		},
	}

	registry := NewChainRegistry()
	registry.Register(chain)

	executor := &mockToolExecutor{
		executeFunc: func(ctx context.Context, name string, params map[string]any) (any, error) {
			return nil, fmt.Errorf("%s failed", name)
		},
	}

	chainExec := NewToolChainExecutor(registry, executor)
	result, err := chainExec.ExecuteChain(context.Background(), "parallel_fail_chain", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Error == nil {
		t.Fatal("expected chain error from parallel failures")
	}
	if len(result.Steps) != 2 {
		t.Errorf("expected 2 steps, got %d", len(result.Steps))
	}
}

func TestChainStep_ParallelWithSequential(t *testing.T) {
	chain := &ChainDefinition{
		Name: "mixed_chain",
		Steps: []ChainStep{
			{Tool: "setup", Parallel: false},
			{Tool: "task1", Parallel: true},
			{Tool: "task2", Parallel: true},
			{Tool: "task3", Parallel: true},
			{Tool: "teardown", Parallel: false},
		},
	}

	registry := NewChainRegistry()
	registry.Register(chain)

	var mu sync.Mutex
	var order []string

	executor := &mockToolExecutor{
		executeFunc: func(ctx context.Context, name string, params map[string]any) (any, error) {
			mu.Lock()
			order = append(order, name)
			mu.Unlock()
			time.Sleep(5 * time.Millisecond)
			return name + "_done", nil
		},
	}

	chainExec := NewToolChainExecutor(registry, executor)
	result, err := chainExec.ExecuteChain(context.Background(), "mixed_chain", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Error != nil {
		t.Fatalf("chain error: %v", result.Error)
	}
	if len(result.Steps) != 5 {
		t.Errorf("expected 5 steps, got %d", len(result.Steps))
	}

	mu.Lock()
	defer mu.Unlock()
	// setup must be first
	if order[0] != "setup" {
		t.Errorf("expected setup first, got %v", order)
	}
	// teardown must be last
	if order[len(order)-1] != "teardown" {
		t.Errorf("expected teardown last, got %v", order)
	}
}

func TestEvalCondition_NumericComparisons(t *testing.T) {
	tests := []struct {
		name     string
		condition string
		outputs  map[string]any
		expected bool
	}{
		{"int gt float", "x > 4.5", map[string]any{"x": 5}, true},
		{"float lt int", "x < 4", map[string]any{"x": 3.5}, true},
		{"int gte equal", "x >= 5", map[string]any{"x": 5}, true},
		{"float lte equal", "x <= 3.5", map[string]any{"x": 3.5}, true},
		{"int gt int", "x > 10", map[string]any{"x": 11}, true},
		{"int lt int", "x < 10", map[string]any{"x": 9}, true},
		{"float gt float", "x > 1.5", map[string]any{"x": 2.5}, true},
		{"float lt float", "x < 1.5", map[string]any{"x": 0.5}, true},
		{"int gte greater", "x >= 5", map[string]any{"x": 6}, true},
		{"int lte less", "x <= 5", map[string]any{"x": 4}, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := evalCondition(tt.condition, tt.outputs)
			if result != tt.expected {
				t.Errorf("evalCondition(%q, %v) = %v, want %v", tt.condition, tt.outputs, result, tt.expected)
			}
		})
	}
}

func TestEvalCondition_Truthiness(t *testing.T) {
	tests := []struct {
		name     string
		condition string
		outputs  map[string]any
		expected bool
	}{
		{"non-empty string", "x", map[string]any{"x": "hello"}, true},
		{"empty string", "x", map[string]any{"x": ""}, false},
		{"non-zero int", "x", map[string]any{"x": 42}, true},
		{"zero int", "x", map[string]any{"x": 0}, false},
		{"nil", "x", map[string]any{"x": nil}, false},
		{"bool true", "x", map[string]any{"x": true}, true},
		{"bool false", "x", map[string]any{"x": false}, false},
		{"non-zero float64", "x", map[string]any{"x": 1.0}, true},
		{"zero float64", "x", map[string]any{"x": 0.0}, false},
		{"missing field", "x", map[string]any{}, false},
		{"string false literal", "x", map[string]any{"x": "false"}, false},
		{"string 0 literal", "x", map[string]any{"x": "0"}, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := evalCondition(tt.condition, tt.outputs)
			if result != tt.expected {
				t.Errorf("evalCondition(%q, %v) = %v, want %v", tt.condition, tt.outputs, result, tt.expected)
			}
		})
	}
}

func TestEvalCondition_NotEqual(t *testing.T) {
	tests := []struct {
		name     string
		condition string
		outputs  map[string]any
		expected bool
	}{
		{"string not equal", "x != b", map[string]any{"x": "a"}, true},
		{"string equal", "x != a", map[string]any{"x": "a"}, false},
		{"int not equal", "x != 2", map[string]any{"x": 1}, true},
		{"int equal", "x != 1", map[string]any{"x": 1}, false},
		{"float not equal", "x != 2.5", map[string]any{"x": 1.5}, true},
		{"float equal", "x != 1.5", map[string]any{"x": 1.5}, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := evalCondition(tt.condition, tt.outputs)
			if result != tt.expected {
				t.Errorf("evalCondition(%q, %v) = %v, want %v", tt.condition, tt.outputs, result, tt.expected)
			}
		})
	}
}

func TestChainRegistry_ConcurrentAccess(t *testing.T) {
	reg := NewChainRegistry()
	var wg sync.WaitGroup

	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			chain := &ChainDefinition{Name: fmt.Sprintf("chain_%d", i)}
			reg.Register(chain)
		}(i)
	}

	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			reg.MatchChain(fmt.Sprintf("test_%d", i))
		}(i)
	}

	wg.Wait()
}
