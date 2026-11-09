package goal_test

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/urupedev/arandu/v2/behavior/goal"
)

const tenantID = "tenant-1"

type fakeClock struct {
	mu  sync.Mutex
	now time.Time
}

func newFakeClock() *fakeClock {
	return &fakeClock{now: time.Date(2026, 11, 8, 12, 0, 0, 0, time.UTC)}
}

func (c *fakeClock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.now
}

func (c *fakeClock) Advance(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.now = c.now.Add(d)
}

func newTestEngine(t *testing.T, auditor goal.Auditor, gates ...goal.Gate) (*goal.Engine, *fakeClock) {
	t.Helper()
	clock := newFakeClock()
	opts := []goal.Option{goal.WithClock(clock.Now)}
	if auditor != nil {
		opts = append(opts, goal.WithAuditor(auditor))
	}
	if len(gates) > 0 {
		opts = append(opts, goal.WithGates(gates...))
	}
	return goal.NewEngine(opts...), clock
}

func defaultRequest(runID string) goal.StartRequest {
	return goal.StartRequest{
		TenantID: tenantID,
		RunID:    runID,
		Objective: goal.Objective{
			Statement:  "ship the bounded goal engine",
			Acceptance: []string{"tests pass"},
		},
	}
}

func startGoal(t *testing.T, engine *goal.Engine, req goal.StartRequest) *goal.Goal {
	t.Helper()
	g, err := engine.Start(context.Background(), &req)
	if err != nil {
		t.Fatalf("start goal: %v", err)
	}
	return g
}

func mustStep(t *testing.T, engine *goal.Engine, runID string) goal.StepResult {
	t.Helper()
	result, err := engine.Step(context.Background(), tenantID, runID)
	if err != nil {
		t.Fatalf("step goal: %v", err)
	}
	return result
}

type fakeAuditor struct {
	mu       sync.Mutex
	verdicts []goal.Verdict
	err      error
	calls    int
}

func (f *fakeAuditor) Audit(_ context.Context, _ *goal.Goal) (goal.Verdict, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	call := f.calls
	f.calls++
	if f.err != nil {
		return "", f.err
	}
	if len(f.verdicts) == 0 {
		return "", nil
	}
	if call >= len(f.verdicts) {
		return f.verdicts[len(f.verdicts)-1], nil
	}
	return f.verdicts[call], nil
}

func (f *fakeAuditor) Calls() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.calls
}

type fakeGate struct {
	decision goal.GateDecision
	reason   string
	calls    int
	seen     goal.Verdict
}

func (g *fakeGate) Review(_ context.Context, _ *goal.Goal, verdict goal.Verdict) goal.GateResult {
	g.calls++
	g.seen = verdict
	return goal.GateResult{Decision: g.decision, Reason: g.reason}
}

func TestStepVerdicts(t *testing.T) {
	tests := []struct {
		name              string
		verdict           goal.Verdict
		wantStatus        goal.Status
		wantAction        goal.Action
		wantContinuations int
		wantBlocked       int
	}{
		{
			name:              "continue",
			verdict:           goal.VerdictContinue,
			wantStatus:        goal.StatusActive,
			wantAction:        goal.ActionContinue,
			wantContinuations: 1,
		},
		{
			name:       "done",
			verdict:    goal.VerdictDone,
			wantStatus: goal.StatusDone,
			wantAction: goal.ActionDone,
		},
		{
			name:        "blocked",
			verdict:     goal.VerdictBlocked,
			wantStatus:  goal.StatusBlocked,
			wantAction:  goal.ActionBlocked,
			wantBlocked: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			auditor := &fakeAuditor{verdicts: []goal.Verdict{tt.verdict}}
			engine, _ := newTestEngine(t, auditor)
			startGoal(t, engine, defaultRequest("run-1"))

			result := mustStep(t, engine, "run-1")

			if result.Action != tt.wantAction {
				t.Errorf("Action = %q, want %q", result.Action, tt.wantAction)
			}
			if result.Goal.Status != tt.wantStatus {
				t.Errorf("Status = %q, want %q", result.Goal.Status, tt.wantStatus)
			}
			if result.Goal.LastVerdict != tt.verdict {
				t.Errorf("LastVerdict = %q, want %q", result.Goal.LastVerdict, tt.verdict)
			}
			if result.Goal.Continuations != tt.wantContinuations {
				t.Errorf("Continuations = %d, want %d", result.Goal.Continuations, tt.wantContinuations)
			}
			if result.Goal.ConsecutiveBlocked != tt.wantBlocked {
				t.Errorf("ConsecutiveBlocked = %d, want %d", result.Goal.ConsecutiveBlocked, tt.wantBlocked)
			}
			if got := auditor.Calls(); got != 1 {
				t.Errorf("auditor calls = %d, want 1", got)
			}
		})
	}
}

