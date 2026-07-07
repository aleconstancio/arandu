package tools

// BuiltinTools returns all built-in agent tools.
func BuiltinTools() []BaseTool {
	return []BaseTool{
		NewBashTool(),
		NewReadFileTool(),
		NewWriteFileTool(),
		NewEditFileTool(),
		NewGlobTool(),
		NewGrepTool(),
		NewDiagnosticsTool(),
		NewTodoTool(),
	}
}

// ReadOnlyTools returns only read-only built-in tools.
func ReadOnlyTools() []BaseTool {
	return []BaseTool{
		NewReadFileTool(),
		NewGlobTool(),
		NewGrepTool(),
		NewDiagnosticsTool(),
		NewTodoTool(),
	}
}

// PortfolioTools returns tools for portfolio management and analytics.
// These are domain-agnostic tools that can be used by any application.
func PortfolioTools() []BaseTool {
	return []BaseTool{
		NewPortfolioStatsTool(),
		NewPendingReviewsTool(),
		NewCaseSummaryTool(),
		NewDeadlineCalendarTool(),
		NewDeadlineDashboardTool(),
		NewDeadlineConflictTool(),
		NewSimilarCasesTool(),
	}
}
