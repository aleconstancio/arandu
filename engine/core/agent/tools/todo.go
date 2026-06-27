package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
)

type TodoItem struct {
	Content  string `json:"content"`
	Status   string `json:"status"`   // "pending", "in_progress", "completed", "cancelled"
	Priority string `json:"priority"` // "high", "medium", "low"
}

type TodoParams struct {
	Todos []TodoItem `json:"todos"`
}

// NewTodoTool creates a task tracking tool for agents.
func NewTodoTool() BaseTool {
	return NewFuncTool(
		ToolInfo{
			Name:        "todowrite",
			Description: "Creates or updates a structured task list for tracking progress during multi-step work. Use when you have 3+ steps to complete.",
			Parameters: map[string]any{
				"todos": map[string]any{
					"type":        "array",
					"description": "The complete list of todos (replaces existing list)",
					"items": map[string]any{
						"type": "object",
						"properties": map[string]any{
							"content": map[string]any{
								"type":        "string",
								"description": "Brief description of the task",
							},
							"status": map[string]any{
								"type":        "string",
								"enum":        []string{"pending", "in_progress", "completed", "cancelled"},
								"description": "Current status of the task",
							},
							"priority": map[string]any{
								"type":        "string",
								"enum":        []string{"high", "medium", "low"},
								"description": "Priority level",
							},
						},
						"required": []string{"content", "status", "priority"},
					},
				},
			},
			Required: []string{"todos"},
		},
		func(ctx context.Context, input json.RawMessage) (ToolResponse, error) {
			var params TodoParams
			if err := json.Unmarshal(input, &params); err != nil {
				return ErrorResponse("invalid parameters"), nil
			}

			if len(params.Todos) == 0 {
				return ErrorResponse("todos list cannot be empty"), nil
			}

			// Validate statuses
			validStatuses := map[string]bool{
				"pending": true, "in_progress": true, "completed": true, "cancelled": true,
			}
			for _, todo := range params.Todos {
				if !validStatuses[todo.Status] {
					return ErrorResponse(fmt.Sprintf("invalid status: %s", todo.Status)), nil
				}
			}

			// Format the todo list for display
			var sb strings.Builder
			completed := 0
			total := len(params.Todos)

			for _, todo := range params.Todos {
				marker := " "
				switch todo.Status {
				case "completed":
					marker = "x"
					completed++
				case "in_progress":
					marker = "~"
				case "cancelled":
					marker = "-"
				}

				priority := ""
				if todo.Priority == "high" {
					priority = " [HIGH]"
				}

				fmt.Fprintf(&sb, "[%s] %s%s\n", marker, todo.Content, priority)
			}

			summary := fmt.Sprintf("\n--- %d/%d tasks completed ---\n%s", completed, total, sb.String())

			return TextResponse(summary), nil
		},
	)
}