func TestThreeConsecutiveBlockedVerdictsStopGoal(t *testing.T) {
	auditor := &fakeAuditor{verdicts: []goal.Verdict{goal.VerdictBlocked}}
	engine, _ := newTestEngine(t, auditor)
	startGoal(t, engine, defaultRequest("run-1"))

	first := mustStep(t, engine, "run-1")
	if first.Action != goal.ActionBlocked {
		t.Fatalf("first Action = %q, want %q", first.Action, goal.ActionBlocked)
	}
	if first.Goal.ConsecutiveBlocked != 1 {
		t.Errorf("first ConsecutiveBlocked = %d, want 1", first.Goal.ConsecutiveBlocked)
	}

	second := mustStep(t, engine, "run-1")
	if second.Action != goal.ActionBlocked {
		t.Fatalf("second Action = %q, want %q", second.Action, goal.ActionBlocked)
	}
	if second.Goal.ConsecutiveBlocked != 2 {
		t.Errorf("second ConsecutiveBlocked = %d, want 2", second.Goal.ConsecutiveBlocked)
	}

	third := mustStep(t, engine, "run-1")
	if third.Action != goal.ActionStopped {
		t.Errorf("third Action = %q, want %q", third.Action, goal.ActionStopped)
	}
	if third.Goal.Status != goal.StatusStopped {
		t.Errorf("third Status = %q, want %q", third.Goal.Status, goal.StatusStopped)
	}
	if third.Goal.ConsecutiveBlocked != 3 {
		t.Errorf("third ConsecutiveBlocked = %d, want 3", third.Goal.ConsecutiveBlocked)
	}
	if third.Goal.StopReason != "blocked limit reached" {
		t.Errorf("StopReason = %q, want %q", third.Goal.StopReason, "blocked limit reached")
	}

	again := mustStep(t, engine, "run-1")
	if again.Action != goal.ActionStopped {
		t.Errorf("terminal Action = %q, want %q", again.Action, goal.ActionStopped)
	}
	if got := auditor.Calls(); got != 3 {
		t.Errorf("auditor calls = %d, want 3", got)
	}
}

