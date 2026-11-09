package goal

import "time"

// DefaultMaxBlocked is the number of consecutive blocked auditor verdicts
// allowed before a goal stops. A Policy with MaxBlocked <= 0 uses this value.
const DefaultMaxBlocked = 3

// Status is the lifecycle state of a goal.
type Status string

const (
	// StatusActive means the goal is ready to be audited and continued.
	StatusActive Status = "active"
	// StatusPaused means a user paused the goal. It resumes only on request.
	StatusPaused Status = "paused"
	// StatusBlocked means the last audit found no progress, or a gate asked
	// for approval. An auditor-blocked goal may be audited again; a goal that
	// awaits gate approval must be resumed first.
	StatusBlocked Status = "blocked"
	// StatusDone means the goal met its acceptance criteria.
	StatusDone Status = "done"
	// StatusStopped means the goal was stopped by a user or by a stop rule.
	StatusStopped Status = "stopped"
	// StatusFailed means an error stopped the goal.
	StatusFailed Status = "failed"
	// StatusExhausted means the goal used its token, cost or continuation budget.
	StatusExhausted Status = "exhausted"
)

// Valid reports whether s is a defined goal status.
func (s Status) Valid() bool {
	switch s {
	case StatusActive, StatusPaused, StatusBlocked, StatusDone,
		StatusStopped, StatusFailed, StatusExhausted:
		return true
	default:
		return false
	}
}

// Terminal reports whether s is a final status.
func (s Status) Terminal() bool {
	switch s {
	case StatusDone, StatusStopped, StatusFailed, StatusExhausted:
		return true
	default:
		return false
	}
}

// Verdict is the auditor's judgement about a goal.
type Verdict string

const (
	// VerdictContinue asks for another attempt.
	VerdictContinue Verdict = "continue"
	// VerdictDone reports that the objective and acceptance criteria are met.
	VerdictDone Verdict = "done"
	// VerdictBlocked reports that the goal made no progress.
	VerdictBlocked Verdict = "blocked"
)

// Valid reports whether v is a defined verdict.
func (v Verdict) Valid() bool {
	switch v {
	case VerdictContinue, VerdictDone, VerdictBlocked:
		return true
	default:
		return false
	}
}

// Action tells the caller what happened during a Step.
type Action string

const (
	// ActionWait means the quiet window has not elapsed; retry after ReadyAt.
	ActionWait Action = "wait"
	// ActionContinue means the caller should run another attempt.
	ActionContinue Action = "continue"
	// ActionDone means the goal is complete.
	ActionDone Action = "done"
	// ActionBlocked means the auditor found no progress, or a gate vetoed the
	// step. Check Goal.AwaitingApproval to tell the two cases apart.
	ActionBlocked Action = "blocked"
	// ActionAsk means a gate requires human approval before the goal moves on.
	ActionAsk Action = "ask"
	// ActionPaused means a user paused the goal.
	ActionPaused Action = "paused"
	// ActionStopped means a user or a stop rule stopped the goal.
	ActionStopped Action = "stopped"
	// ActionExhausted means the goal ran out of budget.
	ActionExhausted Action = "exhausted"
	// ActionError means Step failed without stopping the goal. The returned
	// error explains why.
	ActionError Action = "error"
	// ActionFailed means an error stopped the goal.
	ActionFailed Action = "failed"
)

// Objective is what the goal must achieve.
type Objective struct {
	// Statement is the goal in one sentence.
	Statement string `json:"statement"`
	// Acceptance lists the observable criteria that prove completion.
	Acceptance []string `json:"acceptance,omitempty"`
}

// Budget limits what a goal may consume. A zero value is unlimited.
type Budget struct {
	// MaxTokens caps the total tokens reported through RecordUsage.
	MaxTokens int64 `json:"max_tokens,omitempty"`
	// MaxCostCents caps the total cost reported through RecordUsage.
	MaxCostCents int64 `json:"max_cost_cents,omitempty"`
	// MaxContinuations caps how many times the auditor may ask for another
	// attempt. The initial attempt does not count. A value <= 0 is unlimited.
	MaxContinuations int `json:"max_continuations,omitempty"`
}

// Policy holds the goal loop stop and audit rules.
type Policy struct {
	// QuietWindow is how long the goal must be idle before the auditor runs.
	// A zero window audits on the next step.
	QuietWindow time.Duration `json:"quiet_window,omitempty"`
	// MaxBlocked is how many consecutive blocked verdicts stop the goal.
	// Values <= 0 use DefaultMaxBlocked.
	MaxBlocked int `json:"max_blocked,omitempty"`
	// StopOnError fails the goal when the auditor returns an error. When
	// false, Step returns the error and leaves the goal unchanged.
	StopOnError bool `json:"stop_on_error,omitempty"`
}

// Goal is one bounded objective attached to one run.
type Goal struct {
	ID        string    `json:"id"`
	TenantID  string    `json:"tenant_id"`
	RunID     string    `json:"run_id"`
	Objective Objective `json:"objective"`
	Status    Status    `json:"status"`
	Budget    Budget    `json:"budget"`
	Policy    Policy    `json:"policy"`

	// Continuations counts accepted VerdictContinue results.
	Continuations int `json:"continuations"`
	// ConsecutiveBlocked counts consecutive VerdictBlocked results. It resets
	// on continue and is not changed by deterministic gate vetoes.
	ConsecutiveBlocked int `json:"consecutive_blocked"`
	// TokensUsed and CostCents accumulate usage reports.
	TokensUsed int64 `json:"tokens_used"`
	CostCents  int64 `json:"cost_cents"`

	// LastVerdict is the last auditor verdict applied or vetoed by a gate.
	LastVerdict Verdict `json:"last_verdict,omitempty"`
	// LastReason explains the last gate veto or stop rule.
	LastReason string `json:"last_reason,omitempty"`
	// GateDecision is the deterministic gate decision that last blocked the
	// goal. It is empty while the goal is not awaiting approval.
	GateDecision GateDecision `json:"gate_decision,omitempty"`
	// AwaitingApproval is true when a gate asked for human approval or blocked
	// the step. Step will not advance the goal until Resume is called.
	AwaitingApproval bool `json:"awaiting_approval"`
	// StopReason explains why a terminal goal stopped.
	StopReason string `json:"stop_reason,omitempty"`

	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
	LastActivity time.Time `json:"last_activity"`
}

// StartRequest creates a goal for a run. A run may have only one goal.
type StartRequest struct {
	TenantID  string    `json:"tenant_id"`
	RunID     string    `json:"run_id"`
	Objective Objective `json:"objective"`
	Budget    Budget    `json:"budget"`
	Policy    Policy    `json:"policy"`
}

// Usage reports work consumed since the last report.
type Usage struct {
	Tokens    int64 `json:"tokens"`
	CostCents int64 `json:"cost_cents"`
}

// StepResult is the outcome of one audit step.
type StepResult struct {
	// Goal is a snapshot of the goal after the step.
	Goal *Goal `json:"goal"`
	// Action tells the caller what to do next.
	Action Action `json:"action"`
	// ReadyAt is set for ActionWait: when the quiet window ends.
	ReadyAt time.Time `json:"ready_at,omitempty"`
}
