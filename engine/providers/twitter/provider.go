package twitter

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"

	"github.com/aleconstancio/arandu/v2/engine/providers/socialiface"
)

type Config struct {
	BearerToken string
}

type Provider struct {
	bearerToken string
	client      *http.Client
}

// New creates a new Twitter provider from the given config.
// Returns an error if required fields are missing.
func New(cfg Config) (*Provider, error) {
	if cfg.BearerToken == "" {
		return nil, fmt.Errorf("twitter: bearer token is required")
	}

	p := &Provider{
		bearerToken: cfg.BearerToken,
		client:      &http.Client{},
	}
	socialiface.Register(p)
	return p, nil
}

// FromEnv creates a new Twitter provider from environment variables.
// Returns nil if TWITTER_BEARER_TOKEN is not set.
func FromEnv() *Provider {
	token := os.Getenv("TWITTER_BEARER_TOKEN")
	if token == "" {
		return nil
	}

	p, err := New(Config{
		BearerToken: token,
	})
	if err != nil {
		return nil
	}
	return p
}

func (p *Provider) Name() string { return "twitter" }

type createTweetRequest struct {
	Text string `json:"text"`
}

type createTweetResponse struct {
	Data struct {
		ID   string `json:"id"`
		Text string `json:"text"`
	} `json:"data"`
}

func (p *Provider) Post(ctx context.Context, req socialiface.PostRequest) (*socialiface.PostResponse, error) {
	tweetReq := createTweetRequest{Text: req.Content}
	body, err := json.Marshal(tweetReq)
	if err != nil {
		return nil, fmt.Errorf("twitter: marshal request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://api.twitter.com/2/tweets", bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("twitter: create request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+p.bearerToken)

	resp, err := p.client.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("twitter: request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("twitter: read response: %w", err)
	}

	if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("twitter: API error %d: %s", resp.StatusCode, string(respBody))
	}

	var tweetResp createTweetResponse
	if err := json.Unmarshal(respBody, &tweetResp); err != nil {
		return nil, fmt.Errorf("twitter: unmarshal response: %w", err)
	}

	return &socialiface.PostResponse{
		PostID:     tweetResp.Data.ID,
		ReleaseURL: fmt.Sprintf("https://twitter.com/i/status/%s", tweetResp.Data.ID),
	}, nil
}

func (p *Provider) Reply(ctx context.Context, parentID string, content string) (*socialiface.PostResponse, error) {
	type replyRequest struct {
		Text      string `json:"text"`
		ReplyToID string `json:"reply"`
	}

	tweetReq := replyRequest{Text: content, ReplyToID: parentID}
	body, err := json.Marshal(tweetReq)
	if err != nil {
		return nil, fmt.Errorf("twitter: marshal request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://api.twitter.com/2/tweets", bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("twitter: create request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+p.bearerToken)

	resp, err := p.client.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("twitter: request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("twitter: read response: %w", err)
	}

	if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("twitter: API error %d: %s", resp.StatusCode, string(respBody))
	}

	var tweetResp createTweetResponse
	if err := json.Unmarshal(respBody, &tweetResp); err != nil {
		return nil, fmt.Errorf("twitter: unmarshal response: %w", err)
	}

	return &socialiface.PostResponse{
		PostID:     tweetResp.Data.ID,
		ReleaseURL: fmt.Sprintf("https://twitter.com/i/status/%s", tweetResp.Data.ID),
	}, nil
}

func (p *Provider) SearchMentions(ctx context.Context, query string) ([]socialiface.Mention, error) {
	return nil, fmt.Errorf("twitter: mention search not implemented")
}
