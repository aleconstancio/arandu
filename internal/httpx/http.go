package httpx

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"time"
)

// NewHTTPClient returns an HTTP client configured with timeout.
func NewHTTPClient(timeout time.Duration) *http.Client {
	return &http.Client{
		Timeout: timeout,
	}
}

// CheckHTTPError classifies HTTP error responses into typed sentinel errors.
func CheckHTTPError(resp *http.Response) error {
	if resp.StatusCode < 400 {
		return nil
	}

	body, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))

	switch resp.StatusCode {
	case http.StatusTooManyRequests:
		return fmt.Errorf("%s: %w (body: %s)", resp.Status, ErrRateLimited, string(body))
	case http.StatusUnauthorized, http.StatusForbidden:
		return fmt.Errorf("%s: %w (body: %s)", resp.Status, ErrAuthFailed, string(body))
	case http.StatusServiceUnavailable, http.StatusBadGateway, http.StatusGatewayTimeout:
		return fmt.Errorf("%s: %w (body: %s)", resp.Status, ErrProviderUnavailable, string(body))
	default:
		return fmt.Errorf("unexpected HTTP %d: %s", resp.StatusCode, string(body))
	}
}

// BaseHTTPClient holds the common fields shared by all HTTP-based LLM clients.
type BaseHTTPClient struct {
	BaseURL    string
	APIKey     string
	HTTPClient *http.Client
	Logger     *slog.Logger
}

// NewBaseHTTPClient creates a BaseHTTPClient with the given configuration.
func NewBaseHTTPClient(baseURL, apiKey string, timeout time.Duration, logger *slog.Logger) *BaseHTTPClient {
	if logger == nil {
		logger = slog.Default()
	}
	return &BaseHTTPClient{
		BaseURL:    baseURL,
		APIKey:     apiKey,
		HTTPClient: NewHTTPClient(timeout),
		Logger:     logger,
	}
}

// NewRequest creates an http.Request with the given method, path, and body.
// The URL is constructed as BaseURL + path.
func (c *BaseHTTPClient) NewRequest(ctx context.Context, method, path string, body io.Reader) (*http.Request, error) {
	return http.NewRequestWithContext(ctx, method, c.BaseURL+path, body)
}
