package llmiface

import (
	"testing"
	"encoding/json"
)

func TestMessageRoles(t *testing.T) {
	tests := []struct {
		msg  Message
		want string
	}{
		{Message{Role: "system"}, "system"},
		{Message{Role: "user"}, "user"},
		{Message{Role: "assistant"}, "assistant"},
		{Message{Role: "tool"}, "tool"},
	}
	for _, tt := range tests {
		if tt.msg.Role != tt.want {
			t.Errorf("Message{Role: %q}: got %q, want %q", tt.want, tt.msg.Role, tt.want)
		}
	}
}

func TestToolCallJSON(t *testing.T) {
	tc := ToolCall{
		ID:   "call_123",
		Type: "function",
		Function: FunctionCall{
			Name:      "test_tool",
			Arguments: `{"key": "value"}`,
		},
	}
	data, err := json.Marshal(tc)
	if err != nil {
		t.Fatalf("json.Marshal(ToolCall): %v", err)
	}
	var decoded ToolCall
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("json.Unmarshal(ToolCall): %v", err)
	}
	if decoded.ID != tc.ID {
		t.Errorf("ID: got %q, want %q", decoded.ID, tc.ID)
	}
	if decoded.Function.Name != tc.Function.Name {
		t.Errorf("Function.Name: got %q, want %q", decoded.Function.Name, tc.Function.Name)
	}
}
