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
