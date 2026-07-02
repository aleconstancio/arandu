package jsonutil

import (
	"encoding/json"
	"testing"
)

func TestMarshalOrError(t *testing.T) {
	tests := []struct {
		name    string
		input   any
		wantErr bool
	}{
		{
			name:    "string",
			input:   "hello",
			wantErr: false,
		},
		{
			name:    "number",
			input:   42,
			wantErr: false,
		},
		{
			name:    "boolean",
			input:   true,
			wantErr: false,
		},
		{
			name:    "nil",
			input:   nil,
			wantErr: false,
		},
		{
			name:    "slice",
			input:   []int{1, 2, 3},
			wantErr: false,
		},
		{
			name:    "map",
			input:   map[string]int{"a": 1},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := MarshalOrError(tt.input)

			// Verify it's valid JSON
			var v any
			if err := json.Unmarshal(result, &v); err != nil {
				t.Errorf("MarshalOrError() returned invalid JSON: %v", err)
			}
		})
	}
}

func TestMarshalOrError_Unmarshalable(t *testing.T) {
	// Channel cannot be marshaled to JSON
	ch := make(chan int)
	result := MarshalOrError(ch)

	// Should return an error message, not panic
	var s string
	if err := json.Unmarshal(result, &s); err != nil {
		t.Errorf("Expected error message string, got invalid JSON: %v", err)
	}
	if s == "" {
		t.Error("Expected non-empty error message")
	}
}

func TestMarshalOrError_Struct(t *testing.T) {
	type TestStruct struct {
		Name  string `json:"name"`
		Value int    `json:"value"`
	}

	input := TestStruct{Name: "test", Value: 42}
	result := MarshalOrError(input)

	var output TestStruct
	if err := json.Unmarshal(result, &output); err != nil {
		t.Fatalf("Failed to unmarshal result: %v", err)
	}

	if output.Name != "test" || output.Value != 42 {
		t.Errorf("Got %+v, want {Name:test Value:42}", output)
	}
}
