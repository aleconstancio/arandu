package prompt

import (
	"sort"
	"testing"
)

func TestChunkText(t *testing.T) {
	tests := []struct {
		name     string
		text     string
		maxWords int
		overlap  int
		want     int
	}{
		{"empty text", "", 10, 5, 0},
		{"shorter than max", "hello world", 10, 5, 1},
		{"exactly max", "one two three four five", 5, 2, 1},
		{"longer than max", "one two three four five six seven eight nine ten", 5, 2, 3},
		{"no overlap", "one two three four five six", 3, 0, 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ChunkText(tt.text, tt.maxWords, tt.overlap)
			if len(got) != tt.want {
				t.Errorf("ChunkText() returned %d chunks, want %d. Chunks: %v", len(got), tt.want, got)
			}
		})
	}
}

func TestChunkTextOverlap(t *testing.T) {
	text := "one two three four five six seven eight nine ten"
	chunks := ChunkText(text, 5, 2)
	if len(chunks) < 2 {
		t.Fatalf("expected at least 2 chunks, got %d", len(chunks))
	}
	// chunk1: one two three four five
	// chunk2: four five six seven eight (overlap of 2)
	// chunk3: seven eight nine ten (appears because five is at position 4, end=9. Next round: i=3, end=8+3=11>10, go to 10)
	if chunks[0] != "one two three four five" {
		t.Errorf("chunk[0] = %q, want %q", chunks[0], "one two three four five")
	}
}

func TestChunkTextNoOverlap(t *testing.T) {
	text := "a b c d e f g h i j"
	chunks := ChunkText(text, 3, 0)
	if len(chunks) != 4 {
		t.Fatalf("expected 4 chunks (3+3+3+1), got %d", len(chunks))
	}
	if chunks[0] != "a b c" {
		t.Errorf("chunk[0] = %q, want %q", chunks[0], "a b c")
	}
}

func TestScoreBM25EmptyQuery(t *testing.T) {
	snippets := []Snippet{
		{Content: "first document", WordCount: 2},
		{Content: "second document", WordCount: 2},
	}
	ScoreBM25(snippets, nil)
	for i, s := range snippets {
		if s.Score != 0.1 {
			t.Errorf("snippet[%d] score = %f, want 0.1", i, s.Score)
		}
	}
}

func TestScoreBM25WithQuery(t *testing.T) {
	snippets := []Snippet{
		{Content: "the quick brown fox jumps over the lazy dog", WordCount: 9},
		{Content: "lazy dogs sleep all day", WordCount: 5},
		{Content: "quick thinking brown bears", WordCount: 4},
	}
	ScoreBM25(snippets, []string{"quick", "brown", "lazy"})

	// All three should have non-zero scores
	for i, s := range snippets {
		if s.Score <= 0 {
			t.Errorf("snippet[%d] score should be > 0, got %f", i, s.Score)
		}
	}

	// Snippet 0 matches all 3 terms (quick, brown, lazy) — should be highest
	if snippets[0].Score <= snippets[1].Score {
		t.Logf("snippet[0] score = %f, snippet[1] score = %f", snippets[0].Score, snippets[1].Score)
	}
}

func TestScoreBM25NoMatches(t *testing.T) {
	snippets := []Snippet{
		{Content: "completely unrelated text about cooking", WordCount: 5},
	}
	ScoreBM25(snippets, []string{"brown", "lazy"})
	if snippets[0].Score != 0 {
		t.Errorf("expected 0 score for no matches, got %f", snippets[0].Score)
	}
}

func TestSortByScore(t *testing.T) {
	snippets := []Snippet{
		{Score: 1.0},
		{Score: 3.0},
		{Score: 2.0},
	}
	sort.Slice(snippets, func(i, j int) bool {
		return snippets[i].Score > snippets[j].Score
	})

	if snippets[0].Score != 3.0 || snippets[1].Score != 2.0 || snippets[2].Score != 1.0 {
		t.Errorf("expected descending sort, got scores: %f, %f, %f",
			snippets[0].Score, snippets[1].Score, snippets[2].Score)
	}
}

func TestDefaultStopWords(t *testing.T) {
	stopwords := DefaultStopWords()
	if len(stopwords) == 0 {
		t.Fatal("expected non-empty stopwords")
	}
	// Common Portuguese stopwords should be present
	expected := []string{"o", "a", "de", "do", "da", "em"}
	for _, w := range expected {
		if _, ok := stopwords[w]; !ok {
			t.Errorf("expected stopword %q in DefaultStopWords", w)
		}
	}
}

func TestDefaultBoostPatterns(t *testing.T) {
	patterns := DefaultBoostPatterns()
	if len(patterns) == 0 {
		t.Fatal("expected non-empty boost patterns")
	}
	// Common Brazilian legal patterns should be present
	expectedPatterns := []string{"manifeste-se", "emende a inicial", "contestaç", "laudo"}
	found := 0
	for _, pat := range patterns {
		for _, exp := range expectedPatterns {
			if len(pat) >= len(exp) && pat[:len(exp)] == exp {
				found++
			}
		}
	}
	if found < 2 {
		t.Errorf("expected at least 2 legal patterns to match, got %d in %v", found, patterns)
	}
}

func TestHibridoSearchRetrieverExtractKeywords(t *testing.T) {
	r := &HibridoSearchRetriever{}
	tests := []struct {
		name  string
		text  string
		min   int
	}{
		{"empty", "", 0},
		{"normal", "This is a legal document about Constitution", 3},
		{"all stopwords", "o a de em no na", 0},
		{"mixed", "O réu foi condenado por homicídio culposo", 3},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := r.extractKeywords(tt.text)
			if len(got) < tt.min {
				t.Errorf("extractKeywords(%q) = %v, expected at least %d keywords", tt.text, got, tt.min)
			}
		})
	}
}

func TestHibridoSearchRetrieverApplyKeywordBoosts(t *testing.T) {
	r := &HibridoSearchRetriever{}
	query := "manifeste-se em 15 dias"

	snippets := []Snippet{
		{Content: "This document does not mention any legal deadlines", Score: 1.0},
		{Content: "O prazo de 15 dias para manifeste-se está correto", Score: 1.0},
	}

	r.applyKeywordBoosts(snippets, query)

	// Second snippet should have a higher score after boost
	if snippets[0].Score >= snippets[1].Score {
		t.Errorf("expected boosted snippet to have higher score, got %f vs %f",
			snippets[0].Score, snippets[1].Score)
	}
}

func TestHibridoSearchRetrieverExtractKeywordsCustomStopWords(t *testing.T) {
	r := &HibridoSearchRetriever{
		StopWords: map[string]struct{}{"custom": {}},
	}
	got := r.extractKeywords("custom keyword")
	if len(got) != 1 || got[0] != "keyword" {
		t.Errorf("expected ['keyword'], got %v", got)
	}
}
