package prompt

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"math"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/aleconstancio/talos/v2/engine/core/errors"
)

// TextExtractor extracts plain text from file paths (PDF, DOCX, HTML, TXT, etc.).
type TextExtractor interface {
	Extract(filePath string) (string, error)
}

// DefaultChunkWords is the default chunk size for text splitting (words per chunk).
const DefaultChunkWords = 250

// DefaultChunkOverlap is the default overlap between adjacent text chunks.
const DefaultChunkOverlap = 50

// DefaultTokenHeuristic is the estimated tokens-per-word ratio for budget limiting.
const DefaultTokenHeuristic = 1.3

// HibridoSearchRetriever implements hybrid BM25 + keyword snippet search on dossier files.
type HibridoSearchRetriever struct {
	DB        *sql.DB
	Extractor TextExtractor
	Logger    *slog.Logger
	// StopWords are words to exclude from keyword extraction.
	StopWords map[string]struct{}
	// BoostPatterns are patterns that get a relevance boost when found in both query and content.
	BoostPatterns []string
}

// HibridoOption configures a HibridoSearchRetriever.
type HibridoOption func(*HibridoSearchRetriever)

// WithStopWords sets custom stop words for keyword extraction.
func WithStopWords(words map[string]struct{}) HibridoOption {
	return func(r *HibridoSearchRetriever) {
		r.StopWords = words
	}
}

// WithBoostPatterns sets custom boost patterns for relevance scoring.
func WithBoostPatterns(patterns []string) HibridoOption {
	return func(r *HibridoSearchRetriever) {
		r.BoostPatterns = patterns
	}
}

// WithLogger sets a custom logger.
func WithLogger(logger *slog.Logger) HibridoOption {
	return func(r *HibridoSearchRetriever) {
		r.Logger = logger
	}
}

// NewHibridoSearchRetriever creates a retriever with the given database and text extractor.
func NewHibridoSearchRetriever(db *sql.DB, extractor TextExtractor, opts ...HibridoOption) *HibridoSearchRetriever {
	r := &HibridoSearchRetriever{
		DB:        db,
		Extractor: extractor,
		Logger:    slog.Default(),
	}
	for _, opt := range opts {
		opt(r)
	}
	return r
}

// Snippet represents a scored block of text from a dossier file.
type Snippet struct {
	FileID    string
	FileName  string
	Content   string
	Index     int
	Score     float64
	WordCount int
}

