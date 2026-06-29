package shared

import (
	"testing"
)

func TestCleanLLMJSON(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "plain json object",
			input: `{"key": "value"}`,
			want:  `{"key": "value"}`,
		},
		{
			name:  "plain json array",
			input: `[1, 2, 3]`,
			want:  `[1, 2, 3]`,
		},
		{
			name:  "markdown wrapped json",
			input: "```json\n{\"key\": \"value\"}\n```",
			want:  `{"key": "value"}`,
		},
		{
			name:  "markdown wrapped without lang",
			input: "```\n{\"key\": \"value\"}\n```",
			want:  `{"key": "value"}`,
		},
		{
			name:  "trailing comma in object",
			input: `{"key": "value",}`,
			want:  `{"key": "value"}`,
		},
		{
			name:  "trailing comma in array",
			input: `[1, 2, 3,]`,
			want:  `[1, 2, 3]`,
		},
		{
			name:  "json in conversational text",
			input: `Here is the analysis: {"act_type": "Réplica", "confidence": 0.9} hope this helps!`,
			want:  `{"act_type": "Réplica", "confidence": 0.9}`,
		},
		{
			name:  "json with leading text and markdown",
			input: "The result is:\n```json\n{\"result\": true}\n```\nLet me know if you need more.",
			want:  `{"result": true}`,
		},
		{
			name:  "whitespace padding",
			input: "  \n  {\"key\": \"value\"}  \n  ",
			want:  `{"key": "value"}`,
		},
		{
			name:  "nested objects with trailing commas",
			input: `{"outer": {"inner": "value",},}`,
			want:  `{"outer": {"inner": "value"}}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := CleanLLMJSON(tt.input)
			if got != tt.want {
				t.Errorf("CleanLLMJSON() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestParseLLMJSON(t *testing.T) {
	type TestStruct struct {
		ActType    string  `json:"act_type"`
		Confidence float64 `json:"confidence"`
		Evidence   string  `json:"evidence"`
	}

	tests := []struct {
		name    string
		input   string
		want    TestStruct
		wantErr bool
	}{
		{
			name:  "clean json",
			input: `{"act_type": "Réplica", "confidence": 0.9, "evidence": "test"}`,
			want:  TestStruct{ActType: "Réplica", Confidence: 0.9, Evidence: "test"},
		},
		{
			name:  "markdown wrapped",
			input: "```json\n{\"act_type\": \"Réplica\", \"confidence\": 0.9, \"evidence\": \"test\"}\n```",
			want:  TestStruct{ActType: "Réplica", Confidence: 0.9, Evidence: "test"},
		},
		{
			name:  "json in text",
			input: `Analysis result: {"act_type": "Réplica", "confidence": 0.9, "evidence": "test"} End of analysis.`,
			want:  TestStruct{ActType: "Réplica", Confidence: 0.9, Evidence: "test"},
		},
		{
			name:    "invalid json",
			input:   `not json at all`,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got TestStruct
			err := ParseLLMJSON(tt.input, &got)
			if (err != nil) != tt.wantErr {
				t.Errorf("ParseLLMJSON() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && got != tt.want {
				t.Errorf("ParseLLMJSON() = %+v, want %+v", got, tt.want)
			}
		})
	}
}

func FuzzCleanLLMJSON(f *testing.F) {
	f.Add(`{"key": "value",}`)
	f.Add("```json\n{\"key\": \"value\"}\n```")
	f.Add(`[1, 2, 3,]`)
	f.Add("")
	f.Add(`{}`)

	f.Fuzz(func(t *testing.T, input string) {
		result := CleanLLMJSON(input)

		result2 := CleanLLMJSON(result)
		if result != result2 {
			t.Errorf("CleanLLMJSON should be idempotent: first=%q second=%q", result, result2)
		}
	})
}
