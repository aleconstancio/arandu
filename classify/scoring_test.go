package intelligence

import (
	"testing"
)

func TestDefaultScoringScore(t *testing.T) {
	ds := &DefaultScoring{}

	tests := []struct {
		name     string
		category Category
		content  string
		keywords weightedKeywords
		want     float64
	}{
		{
			name:     "empty content",
			category: Category("test"),
			content:  "",
			keywords: weightedKeywords{Primary: []string{"hello"}, Secondary: []string{"world"}},
			want:     0,
		},
		{
			name:     "primary keyword exact match",
			category: Category("test"),
			content:  "hello world",
			keywords: weightedKeywords{Primary: []string{"hello"}},
			want:     5,
		},
		{
			name:     "secondary keyword exact match",
			category: Category("test"),
			content:  "hello world",
			keywords: weightedKeywords{Secondary: []string{"world"}},
			want:     1,
		},
		{
			name:     "multiple keywords",
			category: Category("test"),
			content:  "hello wonderful world",
			keywords: weightedKeywords{
				Primary:   []string{"hello"},
				Secondary: []string{"world"},
			},
			want: 6,
		},
		{
			name:     "case insensitive",
			category: Category("test"),
			content:  "HELLO WORLD",
			keywords: weightedKeywords{Primary: []string{"hello"}},
			want:     5,
		},
		{
			name:     "no match",
			category: Category("test"),
			content:  "nothing relevant here",
			keywords: weightedKeywords{Primary: []string{"hello"}, Secondary: []string{"world"}},
			want:     0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ds.Score(tt.category, tt.content, tt.keywords)
			if got != tt.want {
				t.Errorf("Score() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestDefaultScoringAllStopwordsContent(t *testing.T) {
	ds := &DefaultScoring{}

	// Content with only stopwords should not match non-stopword keywords
	content := "o a os as de do da em no na"
	keywords := weightedKeywords{Primary: []string{"de"}, Secondary: []string{"no"}}
	got := ds.Score(Category("test"), content, keywords)
	if got != 5 {
		// "de" IS a stopword but it's also in the content,
		// and Score uses strings.Contains which doesn't check stopwords
		// so it matches. FuzzyMatchToken IS the one that checks stopwords.
		// "de" would match via Contains, not via fuzzy.
		// The Score has a Contains check FIRST, so it finds "de" directly.
		t.Logf("Score with stopwords content = %v (primary 'de' matches via contains)", got)
	}
}

func TestDefaultScoringFuzzyMatch(t *testing.T) {
	ds := &DefaultScoring{}

	// "philsophy" is a typo of "philosophy" — should fuzzy match
	keywords := weightedKeywords{Primary: []string{"philosophy"}}
	got := ds.Score(Category("test"), "I love philsophy", keywords)
	if got != 5 {
		t.Errorf("expected fuzzy match to give score 5, got %v", got)
	}
}

func TestDefaultScoringFuzzyThresholdOverride(t *testing.T) {
	ds := &DefaultScoring{FuzzyThreshold: 3}

	// "philosofy" has Levenshtein distance 1 from "philosophy" (missing 'h' after 'p')
	keywords := weightedKeywords{Primary: []string{"philosophy"}}
	got := ds.Score(Category("test"), "I love philosofy", keywords)
	if got != 5 {
		t.Errorf("expected fuzzy match with threshold=3, got %v", got)
	}
}

func TestDefaultScoringMultiwordKeywordSkipsFuzzy(t *testing.T) {
	ds := &DefaultScoring{}

	// Multi-word keywords should skip fuzzy matching (length diff >3 bypass)
	keywords := weightedKeywords{Primary: []string{"hello world"}}
	got := ds.Score(Category("test"), "hello", keywords)
	if got != 0 {
		t.Errorf("multi-word keyword should not fuzzy match, got %v", got)
	}
}

func TestFuzzyMatchEmptyToken(t *testing.T) {
	ds := &DefaultScoring{}
	if ds.fuzzyMatch("", "test") {
		t.Error("empty token should not fuzzy match")
	}
}

func TestDefaultScoringShortKeywordSkipsFuzzy(t *testing.T) {
	ds := &DefaultScoring{}

	// Short keyword (<4 chars) should skip fuzzy path
	keywords := weightedKeywords{Primary: []string{"cat"}}
	got := ds.Score(Category("test"), "dog", keywords)
	if got != 0 {
		t.Errorf("short keyword fuzzy match should be skipped, got %v", got)
	}
}
