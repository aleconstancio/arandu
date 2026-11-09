package walkthrough

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"strconv"
	"strings"
	"sync"
)

// Cache stores built walkthroughs by deterministic cache key. Get returns a
// copy that callers may mutate; Put stores a copy. Implementations may be
// shared across goroutines.
type Cache interface {
	Get(ctx context.Context, key string) (*Walkthrough, bool)
	Put(ctx context.Context, key string, walkthrough *Walkthrough)
}

// MemoryCache is an in-process Cache. It keeps every entry until the process
// exits.
type MemoryCache struct {
	mu      sync.RWMutex
	entries map[string]*Walkthrough
}

// NewMemoryCache creates an empty cache.
func NewMemoryCache() *MemoryCache {
	return &MemoryCache{entries: make(map[string]*Walkthrough)}
}

// Get implements Cache.
func (c *MemoryCache) Get(_ context.Context, key string) (*Walkthrough, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	walkthrough, ok := c.entries[key]
	if !ok {
		return nil, false
	}
	return cloneWalkthrough(walkthrough), true
}

// Put implements Cache.
func (c *MemoryCache) Put(_ context.Context, key string, walkthrough *Walkthrough) {
	if walkthrough == nil {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.entries == nil {
		c.entries = make(map[string]*Walkthrough)
	}
	c.entries[key] = cloneWalkthrough(walkthrough)
}

var _ Cache = (*MemoryCache)(nil)

// CacheKey returns the deterministic cache key for a request. The key covers
// the from hash, to hash, prompt pack ID and version, model and language. It
// deliberately excludes diff content: revision hashes identify content, so a
// request with the same hashes and metadata hits the same entry.
func CacheKey(req *Request) (string, error) {
	if err := req.Validate(); err != nil {
		return "", err
	}
	return cacheKey(req), nil
}

func cacheKey(req *Request) string {
	parts := []string{
		req.From.Hash,
		req.To.Hash,
		req.Prompt.ID,
		req.Prompt.Version,
		req.Model,
		req.Language,
	}

	var builder strings.Builder
	for _, part := range parts {
		builder.WriteString(strconv.Itoa(len(part)))
		builder.WriteByte(':')
		builder.WriteString(part)
		builder.WriteByte('\n')
	}
	sum := sha256.Sum256([]byte(builder.String()))
	return hex.EncodeToString(sum[:])
}
