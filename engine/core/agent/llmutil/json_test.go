package llmutil

import (
	"encoding/json"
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

func FuzzCleanLLMJSON(f *testing.F) {
	f.Add(`{"key": "value",}`)
	f.Add("```json\n{\"key\": \"value\"}\n```")
	f.Add(`{"a": {"b": 1,},}`)
	f.Add("Here is the JSON: {\"key\": \"value\"} hope that helps")
	f.Add(`[1, 2, 3,]`)
	f.Add("")
	f.Add(`{}`)
	f.Add(`[]`)

	f.Fuzz(func(t *testing.T, input string) {
		result := CleanLLMJSON(input)

		if len(result) > 0 {
			if result[0] != '{' && result[0] != '[' {
				t.Errorf("CleanLLMJSON output should start with '{' or '[' for non-empty result, got %q", result[:min(len(result), 20)])
			}
		}

		result2 := CleanLLMJSON(result)
		if result != result2 {
			t.Errorf("CleanLLMJSON should be idempotent: first=%q second=%q", result, result2)
		}
	})
}

func FuzzParseJSON(f *testing.F) {
	f.Add(`{"key": "value", "count": 42}`)
	f.Add("```json\n{\"key\": \"value\"}\n```")
	f.Add(`not json at all`)
	f.Add(`{"key": "test", "value": 42,}`)

	type Target struct {
		Key   string `json:"key"`
		Value int    `json:"value"`
	}

	f.Fuzz(func(t *testing.T, input string) {
		var got Target
		err := ParseJSON(input, &got)

		if err != nil {
			return
		}

		roundTrip, err := json.Marshal(got)
		if err != nil {
			t.Fatalf("ParseJSON succeeded but result can't be marshaled: %v", err)
		}

		var got2 Target
		if err := json.Unmarshal(roundTrip, &got2); err != nil {
			t.Fatalf("round-trip unmarshal failed: %v", err)
		}

		if got.Key != got2.Key || got.Value != got2.Value {
			t.Errorf("round-trip mismatch: %v != %v", got, got2)
		}
	})
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