func TestBudget(t *testing.T) {
	t.Run("tokens", func(t *testing.T) {
		auditor := &fakeAuditor{verdicts: []goal.Verdict{goal.VerdictContinue}}
		engine, _ := newTestEngine(t, auditor)
		req := defaultRequest("run-1")
		req.Budget = goal.Budget{MaxTokens: 100}
		startGoal(t, engine, req)

		usage, err := engine.RecordUsage(context.Background(), tenantID, "run-1", goal.Usage{Tokens: 60})
		if err != nil {
			t.Fatalf("record usage: %v", err)
		}
		if usage.Status != goal.StatusActive {
			t.Errorf("Status after 60 tokens = %q, want %q", usage.Status, goal.StatusActive)
		}
		usage, err = engine.RecordUsage(context.Background(), tenantID, "run-1", goal.Usage{Tokens: 40})
		if err != nil {
			t.Fatalf("record usage: %v", err)
		}
		if usage.Status != goal.StatusExhausted {
			t.Fatalf("Status after 100 tokens = %q, want %q", usage.Status, goal.StatusExhausted)
		}
		if usage.StopReason != "token budget exhausted" {
			t.Errorf("StopReason = %q, want %q", usage.StopReason, "token budget exhausted")
		}

		result := mustStep(t, engine, "run-1")
		if result.Action != goal.ActionExhausted {
			t.Errorf("Action = %q, want %q", result.Action, goal.ActionExhausted)
		}
		if got := auditor.Calls(); got != 0 {
			t.Errorf("auditor calls = %d, want 0", got)
		}
	})

	t.Run("cost", func(t *testing.T) {
		auditor := &fakeAuditor{verdicts: []goal.Verdict{goal.VerdictContinue}}
		engine, _ := newTestEngine(t, auditor)
		req := defaultRequest("run-1")
		req.Budget = goal.Budget{MaxCostCents: 50}
		startGoal(t, engine, req)

		if _, err := engine.RecordUsage(context.Background(), tenantID, "run-1", goal.Usage{CostCents: 50}); err != nil {
			t.Fatalf("record usage: %v", err)
		}
		result := mustStep(t, engine, "run-1")
		if result.Action != goal.ActionExhausted {
			t.Errorf("Action = %q, want %q", result.Action, goal.ActionExhausted)
		}
		if result.Goal.StopReason != "cost budget exhausted" {
			t.Errorf("StopReason = %q, want %q", result.Goal.StopReason, "cost budget exhausted")
		}
	})

	t.Run("continuations", func(t *testing.T) {
		auditor := &fakeAuditor{verdicts: []goal.Verdict{goal.VerdictContinue}}
		engine, _ := newTestEngine(t, auditor)
		req := defaultRequest("run-1")
		req.Budget = goal.Budget{MaxContinuations: 2}
		startGoal(t, engine, req)

		first := mustStep(t, engine, "run-1")
		if first.Action != goal.ActionContinue || first.Goal.Continuations != 1 {
			t.Fatalf("first = (%q, %d), want (%q, 1)", first.Action, first.Goal.Continuations, goal.ActionContinue)
		}
		second := mustStep(t, engine, "run-1")
		if second.Action != goal.ActionContinue || second.Goal.Continuations != 2 {
			t.Fatalf("second = (%q, %d), want (%q, 2)", second.Action, second.Goal.Continuations, goal.ActionContinue)
		}
		third := mustStep(t, engine, "run-1")
		if third.Action != goal.ActionExhausted {
			t.Errorf("third Action = %q, want %q", third.Action, goal.ActionExhausted)
		}
		if third.Goal.Status != goal.StatusExhausted {
			t.Errorf("third Status = %q, want %q", third.Goal.Status, goal.StatusExhausted)
		}
		if third.Goal.Continuations != 2 {
			t.Errorf("third Continuations = %d, want 2", third.Goal.Continuations)
		}
		if got := auditor.Calls(); got != 3 {
			t.Errorf("auditor calls = %d, want 3", got)
		}
	})

	t.Run("done still wins at continuation cap", func(t *testing.T) {
		auditor := &fakeAuditor{verdicts: []goal.Verdict{goal.VerdictContinue, goal.VerdictDone}}
		engine, _ := newTestEngine(t, auditor)
		req := defaultRequest("run-1")
		req.Budget = goal.Budget{MaxContinuations: 1}
		startGoal(t, engine, req)

		first := mustStep(t, engine, "run-1")
		if first.Action != goal.ActionContinue || first.Goal.Continuations != 1 {
			t.Fatalf("first = (%q, %d), want (%q, 1)", first.Action, first.Goal.Continuations, goal.ActionContinue)
		}
		second := mustStep(t, engine, "run-1")
		if second.Action != goal.ActionDone {
			t.Errorf("second Action = %q, want %q", second.Action, goal.ActionDone)
		}
		if second.Goal.Status != goal.StatusDone {
			t.Errorf("second Status = %q, want %q", second.Goal.Status, goal.StatusDone)
		}
	})
}

