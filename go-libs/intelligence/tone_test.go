package intelligence

import (
	"testing"
)

func TestAnalyzeToneZeroIntensity(t *testing.T) {
	tone := AnalyzeTone("hello world", "hello world")
	if tone.Intensity != 0 {
		t.Errorf("expected 0 intensity for lowercase, got %f", tone.Intensity)
	}
}

func TestAnalyzeToneHighCaps(t *testing.T) {
	tone := AnalyzeTone("hello world", "HELLO WORLD")
	if tone.Intensity <= 0 {
		t.Error("expected positive intensity for all-caps text")
	}
}

func TestAnalyzeToneShoutingBonus(t *testing.T) {
	tone := AnalyzeTone("wow!! really??", "wow!! really??")
	if tone.Intensity < 0.3 {
		t.Errorf("expected intensity >= 0.3 for text with !! and ??, got %f", tone.Intensity)
	}
}

func TestAnalyzeToneShortText(t *testing.T) {
	tone := AnalyzeTone("hi", "HI")
	if tone.Intensity != 0 {
		t.Errorf("expected 0 intensity for short text (<5), got %f", tone.Intensity)
	}
}

func TestAnalyzeToneEuphoria(t *testing.T) {
	tone := AnalyzeTone("kkkk isso foi brabo demais", "kkkk isso foi brabo demais")
	if tone.Euphoria <= 0 {
		t.Errorf("expected positive euphoria for laugh/hype words, got %f", tone.Euphoria)
	}
}

func TestAnalyzeToneEuphoriaCapsAtOne(t *testing.T) {
	tone := AnalyzeTone("kkk hahaha rsrs lol lmao lmfao foda brabo hype boa uhul", "kkk hahaha rsrs lol lmao lmfao foda brabo hype boa uhul")
	if tone.Euphoria > 1.0 {
		t.Errorf("expected euphoria capped at 1.0, got %f", tone.Euphoria)
	}
}

func TestAnalyzeToneConflict(t *testing.T) {
	tone := AnalyzeTone("isso é mentira, seu burro", "isso é mentira, seu burro")
	if tone.Conflict <= 0 {
		t.Errorf("expected positive conflict for negative triggers, got %f", tone.Conflict)
	}
}

func TestAnalyzeToneConflictNeutral(t *testing.T) {
	tone := AnalyzeTone("que legal, obrigado", "que legal, obrigado")
	if tone.Conflict > 0 {
		t.Errorf("expected 0 conflict for positive content, got %f", tone.Conflict)
	}
}

func TestAnalyzeToneHypeNotConflict(t *testing.T) {
	// High intensity + high euphoria = hype, not conflict
	tone := AnalyzeTone("isso foi incrivel kkkk brabo", "ISSO FOI INCRIVEL KKKK BRABO")
	if tone.Conflict > 0.4 {
		t.Errorf("expected low conflict for high-energy hype, got %f", tone.Conflict)
	}
}

func TestAnalyzeToneEmptyString(t *testing.T) {
	tone := AnalyzeTone("", "")
	if tone.Intensity != 0 || tone.Euphoria != 0 || tone.Conflict != 0 {
		t.Errorf("expected zero profile for empty string, got %+v", tone)
	}
}

func TestAnalyzeToneMixedSignals(t *testing.T) {
	tone := AnalyzeTone("vc é um idiota, mas kkk", "vc é um idiota, mas kkk")
	// Has conflict triggers + laughter
	if tone.Conflict <= 0 {
		t.Error("expected some conflict for mixed content containing negative words")
	}
}

func TestHasShouting(t *testing.T) {
	tests := []struct {
		name     string
		lower    string
		original string
		want     bool
	}{
		{"shouting insult", "vai tomar no cu", "VAI TOMAR NO CU", true},
		{"calm normal", "tudo bem", "tudo bem", false},
		{"short text", "no", "NO", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := HasShouting(tt.lower, tt.original); got != tt.want {
				t.Errorf("HasShouting(%q, %q) = %v, want %v", tt.lower, tt.original, got, tt.want)
			}
		})
	}
}

func TestIntensityScoreCapsAtOne(t *testing.T) {
	tone := AnalyzeTone("AAAA BBBB CCCC", "AAAA BBBB CCCC")
	if tone.Intensity > 1.0 {
		t.Errorf("expected intensity capped at 1.0, got %f", tone.Intensity)
	}
}

func TestEuphoriaNoMatch(t *testing.T) {
	tone := AnalyzeTone("hoje esta um dia normal e calmo", "hoje esta um dia normal e calmo")
	if tone.Euphoria != 0 {
		t.Errorf("expected 0 euphoria for neutral text, got %f", tone.Euphoria)
	}
}
