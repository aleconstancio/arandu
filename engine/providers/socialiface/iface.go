// Package socialiface provides platform-agnostic interfaces for social media interactions.
// It defines the Provider interface, request/response types, and a provider registry
// for dynamically selecting social media backends.
package socialiface

import "context"

// PostRequest represents a request to create a new post on a social media platform.
type PostRequest struct {
	Content   string   `json:"content"`
	MediaURLs []string `json:"media_urls,omitempty"`
	ReplyTo   string   `json:"reply_to,omitempty"`
}

// PostResponse represents the result of creating a post on a social media platform.
type PostResponse struct {
	PostID     string `json:"post_id"`
	ReleaseURL string `json:"release_url,omitempty"`
}

// Mention represents a mention or reference to the bot/account on a social media platform.
type Mention struct {
	ID        string `json:"id"`
	Author    string `json:"author"`
	Content   string `json:"content"`
	URL       string `json:"url,omitempty"`
	CreatedAt string `json:"created_at,omitempty"`
}

// Provider defines the interface for social media platform interactions.
type Provider interface {
	Name() string
	Post(ctx context.Context, req PostRequest) (*PostResponse, error)
	Reply(ctx context.Context, parentID string, content string) (*PostResponse, error)
	SearchMentions(ctx context.Context, query string) ([]Mention, error)
}
