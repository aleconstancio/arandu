package gateway

import (
	"context"
	"encoding/json"
	"testing"
)

type testToolInput struct {
	Query   string `json:"query" description:"The search query"`
	Limit   int    `json:"limit,omitempty"`
	Verbose bool   `json:"verbose,omitempty"`
}

func TestFuncToolSchema(t *testing.T) {
	tool := NewFuncTool("search", "Search for things", func(ctx context.Context, input testToolInput) (any, error) {
		return nil, nil
	})

	schema := tool.Schema()

	if schema["type"] != "object" {
		t.Errorf("expected type 'object', got %v", schema["type"])
	}

	props, ok := schema["properties"].(map[string]any)
	if !ok {
		t.Fatal("expected properties to be a map")
	}

	queryProp, ok := props["query"].(map[string]any)
	if !ok {
		t.Fatal("expected query property")
	}
	if queryProp["type"] != "string" {
		t.Errorf("expected query type 'string', got %v", queryProp["type"])
	}
	if queryProp["description"] != "The search query" {
		t.Errorf("expected query description 'The search query', got %v", queryProp["description"])
	}

	limitProp, ok := props["limit"].(map[string]any)
	if !ok {
		t.Fatal("expected limit property")
	}
	if limitProp["type"] != "integer" {
		t.Errorf("expected limit type 'integer', got %v", limitProp["type"])
	}

	verboseProp, ok := props["verbose"].(map[string]any)
	if !ok {
		t.Fatal("expected verbose property")
	}
	if verboseProp["type"] != "boolean" {
		t.Errorf("expected verbose type 'boolean', got %v", verboseProp["type"])
	}

	// Only "query" is required (no omitempty).
	req, ok := schema["required"].([]string)
	if !ok {
		t.Fatal("expected required to be a string slice")
	}
	if len(req) != 1 || req[0] != "query" {
		t.Errorf("expected required=['query'], got %v", req)
	}
}

func TestFuncToolExecute(t *testing.T) {
	tool := NewFuncTool("echo", "Echo the input back", func(ctx context.Context, input testToolInput) (any, error) {
		return map[string]any{"echoed": input.Query}, nil
	})

	input := `{"query":"hello","limit":5}`
	result, err := tool.Execute(context.Background(), json.RawMessage(input))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.IsError {
		t.Fatalf("expected no error, got: %s", string(result.Output))
	}

	var output map[string]any
	if err := json.Unmarshal(result.Output, &output); err != nil {
		t.Fatalf("failed to unmarshal output: %v", err)
	}
	if output["echoed"] != "hello" {
		t.Errorf("expected echoed='hello', got %v", output["echoed"])
	}
}

func TestFuncToolExecuteHandlerError(t *testing.T) {
	tool := NewFuncTool("fail", "Always fails", func(ctx context.Context, input testToolInput) (any, error) {
		return nil, &testError{"something went wrong"}
	})

	result, err := tool.Execute(context.Background(), json.RawMessage(`{"query":"test"}`))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.IsError {
		t.Fatal("expected IsError=true")
	}
}

func TestFuncToolExecuteInvalidJSON(t *testing.T) {
	tool := NewFuncTool("noop", "Does nothing", func(ctx context.Context, input testToolInput) (any, error) {
		return "ok", nil
	})

	result, err := tool.Execute(context.Background(), json.RawMessage(`not json`))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.IsError {
		t.Fatal("expected IsError=true for invalid input")
	}
}

func TestFuncToolMetadata(t *testing.T) {
	tool := NewFuncTool("mytool", "My tool description", func(ctx context.Context, input testToolInput) (any, error) {
		return nil, nil
	})

	if tool.Name() != "mytool" {
		t.Errorf("expected name 'mytool', got %v", tool.Name())
	}
	if tool.Description() != "My tool description" {
		t.Errorf("expected description 'My tool description', got %v", tool.Description())
	}
}

type testError struct {
	msg string
}

func (e *testError) Error() string { return e.msg }
