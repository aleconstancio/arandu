package tools

import (
	"context"
	"encoding/json"
	"fmt"
)

// PortfolioStatsParams are the parameters for portfolio statistics.
type PortfolioStatsParams struct {
	// No parameters needed - uses context for tenant/org scoping
}

// NewPortfolioStatsTool returns a tool that provides portfolio statistics.
// The tool uses the legal context from the pipeline to scope results.
func NewPortfolioStatsTool() BaseTool {
	return NewFuncTool(
		ToolInfo{
			Name:        "portfolio_stats",
			Description: "Get portfolio statistics and metrics (items by state, urgency distribution)",
			Parameters: map[string]any{
				"type":       "object",
				"properties": map[string]any{},
			},
			Required: []string{},
		},
		func(ctx context.Context, input json.RawMessage) (ToolResponse, error) {
			// Generic implementation - returns empty stats
			// Consumers should override this with database queries
			stats := map[string]any{
				"total":      0,
				"by_state":   map[string]int{},
				"by_urgency": map[string]int{},
			}
			return FormatResponse(stats), nil
		},
	)
}

// PendingReviewsParams are the parameters for pending reviews.
type PendingReviewsParams struct {
	// No parameters needed
}

// NewPendingReviewsTool returns a tool that lists items pending review.
func NewPendingReviewsTool() BaseTool {
	return NewFuncTool(
		ToolInfo{
			Name:        "pending_reviews",
			Description: "List items pending human review or approval",
			Parameters: map[string]any{
				"type":       "object",
				"properties": map[string]any{},
			},
			Required: []string{},
		},
		func(ctx context.Context, input json.RawMessage) (ToolResponse, error) {
			// Generic implementation - returns empty list
			result := map[string]any{
				"total": 0,
				"items": []any{},
			}
			return FormatResponse(result), nil
		},
	)
}

// CaseSummaryParams are the parameters for case summary.
type CaseSummaryParams struct {
	CaseID string `json:"case_id" description:"The unique identifier of the case"`
}

// NewCaseSummaryTool returns a tool that provides a summary of a case.
func NewCaseSummaryTool() BaseTool {
	return NewFuncTool(
		ToolInfo{
			Name:        "case_summary",
			Description: "Get a summary of a specific case by its ID",
			Parameters: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"case_id": map[string]any{
						"type":        "string",
						"description": "The unique identifier of the case",
					},
				},
			},
			Required: []string{"case_id"},
		},
		func(ctx context.Context, input json.RawMessage) (ToolResponse, error) {
			var params CaseSummaryParams
			if err := json.Unmarshal(input, &params); err != nil {
				return ErrorResponse(fmt.Sprintf("invalid parameters: %v", err)), nil
			}

			if params.CaseID == "" {
				return ErrorResponse("case_id is required"), nil
			}

			// Generic implementation - returns case ID
			result := map[string]any{
				"case_id": params.CaseID,
				"status":  "not_found",
			}
			return FormatResponse(result), nil
		},
	)
}

// DeadlineCalendarParams are the parameters for deadline calendar.
type DeadlineCalendarParams struct {
	DaysAhead int `json:"days_ahead,omitempty" description:"Number of days to look ahead (default 7)"`
}

// NewDeadlineCalendarTool returns a tool that shows upcoming deadlines.
func NewDeadlineCalendarTool() BaseTool {
	return NewFuncTool(
		ToolInfo{
			Name:        "deadline_calendar",
			Description: "View upcoming deadlines in a calendar format",
			Parameters: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"days_ahead": map[string]any{
						"type":        "integer",
						"description": "Number of days to look ahead (default 7)",
					},
				},
			},
			Required: []string{},
		},
		func(ctx context.Context, input json.RawMessage) (ToolResponse, error) {
			var params DeadlineCalendarParams
			if err := json.Unmarshal(input, &params); err != nil {
				return ErrorResponse(fmt.Sprintf("invalid parameters: %v", err)), nil
			}
			if params.DaysAhead <= 0 {
				params.DaysAhead = 7
			}

			result := map[string]any{
				"total":      0,
				"days_ahead": params.DaysAhead,
				"deadlines":  []any{},
			}
			return FormatResponse(result), nil
		},
	)
}