func TestPauseAndResume(t *testing.T) {
	auditor := &fakeAuditor{verdicts: []goal.Verdict{goal.VerdictDone}}
	engine, _ := newTestEngine(t, auditor)
	startGoal(t, engine, defaultRequest("run-1"))

	paused, err := engine.Pause(context.Background(), tenantID, "run-1")
	if err != nil {
		t.Fatalf("pause: %v", err)
	}
	if paused.Status != goal.StatusPaused {
		t.Fatalf("Status after pause = %q, want %q", paused.Status, goal.StatusPaused)
	}

	result := mustStep(t, engine, "run-1")
	if result.Action != goal.ActionPaused {
		t.Errorf("paused Step Action = %q, want %q", result.Action, goal.ActionPaused)
	}
	if got := auditor.Calls(); got != 0 {
		t.Errorf("auditor calls while paused = %d, want 0", got)
	}

	resumed, err := engine.Resume(context.Background(), tenantID, "run-1")
	if err != nil {
		t.Fatalf("resume: %v", err)
	}
	if resumed.Status != goal.StatusActive {
		t.Fatalf("Status after resume = %q, want %q", resumed.Status, goal.StatusActive)
	}

	result = mustStep(t, engine, "run-1")
	if result.Action != goal.ActionDone {
		t.Errorf("Step after resume Action = %q, want %q", result.Action, goal.ActionDone)
	}
	if result.Goal.Status != goal.StatusDone {
		t.Errorf("Status after resume Step = %q, want %q", result.Goal.Status, goal.StatusDone)
	}
	if got := auditor.Calls(); got != 1 {
		t.Errorf("auditor calls after resume = %d, want 1", got)
	}

	if _, err := engine.Pause(context.Background(), tenantID, "run-1"); !errors.Is(err, goal.ErrGoalTerminal) {
		t.Errorf("pause terminal: err = %v, want ErrGoalTerminal", err)
	}
}

func TestGateVeto(t *testing.T) {
	tests := []struct {
		name       string
		decision   goal.GateDecision
		wantAction goal.Action
	}{
		{name: "block", decision: goal.GateBlock, wantAction: goal.ActionBlocked},
		{name: "ask", decision: goal.GateAsk, wantAction: goal.ActionAsk},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			auditor := &fakeAuditor{verdicts: []goal.Verdict{goal.VerdictDone}}
			gate := &fakeGate{decision: tt.decision, reason: "needs a human"}
			engine, _ := newTestEngine(t, auditor, gate)
			startGoal(t, engine, defaultRequest("run-1"))

			result := mustStep(t, engine, "run-1")
			if result.Action != tt.wantAction {
				t.Errorf("Action = %q, want %q", result.Action, tt.wantAction)
			}
			if result.Goal.Status != goal.StatusBlocked {
				t.Errorf("Status = %q, want %q", result.Goal.Status, goal.StatusBlocked)
			}
			if !result.Goal.AwaitingApproval {
				t.Error("AwaitingApproval = false, want true")
			}
			if result.Goal.GateDecision != tt.decision {
				t.Errorf("GateDecision = %q, want %q", result.Goal.GateDecision, tt.decision)
			}
			if result.Goal.LastVerdict != goal.VerdictDone {
				t.Errorf("LastVerdict = %q, want %q", result.Goal.LastVerdict, goal.VerdictDone)
			}
			if result.Goal.LastReason != "needs a human" {
				t.Errorf("LastReason = %q, want %q", result.Goal.LastReason, "needs a human")
			}
			if gate.seen != goal.VerdictDone {
				t.Errorf("gate saw verdict %q, want %q", gate.seen, goal.VerdictDone)
			}

			again := mustStep(t, engine, "run-1")
			if again.Action != tt.wantAction {
				t.Errorf("pending Action = %q, want %q", again.Action, tt.wantAction)
			}
			if gate.calls != 1 {
				t.Errorf("gate calls = %d, want 1", gate.calls)
			}
			if got := auditor.Calls(); got != 1 {
				t.Errorf("auditor calls = %d, want 1", got)
			}

			resumed, err := engine.Resume(context.Background(), tenantID, "run-1")
			if err != nil {
				t.Fatalf("resume: %v", err)
			}
			if resumed.AwaitingApproval {
				t.Error("AwaitingApproval = true after resume, want false")
			}
			if resumed.Status != goal.StatusActive {
				t.Errorf("Status after resume = %q, want %q", resumed.Status, goal.StatusActive)
			}
		})
	}
}

