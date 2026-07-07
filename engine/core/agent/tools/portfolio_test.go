package tools

import (
	"context"
	"encoding/json"
	"testing"
)

func TestPortfolioStatsTool(t *testing.T) {
	tool := NewPortfolioStatsTool()
	info := tool.Info()

	if info.Name != "portfolio_stats" {
		t.Errorf("Name = %q, want %q", info.Name, "portfolio_stats")
	}

	resp, err := tool.Run(context.Background(), json.RawMessage(`{}`))
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}
	if resp.IsError {
		t.Errorf("IsError = true, want false")
	}

	var result map[string]any
	if err := json.Unmarshal([]byte(resp.Content), &result); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}
	if _, ok := result["total"]; !ok {
		t.Error("response missing 'total' field")
	}
}

func TestPendingReviewsTool(t *testing.T) {
	tool := NewPendingReviewsTool()
	info := tool.Info()

	if info.Name != "pending_reviews" {
		t.Errorf("Name = %q, want %q", info.Name, "pending_reviews")
	}

	resp, err := tool.Run(context.Background(), json.RawMessage(`{}`))
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}
	if resp.IsError {
		t.Errorf("IsError = true, want false")
	}
}

func TestCaseSummaryTool(t *testing.T) {
	tool := NewCaseSummaryTool()
	info := tool.Info()

	if info.Name != "case_summary" {
		t.Errorf("Name = %q, want %q", info.Name, "case_summary")
	}

	// Test with valid params
	resp, err := tool.Run(context.Background(), json.RawMessage(`{"case_id": "case-123"}`))
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}
	if resp.IsError {
		t.Errorf("IsError = true, want false")
	}

	var result map[string]any
	if err := json.Unmarshal([]byte(resp.Content), &result); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}
	if result["case_id"] != "case-123" {
		t.Errorf("case_id = %v, want %q", result["case_id"], "case-123")
	}

	// Test with missing required param
	resp, err = tool.Run(context.Background(), json.RawMessage(`{}`))
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}
	if !resp.IsError {
		t.Errorf("IsError = false, want true for missing required param")
	}
}

func TestDeadlineCalendarTool(t *testing.T) {
	tool := NewDeadlineCalendarTool()
	info := tool.Info()

	if info.Name != "deadline_calendar" {
		t.Errorf("Name = %q, want %q", info.Name, "deadline_calendar")
	}

	// Test with default days_ahead
	resp, err := tool.Run(context.Background(), json.RawMessage(`{}`))
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}
	if resp.IsError {
		t.Errorf("IsError = true, want false")
	}

	var result map[string]any
	if err := json.Unmarshal([]byte(resp.Content), &result); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}
	if result["days_ahead"] != float64(7) {
		t.Errorf("days_ahead = %v, want 7", result["days_ahead"])
	}

	// Test with custom days_ahead
	resp, err = tool.Run(context.Background(), json.RawMessage(`{"days_ahead": 14}`))
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}
	if err := json.Unmarshal([]byte(resp.Content), &result); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}
	if result["days_ahead"] != float64(14) {
		t.Errorf("days_ahead = %v, want 14", result["days_ahead"])
	}
}

func TestDeadlineDashboardTool(t *testing.T) {
	tool := NewDeadlineDashboardTool()
	info := tool.Info()

	if info.Name != "deadline_dashboard" {
		t.Errorf("Name = %q, want %q", info.Name, "deadline_dashboard")
	}

	resp, err := tool.Run(context.Background(), json.RawMessage(`{}`))
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}
	if resp.IsError {
		t.Errorf("IsError = true, want false")
	}

	var result map[string]any
	if err := json.Unmarshal([]byte(resp.Content), &result); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}
	if _, ok := result["by_urgency"]; !ok {
		t.Error("response missing 'by_urgency' field")
	}
}

func TestDeadlineConflictTool(t *testing.T) {
	tool := NewDeadlineConflictTool()
	info := tool.Info()

	if info.Name != "detect_deadline_conflicts" {
		t.Errorf("Name = %q, want %q", info.Name, "detect_deadline_conflicts")
	}

	resp, err := tool.Run(context.Background(), json.RawMessage(`{}`))
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}
	if resp.IsError {
		t.Errorf("IsError = true, want false")
	}

	var result map[string]any
	if err := json.Unmarshal([]byte(resp.Content), &result); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}
	if _, ok := result["conflicts_found"]; !ok {
		t.Error("response missing 'conflicts_found' field")
	}
}

func TestSimilarCasesTool(t *testing.T) {
	tool := NewSimilarCasesTool()
	info := tool.Info()

	if info.Name != "find_similar_cases" {
		t.Errorf("Name = %q, want %q", info.Name, "find_similar_cases")
	}

	// Test with default limit
	resp, err := tool.Run(context.Background(), json.RawMessage(`{}`))
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}
	if resp.IsError {
		t.Errorf("IsError = true, want false")
	}

	var result map[string]any
	if err := json.Unmarshal([]byte(resp.Content), &result); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}
	if result["limit"] != float64(5) {
		t.Errorf("limit = %v, want 5", result["limit"])
	}

	// Test with custom limit
	resp, err = tool.Run(context.Background(), json.RawMessage(`{"limit": 10}`))
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}
	if err := json.Unmarshal([]byte(resp.Content), &result); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}
	if result["limit"] != float64(10) {
		t.Errorf("limit = %v, want 10", result["limit"])
	}
}

func TestPortfolioTools(t *testing.T) {
	tools := PortfolioTools()
	if len(tools) != 7 {
		t.Errorf("PortfolioTools() returned %d tools, want 7", len(tools))
	}

	names := make(map[string]bool)
	for _, tool := range tools {
		names[tool.Info().Name] = true
	}

	expected := []string{
		"portfolio_stats",
		"pending_reviews",
		"case_summary",
		"deadline_calendar",
		"deadline_dashboard",
		"detect_deadline_conflicts",
		"find_similar_cases",
	}

	for _, name := range expected {
		if !names[name] {
			t.Errorf("PortfolioTools() missing tool %q", name)
		}
	}
}