// Retrieve performs hybrid BM25 + keyword search on dossier files for the given processo_id.
// It fetches indexed files, extracts text via TextExtractor, chunks content,
// scores snippets using BM25, applies keyword boosts, and returns top items within budget.
// Satisfies the Retriever interface.
func (r *HibridoSearchRetriever) Retrieve(ctx context.Context, params map[string]string, budgetHint int) ([]ContextItem, error) {
	logger := r.Logger

	processoID, ok := params["processo_id"]
	if !ok || processoID == "" {
		return nil, nil // No dossier files to fetch if no process is linked
	}
	organizationID := params["organization_id"]
	pubID := params["publicacao_id"]

	logger.Info("starting hybrid dossier search and snippet extraction",
		"processo_id", processoID,
		"publicacao_id", pubID,
	)

	// 1. Start a transaction to establish current organization context for RLS
	tx, err := r.DB.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return nil, errors.E("HibridoSearchRetriever.Retrieve", "failed to start transaction", err)
	}
	defer tx.Rollback()

	if organizationID != "" {
		_, err = tx.ExecContext(ctx, "SELECT set_config('app.current_organization', $1, true)", organizationID)
		if err != nil {
			return nil, errors.E("HibridoSearchRetriever.Retrieve", "failed to set organization context", err)
		}
	}

	// 2. Get search keywords from the trigger publication's canonical identity
	var queryText string
	if pubID != "" {
		err := tx.QueryRowContext(ctx, `
			SELECT identidade_canonica FROM publicacoes WHERE id = $1 AND organization_id = $2
		`, pubID, organizationID).Scan(&queryText)
		if err != nil {
			logger.Warn("failed to load trigger publication for query terms, using default keywords",
				"error", err,
			)
		}
	}

	// 3. Fetch case files
	rows, err := tx.QueryContext(ctx, `
		SELECT a.id, a.caminho_local
		FROM arquivos_indexados a
		JOIN dossies_processuais d ON a.dossie_id = d.id
		WHERE d.processo_id = $1 AND d.organization_id = $2
	`, processoID, organizationID)
	if err != nil {
		return nil, errors.E("HibridoSearchRetriever.Retrieve", "failed querying arquivos_indexados", err)
	}
	defer rows.Close()

	var snippets []Snippet
	var totalSnippets int

	for rows.Next() {
		var fileID, caminhoLocal string
		if err := rows.Scan(&fileID, &caminhoLocal); err != nil {
			return nil, errors.E("HibridoSearchRetriever.Retrieve", "failed scanning arquivos_indexados", err)
		}

		// 4. Resolve actual local storage path for the file via Artefato table
		var storagePath string
		err := tx.QueryRowContext(ctx, `
			SELECT storage_path FROM artefatos
			WHERE processo_id = $1 AND nome_original = $2 AND organization_id = $3
		`, processoID, filepath.Base(caminhoLocal), organizationID).Scan(&storagePath)

		var fullPath string
		if err == nil && storagePath != "" {
			fullPath = filepath.Join("./data/artifacts", storagePath)
		} else {
			// Fallback: try reading raw caminho_local directly
			fullPath = caminhoLocal
		}

		// 4. Extract text from the raw document
		text, err := r.Extractor.Extract(fullPath)
		if err != nil {
			logger.Warn("failed to extract text from raw case file, skipping content",
				"error", err,
				"file_path", fullPath,
			)
			continue
		}

		// 5. Chunk extracted text into overlapping snippets
		chunks := ChunkText(text, DefaultChunkWords, DefaultChunkOverlap)
		for i, chunk := range chunks {
			snippets = append(snippets, Snippet{
				FileID:    fileID,
				FileName:  filepath.Base(caminhoLocal),
				Content:   chunk,
				Index:     i,
				WordCount: len(strings.Fields(chunk)),
			})
			totalSnippets++
		}
	}

	if len(snippets) == 0 {
		return nil, nil
	}

	// 6. Score snippets using BM25
	queryTerms := r.extractKeywords(queryText)
	ScoreBM25(snippets, queryTerms)

	// 7. Apply a keyword boost to snippets that match critical terms
	r.applyKeywordBoosts(snippets, queryText)

	// 8. Filter, rank, and transform to ContextItems
	// Sort by Score descending
	SortByScore(snippets)

	// Build the context items within token limits
	var items []ContextItem
	tokenSpent := 0

	// Safe limit: read enough items but keep inside budgetHint
	for _, snip := range snippets {
		if snip.Score <= 0 {
			continue // Skip unrelated snippets entirely
		}

		formattedContent := fmt.Sprintf("[%s - Trecho %d]: %s", snip.FileName, snip.Index+1, snip.Content)
		tokens := int(float64(len(strings.Fields(formattedContent))) * DefaultTokenHeuristic)

		if tokenSpent+tokens > budgetHint && budgetHint > 0 {
			break // Budget limit reached
		}

		items = append(items, ContextItem{
			ID:        fmt.Sprintf("%s-ch%d", snip.FileID, snip.Index),
			Content:   formattedContent,
			Relevance: snip.Score,
			TokenCount: tokens,
		})
		tokenSpent += tokens
	}

	logger.Info("successfully assembled relevant snippets using BM25 + keyword boosts",
		"retrieved_snippets", len(items),
		"total_snippets_evaluated", totalSnippets,
		"tokens_allocated", tokenSpent,
	)

	return items, nil
}

// extractKeywords normalizes text and extracts alpha-numeric search keywords.
func (r *HibridoSearchRetriever) extractKeywords(text string) []string {
	cleaned := strings.ToLower(text)
	re := regexp.MustCompile(`[\wÀ-ÿ]+`)
	matches := re.FindAllString(cleaned, -1)

	stopWords := r.StopWords
	if stopWords == nil {
		stopWords = DefaultStopWords()
	}

	var keywords []string
	seen := make(map[string]bool)
	for _, m := range matches {
		if len(m) < 3 {
			continue // Skip short terms
		}
		if _, isStop := stopWords[m]; isStop {
			continue
		}
		if !seen[m] {
			seen[m] = true
			keywords = append(keywords, m)
		}
	}
	return keywords
}