func TestStopOnError(t *testing.T) {
	auditErr := errors.New("auditor exploded")

	t.Run("stop", func(t *testing.T) {
		auditor := &fakeAuditor{err: auditErr}
		engine, _ := newTestEngine(t, auditor)
		req := defaultRequest("run-1")
		req.Policy = goal.Policy{StopOnError: true}
		startGoal(t, engine, req)

		result, err := engine.Step(context.Background(), tenantID, "run-1")
		if !errors.Is(err, auditErr) {
			t.Fatalf("Step error = %v, want %v", err, auditErr)
		}
		if result.Action != goal.ActionFailed {
			t.Errorf("Action = %q, want %q", result.Action, goal.ActionFailed)
		}
		if result.Goal.Status != goal.StatusFailed {
			t.Errorf("Status = %q, want %q", result.Goal.Status, goal.StatusFailed)
		}
		if !strings.Contains(result.Goal.StopReason, auditErr.Error()) {
			t.Errorf("StopReason = %q, want it to contain %q", result.Goal.StopReason, auditErr)
		}
	})

	t.Run("keep active without StopOnError", func(t *testing.T) {
		auditor := &fakeAuditor{err: auditErr}
		engine, _ := newTestEngine(t, auditor)
		startGoal(t, engine, defaultRequest("run-1"))

		result, err := engine.Step(context.Background(), tenantID, "run-1")
		if !errors.Is(err, auditErr) {
			t.Fatalf("Step error = %v, want %v", err, auditErr)
		}
		if result.Action != goal.ActionError {
			t.Errorf("Action = %q, want %q", result.Action, goal.ActionError)
		}
		if result.Goal.Status != goal.StatusActive {
			t.Errorf("Status = %q, want %q", result.Goal.Status, goal.StatusActive)
		}
	})
}

type blockingAuditor struct {
	started chan struct{}
	release chan struct{}
	once    sync.Once
	verdict goal.Verdict
	mu      sync.Mutex
	calls   int
}

func (a *blockingAuditor) Audit(_ context.Context, _ *goal.Goal) (goal.Verdict, error) {
	a.mu.Lock()
	a.calls++
	a.mu.Unlock()
	a.once.Do(func() { close(a.started) })
	<-a.release
	return a.verdict, nil
}

func (a *blockingAuditor) Calls() int {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.calls
}

