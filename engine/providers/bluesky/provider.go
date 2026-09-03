package bluesky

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
	ServiceURL string
	DID        string
	Handle     string
	Password   string
}

type Provider struct {
	serviceURL string
	did        string
	handle     string
	password   string
	client     *http.Client
}

type createRecordRequest struct {
	Type     string         `json:"$type"`
	Repo     string         `json:"repo"`
	Collection string       `json:"collection"`
	Record   map[string]any `json:"record"`
}

type createRecordResponse struct {
	URI   string `json:"uri"`
	CID   string `json:"cid"`
}

type createSessionRequest struct {
	Identifier string `json:"identifier"`
	Password   string `json:"password"`
}

type createSessionResponse struct {
	AccessJWT  string `json:"accessJwt"`
	RefreshJWT string `json:"refreshJwt"`
	DID        string `json:"did"`
}

// New creates a new Bluesky provider from the given config.
// Returns an error if required fields are missing.
func New(cfg Config) (*Provider, error) {
	if cfg.ServiceURL == "" {
		return nil, fmt.Errorf("bluesky: service URL is required")
	}
	if cfg.DID == "" {
		return nil, fmt.Errorf("bluesky: DID is required")
	}
	if cfg.Handle == "" {
		return nil, fmt.Errorf("bluesky: handle is required")
	}
	if cfg.Password == "" {
		return nil, fmt.Errorf("bluesky: password is required")
	}

	p := &Provider{
		serviceURL: cfg.ServiceURL,
		did:        cfg.DID,
		handle:     cfg.Handle,
		password:   cfg.Password,
		client:     &http.Client{},
	}
	socialiface.Register(p)
	return p, nil
}

// FromEnv creates a new Bluesky provider from environment variables.
// Returns nil if any required env var is not set.
func FromEnv() *Provider {
	serviceURL := os.Getenv("BLUESKY_SERVICE_URL")
	did := os.Getenv("BLUESKY_DID")
	handle := os.Getenv("BLUESKY_HANDLE")
	password := os.Getenv("BLUESKY_PASSWORD")

	if serviceURL == "" || did == "" || handle == "" || password == "" {
		return nil
	}

	p, err := New(Config{
		ServiceURL: serviceURL,
		DID:        did,
		Handle:     handle,
		Password:   password,
	})
	if err != nil {
		return nil
	}
	return p
}

func (p *Provider) Name() string { return "bluesky" }

func (p *Provider) Post(ctx context.Context, req socialiface.PostRequest) (*socialiface.PostResponse, error) {
	accessJWT, err := p.authenticate(ctx)
	if err != nil {
		return nil, fmt.Errorf("bluesky: authenticate: %w", err)
	}

	record := map[string]any{
		"$type":     "app.bsky.feed.post",
		"text":      req.Content,
		"createdAt": "2024-01-01T00:00:00.000Z",
	}

	postReq := createRecordRequest{
		Type:       "com.atproto.repo.createRecord",
		Repo:       p.did,
		Collection: "app.bsky.feed.post",
		Record:     record,
	}

	body, err := json.Marshal(postReq)
	if err != nil {
		return nil, fmt.Errorf("bluesky: marshal request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, p.serviceURL+"/xrpc/com.atproto.repo.createRecord", bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("bluesky: create request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+accessJWT)

	resp, err := p.client.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("bluesky: request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("bluesky: read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("bluesky: API error %d: %s", resp.StatusCode, string(respBody))
	}

	var createResp createRecordResponse
	if err := json.Unmarshal(respBody, &createResp); err != nil {
		return nil, fmt.Errorf("bluesky: unmarshal response: %w", err)
	}

	return &socialiface.PostResponse{
		PostID:     createResp.URI,
		ReleaseURL: fmt.Sprintf("https://bsky.app/profile/%s/post/%s", p.handle, createResp.CID),
	}, nil
}

func (p *Provider) Reply(ctx context.Context, parentID string, content string) (*socialiface.PostResponse, error) {
	return nil, fmt.Errorf("bluesky: reply not implemented")
}

func (p *Provider) SearchMentions(ctx context.Context, query string) ([]socialiface.Mention, error) {
	return nil, fmt.Errorf("bluesky: mention search not implemented")
}

func (p *Provider) authenticate(ctx context.Context) (string, error) {
	sessionReq := createSessionRequest{
		Identifier: p.handle,
		Password:   p.password,
	}

	body, err := json.Marshal(sessionReq)
	if err != nil {
		return "", fmt.Errorf("bluesky: marshal request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, p.serviceURL+"/xrpc/com.atproto.server.createSession", bytes.NewReader(body))
	if err != nil {
		return "", fmt.Errorf("bluesky: create request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := p.client.Do(httpReq)
	if err != nil {
		return "", fmt.Errorf("bluesky: request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("bluesky: read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("bluesky: API error %d: %s", resp.StatusCode, string(respBody))
	}

	var sessionResp createSessionResponse
	if err := json.Unmarshal(respBody, &sessionResp); err != nil {
		return "", fmt.Errorf("bluesky: unmarshal response: %w", err)
	}

	return sessionResp.AccessJWT, nil
}
