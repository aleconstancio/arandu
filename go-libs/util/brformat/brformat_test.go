package brformat

import (
	"testing"
)

func TestExtractCNJ(t *testing.T) {
	tests := []struct {
		name string
		text string
		want string
	}{
		{"valid CNJ", "Processo 0001234-56.2024.8.26.0100", "0001234-56.2024.8.26.0100"},
		{"CNJ in text", "O processo 0001234-56.2024.8.26.0100 está em andamento", "0001234-56.2024.8.26.0100"},
		{"no CNJ found", "no numbers here", ""},
		{"empty string", "", ""},
		{"invalid format", "1234567", ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ExtractCNJ(tt.text); got != tt.want {
				t.Errorf("ExtractCNJ(%q) = %q, want %q", tt.text, got, tt.want)
			}
		})
	}
}

func TestCNJRegex(t *testing.T) {
	valid := "0001234-56.2024.8.26.0100"
	if !CNJRegex.MatchString(valid) {
		t.Errorf("CNJRegex should match %q", valid)
	}

	invalid := "1234-56-2024"
	if CNJRegex.MatchString(invalid) {
		t.Errorf("CNJRegex should not match %q", invalid)
	}
}

func TestDaysOfWeek(t *testing.T) {
	expected := map[string]string{
		"Monday": "segunda-feira", "Tuesday": "terça-feira",
		"Wednesday": "quarta-feira", "Thursday": "quinta-feira",
		"Friday": "sexta-feira", "Saturday": "sábado", "Sunday": "domingo",
	}
	for key, want := range expected {
		if got := DaysOfWeek[key]; got != want {
			t.Errorf("DaysOfWeek[%q] = %q, want %q", key, got, want)
		}
	}
}

func TestMonths(t *testing.T) {
	if len(Months) != 12 {
		t.Errorf("Months has %d entries, want 12", len(Months))
	}
	if Months["January"] != "janeiro" {
		t.Errorf("Months[January] = %q, want %q", Months["January"], "janeiro")
	}
}

func TestDateFormats(t *testing.T) {
	if DateShort == "" {
		t.Error("DateShort is empty")
	}
	if DateLong == "" {
		t.Error("DateLong is empty")
	}
	if DateTime == "" {
		t.Error("DateTime is empty")
	}
	if DateISO == "" {
		t.Error("DateISO is empty")
	}
}
