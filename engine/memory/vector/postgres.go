package vector

import (
	"context"
	"database/sql"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"math"
	"sort"
)

// PostgresProvider is a PostgreSQL-backed vector store using pgvector.
type PostgresProvider struct {
	db *sql.DB
}

// NewPostgresProvider creates a pgvector-backed vector provider.
// The caller must ensure the vector_documents table exists (see CreateTables).
func NewPostgresProvider(db *sql.DB) *PostgresProvider {
	return &PostgresProvider{db: db}
}

// CreateTables creates the required tables if they don't exist.
// Requires the pgvector extension: CREATE EXTENSION IF NOT EXISTS vector;
func (p *PostgresProvider) CreateTables(ctx context.Context) error {
	_, err := p.db.ExecContext(ctx, `
		CREATE EXTENSION IF NOT EXISTS vector;

		CREATE TABLE IF NOT EXISTS vector_documents (
			id          TEXT PRIMARY KEY,
			content     TEXT NOT NULL,
			embedding   vector(384),
			metadata    JSONB DEFAULT '{}',
			created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);

		CREATE INDEX IF NOT EXISTS idx_vector_documents_embedding
			ON vector_documents USING ivfflat (embedding vector_cosine_ops)
			WITH (lists = 100);
	`)
	return err
}

func (p *PostgresProvider) Store(ctx context.Context, docs []VectorDocument) error {
	for _, doc := range docs {
		embeddingBytes := floatsToBytes(doc.Embedding)
		_, err := p.db.ExecContext(ctx,
			`INSERT INTO vector_documents (id, content, embedding, metadata)
			 VALUES ($1, $2, $3, $4)
			 ON CONFLICT (id) DO UPDATE SET content = $2, embedding = $3, metadata = $4`,
			doc.ID, doc.Content, embeddingBytes, marshalMetadata(doc.Metadata),
		)
		if err != nil {
			return fmt.Errorf("store document %s: %w", doc.ID, err)
		}
	}
	return nil
}

func (p *PostgresProvider) Search(ctx context.Context, query string, opts SearchOptions) ([]VectorResult, error) {
	topK := opts.TopK
	if topK <= 0 {
		topK = 10
	}

	// For keyword-based search when no embedding is available
	rows, err := p.db.QueryContext(ctx,
		`SELECT id, content, metadata,
		        similarity(content, $1) AS score
		 FROM vector_documents
		 WHERE content ILIKE '%' || $1 || '%'
		 ORDER BY score DESC
		 LIMIT $2`,
		query, topK,
	)
	if err != nil {
		return nil, fmt.Errorf("vector search: %w", err)
	}
	defer rows.Close()

	var results []VectorResult
	for rows.Next() {
		var doc VectorDocument
		var score float64
		var metadataJSON string
		if err := rows.Scan(&doc.ID, &doc.Content, &metadataJSON, &score); err != nil {
			return nil, fmt.Errorf("scan vector result: %w", err)
		}
		doc.Metadata = unmarshalMetadata(metadataJSON)
		results = append(results, VectorResult{
			Document: doc,
			Score:    float32(score),
		})
	}
	return results, rows.Err()
}

// SearchByEmbedding performs a cosine similarity search using an embedding vector.
func (p *PostgresProvider) SearchByEmbedding(ctx context.Context, embedding []float32, opts SearchOptions) ([]VectorResult, error) {
	topK := opts.TopK
	if topK <= 0 {
		topK = 10
	}

	embeddingBytes := floatsToBytes(embedding)
	rows, err := p.db.QueryContext(ctx,
		`SELECT id, content, metadata,
		        1 - (embedding <=> $1) AS score
		 FROM vector_documents
		 ORDER BY embedding <=> $1
		 LIMIT $2`,
		embeddingBytes, topK,
	)
	if err != nil {
		return nil, fmt.Errorf("vector search by embedding: %w", err)
	}
	defer rows.Close()

	var results []VectorResult
	for rows.Next() {
		var doc VectorDocument
		var score float64
		var metadataJSON string
		if err := rows.Scan(&doc.ID, &doc.Content, &metadataJSON, &score); err != nil {
			return nil, fmt.Errorf("scan vector result: %w", err)
		}
		doc.Metadata = unmarshalMetadata(metadataJSON)
		results = append(results, VectorResult{
			Document: doc,
			Score:    float32(score),
		})
	}
	return results, rows.Err()
}

func (p *PostgresProvider) Delete(ctx context.Context, ids []string) error {
	for _, id := range ids {
		_, err := p.db.ExecContext(ctx, `DELETE FROM vector_documents WHERE id = $1`, id)
		if err != nil {
			return fmt.Errorf("delete document %s: %w", id, err)
		}
	}
	return nil
}

func floatsToBytes(fs []float32) []byte {
	buf := make([]byte, 4*len(fs))
	for i, f := range fs {
		binary.LittleEndian.PutUint32(buf[i*4:], math.Float32bits(f))
	}
	return buf
}

func marshalMetadata(m map[string]any) string {
	if m == nil {
		return "{}"
	}
	b, _ := json.Marshal(m)
	return string(b)
}

func unmarshalMetadata(s string) map[string]any {
	if s == "" || s == "{}" {
		return nil
	}
	var m map[string]any
	_ = json.Unmarshal([]byte(s), &m)
	return m
}

// sortResults sorts results by score descending (used internally).
func sortResults(results []VectorResult) {
	sort.Slice(results, func(i, j int) bool {
		return results[i].Score > results[j].Score
	})
}
