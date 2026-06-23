package llmutil

import (
	"testing"
)

func TestCleanLLMJSON(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "trailing comma",
			input:    `{"key": "value",}`,
			expected: `{"key": "value"}`,
		},
		{
			name:     "markdown code block",
			input:    "```json\n{\"key\": \"value\"}\n```",
			expected: `{"key": "value"}`,
		},
		{
			name:     "nested objects",
			input:    `{"a": {"b": 1,},}`,
			expected: `{"a": {"b": 1}}`,
		},
		{
			name:     "clean json",
			input:    `{"key": "value"}`,
			expected: `{"key": "value"}`,
		},
		{
			name:     "trailing comma in array",
			input:    `{"items": [1, 2, 3,]}`,
			expected: `{"items": [1, 2, 3]}`,
		},
		{
			name:     "json with extra text",
			input:    "Here is the JSON: {\"key\": \"value\"} hope that helps",
			expected: `{"key": "value"}`,
		},
		{
			name:     "json array",
			input:    `[1, 2, 3]`,
			expected: `[1, 2, 3]`,
		},
		{
			name:     "empty object",
			input:    `{}`,
			expected: `{}`,
		},
		{
			name:     "empty array",
			input:    `[]`,
			expected: `[]`,
		},
		{
			name:     "whitespace only",
			input:    "   \n\t  ",
			expected: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := CleanLLMJSON(tt.input)
			if result != tt.expected {
				t.Errorf("expected %q, got %q", tt.expected, result)
			}
		})
	}
}

func TestParseJSON(t *testing.T) {
	type TestStruct struct {
		Key   string `json:"key"`
		Value int    `json:"value"`
	}

	tests := []struct {
		name    string
		input   string
		want    TestStruct
		wantErr bool
	}{
		{
			name:  "valid json",
			input: `{"key": "test", "value": 42}`,
			want:  TestStruct{Key: "test", Value: 42},
		},
		{
			name:  "json with trailing comma",
			input: `{"key": "test", "value": 42,}`,
			want:  TestStruct{Key: "test", Value: 42},
		},
		{
			name:  "json in markdown",
			input: "```json\n{\"key\": \"test\", \"value\": 42}\n```",
			want:  TestStruct{Key: "test", Value: 42},
		},
		{
			name:    "invalid json",
			input:   `{"key": "test", "value": 42`,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got TestStruct
			err := ParseJSON(tt.input, &got)
			if (err != nil) != tt.wantErr {
				t.Errorf("ParseJSON() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && got != tt.want {
				t.Errorf("ParseJSON() = %v, want %v", got, tt.want)
			}
		})
	}
}