func TestUserStopWinsOverInFlightAudit(t *testing.T) {
	auditor := &blockingAuditor{
		started: make(chan struct{}),
		release: make(chan struct{}),
		verdict: goal.VerdictDone,
	}
	engine, _ := newTestEngine(t, auditor)
	startGoal(t, engine, defaultRequest("run-1"))

	type stepOutcome struct {
		result goal.StepResult
		err    error
	}
	steps := make(chan stepOutcome, 1)
	go func() {
		result, err := engine.Step(context.Background(), tenantID, "run-1")
		steps <- stepOutcome{result: result, err: err}
	}()

	select {
	case <-auditor.started:
	case <-time.After(5 * time.Second):
		t.Fatal("auditor did not start")
	}

	stopped, err := engine.Stop(context.Background(), tenantID, "run-1")
	if err != nil {
		t.Fatalf("stop: %v", err)
	}
	if stopped.Status != goal.StatusStopped {
		t.Fatalf("Status after stop = %q, want %q", stopped.Status, goal.StatusStopped)
	}

	close(auditor.release)
	outcome := <-steps
	if outcome.err != nil {
		t.Fatalf("Step error = %v, want nil", outcome.err)
	}
	if outcome.result.Action != goal.ActionStopped {
		t.Errorf("Action = %q, want %q", outcome.result.Action, goal.ActionStopped)
	}
	if outcome.result.Goal.Status != goal.StatusStopped {
		t.Errorf("Status = %q, want %q", outcome.result.Goal.Status, goal.StatusStopped)
	}
	if outcome.result.Goal.LastVerdict != "" {
		t.Errorf("LastVerdict = %q, want empty (discarded)", outcome.result.Goal.LastVerdict)
	}
	if got := auditor.Calls(); got != 1 {
		t.Errorf("auditor calls = %d, want 1", got)
	}

	if _, err := engine.Resume(context.Background(), tenantID, "run-1"); !errors.Is(err, goal.ErrGoalTerminal) {
		t.Errorf("resume stopped: err = %v, want ErrGoalTerminal", err)
	}
}

func TestPauseDuringAuditDiscardsVerdict(t *testing.T) {
	auditor := &blockingAuditor{
		started: make(chan struct{}),
		release: make(chan struct{}),
		verdict: goal.VerdictDone,
	}
	engine, _ := newTestEngine(t, auditor)
	startGoal(t, engine, defaultRequest("run-1"))

	type stepOutcome struct {
		result goal.StepResult
		err    error
	}
	steps := make(chan stepOutcome, 1)
	go func() {
		result, err := engine.Step(context.Background(), tenantID, "run-1")
		steps <- stepOutcome{result: result, err: err}
	}()

	select {
	case <-auditor.started:
	case <-time.After(5 * time.Second):
		t.Fatal("auditor did not start")
	}

	paused, err := engine.Pause(context.Background(), tenantID, "run-1")
	if err != nil {
		t.Fatalf("pause: %v", err)
	}
	if paused.Status != goal.StatusPaused {
		t.Fatalf("Status after pause = %q, want %q", paused.Status, goal.StatusPaused)
	}

	close(auditor.release)
	outcome := <-steps
	if outcome.err != nil {
		t.Fatalf("Step error = %v, want nil", outcome.err)
	}
	if outcome.result.Action != goal.ActionPaused {
		t.Errorf("Action = %q, want %q", outcome.result.Action, goal.ActionPaused)
	}
	if outcome.result.Goal.Status != goal.StatusPaused {
		t.Errorf("Status = %q, want %q", outcome.result.Goal.Status, goal.StatusPaused)
	}
	if outcome.result.Goal.LastVerdict != "" {
		t.Errorf("LastVerdict = %q, want empty (discarded)", outcome.result.Goal.LastVerdict)
	}

	if _, err := engine.Resume(context.Background(), tenantID, "run-1"); err != nil {
		t.Fatalf("resume: %v", err)
	}
	result := mustStep(t, engine, "run-1")
	if result.Action != goal.ActionDone {
		t.Errorf("Action after resume = %q, want %q", result.Action, goal.ActionDone)
	}
	if got := auditor.Calls(); got != 2 {
		t.Errorf("auditor calls = %d, want 2", got)
	}
}

func TestAuditSurvivesCallerCancellation(t *testing.T) {
	auditor := &fakeAuditor{verdicts: []goal.Verdict{goal.VerdictDone}}
	engine, _ := newTestEngine(t, auditor)
	startGoal(t, engine, defaultRequest("run-1"))

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	result, err := engine.Step(ctx, tenantID, "run-1")
	if err != nil {
		t.Fatalf("Step error = %v, want nil", err)
	}
	if result.Action != goal.ActionDone {
		t.Errorf("Action = %q, want %q", result.Action, goal.ActionDone)
	}
	if got := auditor.Calls(); got != 1 {
		t.Errorf("auditor calls = %d, want 1", got)
	}
}

