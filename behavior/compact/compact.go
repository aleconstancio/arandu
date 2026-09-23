package compact

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/urupedev/arandu/v2/behavior/session"
	"github.com/urupedev/arandu/v2/domain"
)

// Compactor monitors token usage and auto-summarizes when approaching limits.
type Compactor struct {
	llm              domain.LLMClient
	sessionStore     session.Store
	organizationID   string
	threshold        float64
	model            string
	maxTokens        int
	maxContextWindow int
	logger           *slog.Logger
}

// Option configures the Compactor.
type Option func(*Compactor)

// WithOrganizationID sets the organization/tenant ID for session operations.
func WithOrganizationID(orgID string) Option {
	return func(c *Compactor) { c.organizationID = orgID }
}

// WithThreshold sets the token usage threshold (0.0-1.0) that triggers compaction.
func WithThreshold(t float64) Option {
	return func(c *Compactor) { c.threshold = t }
}

// WithModel sets the model to use for summarization.
func WithModel(model string) Option {
	return func(c *Compactor) { c.model = model }
}

// WithMaxTokens sets the max tokens for the summarizer response.
func WithMaxTokens(n int) Option {
	return func(c *Compactor) { c.maxTokens = n }
}

// WithMaxContextWindow sets the model's context window size.
func WithMaxContextWindow(n int) Option {
	return func(c *Compactor) { c.maxContextWindow = n }
}

// NewCompactor creates a new auto-compact service.
func NewCompactor(llm domain.LLMClient, store session.Store, opts ...Option) *Compactor {
	c := &Compactor{
		llm:              llm,
		sessionStore:     store,
		organizationID:   "default",
		threshold:        0.9,
		model:            "openai/gpt-4o-mini",
		maxTokens:        2000,
		maxContextWindow: 128000,
		logger:           slog.Default(),
	}
	for _, opt := range opts {
		opt(c)
	}
	if c.organizationID == "" {
		c.organizationID = "default"
	}
	return c
}

// ShouldCompact returns true if the session's turn count suggests compaction is needed.
func (c *Compactor) ShouldCompact(ctx context.Context, sessionID string) (bool, error) {
	return c.ShouldCompactTenant(ctx, c.organizationID, sessionID)
}

// ShouldCompactTenant returns true if the session's turn count suggests compaction is needed for a specific tenant.
func (c *Compactor) ShouldCompactTenant(ctx context.Context, orgID, sessionID string) (bool, error) {
	if orgID == "" {
		orgID = "default"
	}
	sesh, err := c.sessionStore.Get(ctx, orgID, sessionID)
	if err != nil {
		return false, fmt.Errorf("get session: %w", err)
	}

	totalChars := 0
	for _, turn := range sesh.Turns {
		totalChars += len(turn.Content)
	}

	estimatedTokens := totalChars / 4
	maxTokens := c.maxContextWindow
	thresholdTokens := int(float64(maxTokens) * c.threshold)

	return estimatedTokens > thresholdTokens, nil
}

// Compact summarizes the session history. It adds a summary turn to the session
// and truncates old turns, preserving context continuity via SummaryMessageID.
func (c *Compactor) Compact(ctx context.Context, sessionID string) error {
	return c.CompactTenant(ctx, c.organizationID, sessionID)
}

// CompactTenant summarizes the session history for a specific tenant.
func (c *Compactor) CompactTenant(ctx context.Context, orgID, sessionID string) error {
	if orgID == "" {
		orgID = "default"
	}
	sesh, err := c.sessionStore.Get(ctx, orgID, sessionID)
	if err != nil {
		return fmt.Errorf("get session: %w", err)
	}

	if len(sesh.Turns) == 0 {
		return nil
	}

	// Build conversation text for summarization
	var sb strings.Builder
	for _, turn := range sesh.Turns {
		role := "User"
		if turn.Role == "assistant" {
			role = "Assistant"
		}
		sb.WriteString(fmt.Sprintf("%s: %s\n\n", role, turn.Content))
	}

	// Ask LLM to summarize
	summaryPrompt := "Provide a detailed but concise summary of the conversation above. Focus on: what was discussed, what was accomplished, key decisions made, and what remains to be done. Preserve important context that would be needed to continue the conversation."

	messages := []domain.Message{
		{Role: "user", Content: sb.String() + "\n\n" + summaryPrompt},
	}

	temp := 0.3
	maxTokens := c.maxTokens
	response, err := c.llm.Complete(ctx, messages, nil, domain.RequestOptions{
		Model:           c.model,
		MaxOutputTokens: &maxTokens,
		Temperature:     &temp,
	})
	if err != nil {
		return fmt.Errorf("summarize: %w", err)
	}

	summary := strings.TrimSpace(response.Text)
	if summary == "" {
		return nil
	}

	// Add summary as a turn via AddTurn (the store handles persistence)
	summaryTurn := session.Turn{
		ID:        fmt.Sprintf("summary-%d", time.Now().UnixMilli()),
		Role:      "assistant",
		Content:   fmt.Sprintf("[Conversation Summary]\n%s", summary),
		Timestamp: time.Now(),
	}

	// Add the summary turn - maxTurns=1 keeps only this turn
	if err := c.sessionStore.AddTurn(ctx, orgID, sessionID, summaryTurn, 1); err != nil {
		return fmt.Errorf("add summary turn: %w", err)
	}

	c.logger.Info("session compacted",
		"organization", orgID,
		"session", sessionID,
		"summary_length", len(summary),
	)

	return nil
}
