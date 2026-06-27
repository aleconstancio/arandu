// Package domain defines pure domain types for the Talos framework.
// These types have no dependencies on infrastructure or provider packages.
package domain

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"time"
)

// Category represents a content classification category.
type Category string

// ToneProfile captures emotional tone characteristics of a message.
type ToneProfile struct {
	Intensity float64 `json:"intensity"`
	Euphoria  float64 `json:"euphoria"`
	Conflict  float64 `json:"conflict"`
}

// Classification represents the result of classifying a message.
type Classification struct {
	Primary    Category         `json:"primary"`
	Categories []Category      `json:"categories"`
	Scores     map[Category]int `json:"scores"`
	Tone       ToneProfile      `json:"tone"`
}

// Classifier classifies messages into categories with tone analysis.
type Classifier interface {
	Classify(ctx context.Context, content string) (Classification, error)
}

// CoreIdentityProfile defines the top-level identity family for a bot.
type CoreIdentityProfile struct {
	ID             string    `json:"id"`
	Name           string    `json:"name"`
	DisplayName    string    `json:"display_name"`
	AvatarURL      string    `json:"avatar_url"`
	Description    string    `json:"description"`
	IdentityPrompt string    `json:"identity_prompt"`
	CoreValues     []string  `json:"core_values"`
	IsEnabled      bool      `json:"is_enabled"`
	IsDefault      bool      `json:"is_default"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

// PersonaOverlay defines a style/posture module attached to a core identity.
type PersonaOverlay struct {
	ID             string             `json:"id"`
	IdentityID     string             `json:"identity_id"`
	Name           string             `json:"name"`
	Description    string             `json:"description"`
	StylePrompt    string             `json:"style_prompt"`
	Traits         map[string]float64 `json:"traits"`
	AllowedIntents []string           `json:"allowed_intents"`
	IsEnabled      bool               `json:"is_enabled"`
	IsDefault      bool               `json:"is_default"`
	SortOrder      int                `json:"sort_order"`
	CreatedAt      time.Time          `json:"created_at"`
	UpdatedAt      time.Time          `json:"updated_at"`
}

// ResolvedPersona represents a resolved persona with all overlays applied.
type ResolvedPersona struct {
	ID            string              `json:"id"`
	Name          string              `json:"name"`
	SystemPrompt  string              `json:"system_prompt"`
	Identity      CoreIdentityProfile `json:"identity"`
	Overlays      []PersonaOverlay    `json:"overlays"`
	AdaptiveStyle map[string]any      `json:"adaptive_style,omitempty"`
	Locale        string              `json:"locale,omitempty"`
}

// BuildSystemPrompt returns the pre-built system prompt for this persona.
// If SystemPrompt is empty, it builds the prompt from identity and overlays.
func (rp *ResolvedPersona) BuildSystemPrompt() string {
	if rp == nil {
		return ""
	}
	if rp.SystemPrompt != "" {
		return rp.SystemPrompt
	}
	var sb strings.Builder
	if rp.Identity.IdentityPrompt != "" {
		sb.WriteString(rp.Identity.IdentityPrompt)
		sb.WriteString("\n\n")
	}
	for i, overlay := range rp.Overlays {
		if i == 0 {
			sb.WriteString("STYLE GUIDELINE: ")
		} else {
			sb.WriteString("\n\nSTYLE MODULATOR: ")
		}
		sb.WriteString(overlay.StylePrompt)
	}
	if len(rp.AdaptiveStyle) > 0 {
		sb.WriteString("\n\nADAPTIVE ADJUSTMENT:\n")
		keys := make([]string, 0, len(rp.AdaptiveStyle))
		for key := range rp.AdaptiveStyle {
			keys = append(keys, key)
		}
		sort.Strings(keys)
		for _, key := range keys {
			sb.WriteString(fmt.Sprintf("- %s: %v\n", key, rp.AdaptiveStyle[key]))
		}
	}
	return strings.TrimSpace(sb.String())
}

// ResolveContext contains the context parameters for persona resolution.
type ResolveContext struct {
	ChannelID string `json:"channel_id"`
	Intent    string `json:"intent"`
	Mode      string `json:"mode"`
}

// Resolver resolves a persona for a given context.
type Resolver interface {
	Resolve(ctx context.Context, participantID string, rctx ResolveContext) (*ResolvedPersona, error)
}

// ToolCategory classifies a tool's domain for routing, auditing, and compliance.
type ToolCategory string

const (
	CategoryInternal   ToolCategory = "internal"
	CategoryBrowser    ToolCategory = "browser"
	CategoryCompliance ToolCategory = "compliance"
	CategoryMemory     ToolCategory = "memory"
	CategoryMCP        ToolCategory = "mcp"
)

// ToolDefinition describes a tool available to the LLM.
type ToolDefinition struct {
	Type     string           `json:"type"`
	Category ToolCategory     `json:"category,omitempty"`
	Function Function         `json:"function"`
}

// PipelineInput is the normalized input after ingestion.
type PipelineInput struct {
	TurnID        string            `json:"turn_id"`
	OrganizationID string          `json:"organization_id"`
	ParticipantID string            `json:"participant_id"`
	ChannelID     string            `json:"channel_id"`
	Content       string            `json:"content"`
	Metadata      map[string]string `json:"metadata,omitempty"`
	RawPayload    any               `json:"raw_payload,omitempty"`
}

// ReasoningStep captures one step of the agent's internal reasoning.
type ReasoningStep struct {
	Label   string `json:"label"`
	Content string `json:"content"`
}

// MemoryOp describes a memory operation the agent wants to perform.
type MemoryOp struct {
	Op    string `json:"op"`
	Key   string `json:"key,omitempty"`
	Value string `json:"value,omitempty"`
}

// GateResult captures the outcome of the gate step.
type GateResult struct {
	ShouldProceed bool           `json:"should_proceed"`
	Reason        string         `json:"reason,omitempty"`
	Metadata      map[string]any `json:"metadata,omitempty"`
}

// GaterResult is a backward-compat alias for GateResult.
type GaterResult = GateResult

// ToolCall represents a tool call from the LLM.
type ToolCall struct {
	ID       string       `json:"id"`
	Type     string       `json:"type"`
	Function FunctionCall `json:"function"`
}

// FunctionCall holds the name and serialized arguments of a tool call.
type FunctionCall struct {
	Name      string `json:"name"`
	Arguments string `json:"arguments"`
}

// Function describes a callable function for tool definitions.
type Function struct {
	Name        string      `json:"name"`
	Description string      `json:"description"`
	Parameters  interface{} `json:"parameters"`
}

// ToolResult represents the result of executing a tool.
type ToolResult struct {
	Output  json.RawMessage `json:"output"`
	IsError bool            `json:"is_error,omitempty"`
}

// Completion represents the result of an LLM completion.
type Completion struct {
	Text         string     `json:"text"`
	ToolCalls    []ToolCall `json:"tool_calls,omitempty"`
	FinishReason string     `json:"finish_reason,omitempty"`
	Usage        *Usage     `json:"usage,omitempty"`
}

// Usage reports token consumption from an LLM call.
type Usage struct {
	PromptTokens     int `json:"prompt_tokens"`
	CompletionTokens int `json:"completion_tokens"`
	TotalTokens      int `json:"total_tokens"`
}

// ResponsePlan is the structured output of the Generator stage.
type ResponsePlan struct {
	Reasoning    []ReasoningStep      `json:"reasoning,omitempty"`
	ResponseText string               `json:"response_text"`
	ToolCalls    []ToolCall           `json:"tool_calls,omitempty"`
	MemoryOps    []MemoryOp           `json:"memory_ops,omitempty"`
	Citations    []string             `json:"citations,omitempty"`
	Meta         map[string]any       `json:"meta,omitempty"`
}

// GatewayTurnResult is the output of the Generator stage.
type GatewayTurnResult struct {
	ReplyText          string                `json:"reply_text"`
	SuggestedReactions []string              `json:"suggested_reactions,omitempty"`
	InternalMonologue  string                `json:"internal_monologue,omitempty"`
	GroundingLedger    []string              `json:"grounding_ledger,omitempty"`
	StanceUpdates      []string              `json:"stance_updates,omitempty"`
	Completion         Completion            `json:"completion,omitempty"`
	ResponsePlan       *ResponsePlan         `json:"response_plan,omitempty"`
}

// LearningResult captures the learning outcome from a pipeline run.
type LearningResult struct {
	BudgetLogged    bool              `json:"budget_logged"`
	ChannelID       string            `json:"channel_id,omitempty"`
	StanceUpdates   []string          `json:"stance_updates,omitempty"`
	PersonaAdjust   map[string]string `json:"persona_adjust,omitempty"`
	Classification  string            `json:"classification,omitempty"`
	LearningSummary string            `json:"learning_summary,omitempty"`
}

// TurnResult captures the full output of a pipeline run.
// This is the pure domain version with core pipeline fields.
// The agent package extends this with prompt-specific fields (Assembled, Validation)
// in agent.TurnResult — both types coexist and are not aliases.
type TurnResult struct {
	Input          *PipelineInput      `json:"input"`
	Classification Classification      `json:"classification,omitempty"`
	Persona        *ResolvedPersona    `json:"persona,omitempty"`
	Gate           *GateResult         `json:"gate,omitempty"`
	Generated      *GatewayTurnResult  `json:"generated,omitempty"`
	Learning       *LearningResult     `json:"learning,omitempty"`
	Blocked        bool                `json:"blocked"`
	BlockReason    string              `json:"block_reason,omitempty"`
	Gated          bool                `json:"gated"`
	GateReason     string              `json:"gate_reason,omitempty"`
}

// SessionTurn represents a single turn in a conversation session.
type SessionTurn struct {
	ID        string    `json:"id"`
	Role      string    `json:"role"`
	Content   string    `json:"content"`
	Timestamp time.Time `json:"timestamp"`
}

// Session represents a conversation session.
type Session struct {
	ID        string       `json:"id"`
	Turns     []SessionTurn `json:"turns"`
	CreatedAt time.Time    `json:"created_at"`
	UpdatedAt time.Time    `json:"updated_at"`
}