// DeadlineDashboardParams are the parameters for deadline dashboard.
type DeadlineDashboardParams struct {
	DaysAhead int `json:"days_ahead,omitempty" description:"Number of days to look ahead (default 30)"`
}

// NewDeadlineDashboardTool returns a tool that shows deadline dashboard.
func NewDeadlineDashboardTool() BaseTool {
	return NewFuncTool(
		ToolInfo{
			Name:        "deadline_dashboard",
			Description: "View deadline dashboard with overdue and upcoming deadlines by urgency",
			Parameters: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"days_ahead": map[string]any{
						"type":        "integer",
						"description": "Number of days to look ahead (default 30)",
					},
				},
			},
			Required: []string{},
		},
		func(ctx context.Context, input json.RawMessage) (ToolResponse, error) {
			var params DeadlineDashboardParams
			if err := json.Unmarshal(input, &params); err != nil {
				return ErrorResponse(fmt.Sprintf("invalid parameters: %v", err)), nil
			}
			if params.DaysAhead <= 0 {
				params.DaysAhead = 30
			}

			result := map[string]any{
				"days_ahead":     params.DaysAhead,
				"total_deadlines": 0,
				"by_urgency": map[string]int{
					"critical": 0,
					"high":     0,
					"medium":   0,
					"low":      0,
				},
			}
			return FormatResponse(result), nil
		},
	)
}

// DeadlineConflictParams are the parameters for deadline conflict detection.
type DeadlineConflictParams struct {
	DaysAhead int `json:"days_ahead,omitempty" description:"Number of days to scan for conflicts (default 14)"`
}

// NewDeadlineConflictTool returns a tool that detects deadline conflicts.
func NewDeadlineConflictTool() BaseTool {
	return NewFuncTool(
		ToolInfo{
			Name:        "detect_deadline_conflicts",
			Description: "Detect scheduling conflicts between deadlines",
			Parameters: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"days_ahead": map[string]any{
						"type":        "integer",
						"description": "Number of days to scan for conflicts (default 14)",
					},
				},
			},
			Required: []string{},
		},
		func(ctx context.Context, input json.RawMessage) (ToolResponse, error) {
			var params DeadlineConflictParams
			if err := json.Unmarshal(input, &params); err != nil {
				return ErrorResponse(fmt.Sprintf("invalid parameters: %v", err)), nil
			}
			if params.DaysAhead <= 0 {
				params.DaysAhead = 14
			}

			result := map[string]any{
				"days_ahead":      params.DaysAhead,
				"conflicts_found": 0,
				"conflicts":       []any{},
			}
			return FormatResponse(result), nil
		},
	)
}

// SimilarCasesParams are the parameters for finding similar cases.
type SimilarCasesParams struct {
	Limit int `json:"limit,omitempty" description:"Maximum number of similar cases to return (default 5)"`
}

// NewSimilarCasesTool returns a tool that finds similar cases.
func NewSimilarCasesTool() BaseTool {
	return NewFuncTool(
		ToolInfo{
			Name:        "find_similar_cases",
			Description: "Find similar cases in the portfolio based on keywords or characteristics",
			Parameters: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"limit": map[string]any{
						"type":        "integer",
						"description": "Maximum number of similar cases to return (default 5)",
					},
				},
			},
			Required: []string{},
		},
		func(ctx context.Context, input json.RawMessage) (ToolResponse, error) {
			var params SimilarCasesParams
			if err := json.Unmarshal(input, &params); err != nil {
				return ErrorResponse(fmt.Sprintf("invalid parameters: %v", err)), nil
			}
			if params.Limit <= 0 {
				params.Limit = 5
			}

			result := map[string]any{
				"limit":   params.Limit,
				"results": []any{},
			}
			return FormatResponse(result), nil
		},
	)
}