func TestQuietWindowGatesAuditor(t *testing.T) {
	auditor := &fakeAuditor{verdicts: []goal.Verdict{goal.VerdictDone}}
	engine, clock := newTestEngine(t, auditor)
	req := defaultRequest("run-1")
	req.Policy = goal.Policy{QuietWindow: 10 * time.Second}
	started := startGoal(t, engine, req)

	first := mustStep(t, engine, "run-1")
	if first.Action != goal.ActionWait {
		t.Errorf("Action = %q, want %q", first.Action, goal.ActionWait)
	}
	wantReady := started.LastActivity.Add(10 * time.Second)
	if !first.ReadyAt.Equal(wantReady) {
		t.Errorf("ReadyAt = %v, want %v", first.ReadyAt, wantReady)
	}
	if got := auditor.Calls(); got != 0 {
		t.Errorf("auditor calls during quiet window = %d, want 0", got)
	}

	clock.Advance(9 * time.Second)
	second := mustStep(t, engine, "run-1")
	if second.Action != goal.ActionWait {
		t.Errorf("Action after 9s = %q, want %q", second.Action, goal.ActionWait)
	}
	if got := auditor.Calls(); got != 0 {
		t.Errorf("auditor calls after 9s = %d, want 0", got)
	}

	clock.Advance(time.Second)
	third := mustStep(t, engine, "run-1")
	if third.Action != goal.ActionDone {
		t.Errorf("Action after 10s = %q, want %q", third.Action, goal.ActionDone)
	}
	if got := auditor.Calls(); got != 1 {
		t.Errorf("auditor calls after 10s = %d, want 1", got)
	}
}

func TestStartValidatesAndKeepsOneGoalPerRun(t *testing.T) {
	engine, _ := newTestEngine(t, &fakeAuditor{verdicts: []goal.Verdict{goal.VerdictDone}})

	missingObjective := defaultRequest("run-1")
	missingObjective.Objective.Statement = "  "
	if _, err := engine.Start(context.Background(), &missingObjective); !errors.Is(err, goal.ErrInvalidRequest) {
		t.Errorf("missing objective: err = %v, want ErrInvalidRequest", err)
	}

	negativeBudget := defaultRequest("run-1")
	negativeBudget.Budget = goal.Budget{MaxTokens: -1}
	if _, err := engine.Start(context.Background(), &negativeBudget); !errors.Is(err, goal.ErrInvalidRequest) {
		t.Errorf("negative budget: err = %v, want ErrInvalidRequest", err)
	}

	created := startGoal(t, engine, defaultRequest("run-1"))
	if created.ID == "" {
		t.Fatal("goal ID is empty")
	}
	if created.Status != goal.StatusActive {
		t.Errorf("Status = %q, want %q", created.Status, goal.StatusActive)
	}
	if created.Policy.MaxBlocked != goal.DefaultMaxBlocked {
		t.Errorf("MaxBlocked = %d, want %d", created.Policy.MaxBlocked, goal.DefaultMaxBlocked)
	}

	duplicate := defaultRequest("run-1")
	if _, err := engine.Start(context.Background(), &duplicate); !errors.Is(err, goal.ErrGoalExists) {
		t.Errorf("duplicate start: err = %v, want ErrGoalExists", err)
	}

	otherTenant := defaultRequest("run-1")
	otherTenant.TenantID = "tenant-2"
	if _, err := engine.Start(context.Background(), &otherTenant); !errors.Is(err, goal.ErrGoalExists) {
		t.Errorf("cross-tenant duplicate: err = %v, want ErrGoalExists", err)
	}
	if _, err := engine.Get(context.Background(), "tenant-2", "run-1"); !errors.Is(err, goal.ErrGoalNotFound) {
		t.Errorf("wrong tenant: err = %v, want ErrGoalNotFound", err)
	}
}