// applyKeywordBoosts gives relevance boosts to snippets containing exact, critical patterns.
func (r *HibridoSearchRetriever) applyKeywordBoosts(snippets []Snippet, query string) {
	cleanedQuery := strings.ToLower(query)

	boostPatterns := r.BoostPatterns
	if boostPatterns == nil {
		boostPatterns = DefaultBoostPatterns()
	}

	for i := range snippets {
		s := &snippets[i]
		contentLower := strings.ToLower(s.Content)

		for _, pat := range boostPatterns {
			// If the pattern is in both the trigger publication AND this snippet, give a major boost
			if strings.Contains(cleanedQuery, pat) && strings.Contains(contentLower, pat) {
				s.Score += 2.5
			}
		}
	}
}

// DefaultStopWords returns the default Portuguese stop words for legal text.
func DefaultStopWords() map[string]struct{} {
	return map[string]struct{}{
		"o": {}, "a": {}, "os": {}, "as": {}, "um": {}, "uma": {}, "de": {}, "do": {}, "da": {}, "dos": {}, "das": {},
		"em": {}, "no": {}, "na": {}, "nos": {}, "nas": {}, "por": {}, "para": {}, "com": {}, "se": {}, "que": {},
		"ao": {}, "aos": {}, "ou": {}, "e": {}, "como": {}, "sob": {}, "sua": {}, "seu": {}, "seus": {}, "suas": {},
	}
}

// DefaultBoostPatterns returns the default boost patterns for Brazilian legal text.
func DefaultBoostPatterns() []string {
	return []string{
		"manifeste-se",
		"especifiquem as provas",
		"emende a inicial",
		"cumprimento de sentença",
		"contestação",
		"laudo",
		"réplica",
		"prazo de 15 dias",
		"prazo de 10 dias",
		"sob pena de",
	}
}

// ChunkText splits text into blocks of maxWords with overlapping words.
func ChunkText(text string, maxWords, overlap int) []string {
	words := strings.Fields(text)
	if len(words) == 0 {
		return nil
	}

	var chunks []string
	for i := 0; i < len(words); i += (maxWords - overlap) {
		end := i + maxWords
		if end > len(words) {
			end = len(words)
		}

		chunk := strings.Join(words[i:end], " ")
		chunks = append(chunks, chunk)

		if end == len(words) {
			break
		}
	}
	return chunks
}

// ScoreBM25 computes BM25 in-memory scores for each snippet against search terms.
func ScoreBM25(snippets []Snippet, query []string) {
	if len(query) == 0 {
		// If query is empty, assign standard flat scores
		for i := range snippets {
			snippets[i].Score = 0.1
		}
		return
	}

	N := float64(len(snippets))
	// 1. Calculate document frequency (DF) for each query term
	df := make(map[string]float64)
	for _, q := range query {
		for _, s := range snippets {
			if strings.Contains(strings.ToLower(s.Content), q) {
				df[q]++
			}
		}
	}

	// 2. Compute Inverse Document Frequency (IDF)
	idf := make(map[string]float64)
	for _, q := range query {
		n_q := df[q]
		idf[q] = math.Log(1.0 + (N-n_q+0.5)/(n_q+0.5))
	}

	// 3. Compute Average Document Length (avgdl)
	var totalLen float64
	for _, s := range snippets {
		totalLen += float64(s.WordCount)
	}
	avgdl := totalLen / N

	// BM25 parameters
	k1 := 1.2
	b := 0.75

	// 4. Score each snippet
	for i := range snippets {
		s := &snippets[i]
		score := 0.0
		words := strings.Fields(strings.ToLower(s.Content))

		// Term frequencies in this snippet
		tf := make(map[string]float64)
		for _, w := range words {
			tf[w]++
		}

		for _, q := range query {
			f := tf[q]
			if f > 0 {
				numerator := f * (k1 + 1.0)
				denominator := f + k1*(1.0-b+b*(float64(s.WordCount)/avgdl))
				score += idf[q] * (numerator / denominator)
			}
		}
		s.Score = score
	}
}

// SortByScore sorts snippets by score descending.
func SortByScore(snippets []Snippet) {
	sort.Slice(snippets, func(i, j int) bool {
		return snippets[i].Score > snippets[j].Score
	})
}
