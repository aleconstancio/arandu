package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const (
	maxFetchSize     = 5 * 1024 * 1024 // 5MB
	defaultTimeout   = 30 * time.Second
	maxTimeout       = 120 * time.Second
	defaultUserAgent = "Mozilla/5.0 (compatible; TalosBot/1.0)"
)

// SearchProvider is a pluggable interface for web search.
type SearchProvider interface {
	Search(ctx context.Context, query string, numResults int) ([]SearchResult, error)
}

// SearchResult is a single search result.
type SearchResult struct {
	Title   string `json:"title"`
	URL     string `json:"url"`
	Snippet string `json:"snippet"`
}

// NewWebSearchTool creates a web search tool.
func NewWebSearchTool(provider SearchProvider) BaseTool {
	return NewFuncTool(
		ToolInfo{
			Name:        "websearch",
			Description: "Searches the web for information. Returns relevant search results with titles, URLs, and snippets.",
			Parameters: map[string]any{
				"query": map[string]any{
					"type":        "string",
					"description": "The search query",
				},
				"num_results": map[string]any{
					"type":        "number",
					"description": "Number of results to return (default 5)",
				},
			},
			Required: []string{"query"},
		},
		func(ctx context.Context, input json.RawMessage) (ToolResponse, error) {
			var params struct {
				Query       string `json:"query"`
				NumResults  int    `json:"num_results"`
			}
			if err := json.Unmarshal(input, &params); err != nil {
				return ErrorResponse("invalid parameters"), nil
			}

			if params.NumResults <= 0 {
				params.NumResults = 5
			}

			if provider == nil {
				return ErrorResponse("web search not configured: no search provider set"), nil
			}

			results, err := provider.Search(ctx, params.Query, params.NumResults)
			if err != nil {
				return ErrorResponse(fmt.Sprintf("search failed: %v", err)), nil
			}

			if len(results) == 0 {
				return TextResponse("no results found"), nil
			}

			var sb strings.Builder
			for i, r := range results {
				sb.WriteString(fmt.Sprintf("%d. %s\n   %s\n   %s\n\n", i+1, r.Title, r.URL, r.Snippet))
			}
			return TextResponse(sb.String()), nil
		},
	)
}

// NewWebFetchTool creates a web page fetching tool.
func NewWebFetchTool() BaseTool {
	return NewFuncTool(
		ToolInfo{
			Name:        "webfetch",
			Description: "Fetches content from a URL. Returns the page content as text or markdown.",
			Parameters: map[string]any{
				"url": map[string]any{
					"type":        "string",
					"description": "The URL to fetch",
				},
				"format": map[string]any{
					"type":        "string",
					"enum":        []string{"text", "markdown"},
					"description": "Output format (default: text)",
				},
				"timeout": map[string]any{
					"type":        "number",
					"description": "Timeout in seconds (max 120)",
				},
			},
			Required: []string{"url"},
		},
		func(ctx context.Context, input json.RawMessage) (ToolResponse, error) {
			var params struct {
				URL     string `json:"url"`
				Format  string `json:"format"`
				Timeout int    `json:"timeout"`
			}
			if err := json.Unmarshal(input, &params); err != nil {
				return ErrorResponse("invalid parameters"), nil
			}

			if params.Format == "" {
				params.Format = "text"
			}

			if err := validateURL(params.URL); err != nil {
				return ErrorResponse(fmt.Sprintf("URL validation failed: %v", err)), nil
			}

			timeout := time.Duration(params.Timeout) * time.Second
			if timeout <= 0 {
				timeout = defaultTimeout
			}
			if timeout > maxTimeout {
				timeout = maxTimeout
			}

			client := &http.Client{Timeout: timeout}
			req, err := http.NewRequestWithContext(ctx, "GET", params.URL, nil)
			if err != nil {
				return ErrorResponse(fmt.Sprintf("invalid URL: %v", err)), nil
			}
			req.Header.Set("User-Agent", defaultUserAgent)
			req.Header.Set("Accept", "text/html,application/xhtml+xml,text/plain")

			resp, err := client.Do(req)
			if err != nil {
				return ErrorResponse(fmt.Sprintf("fetch failed: %v", err)), nil
			}
			defer func() { _ = resp.Body.Close() }()

			if resp.StatusCode != 200 {
				return ErrorResponse(fmt.Sprintf("HTTP %d: %s", resp.StatusCode, resp.Status)), nil
			}

			body, err := io.ReadAll(io.LimitReader(resp.Body, maxFetchSize))
			if err != nil {
				return ErrorResponse(fmt.Sprintf("read failed: %v", err)), nil
			}

			content := string(body)

			// Basic HTML to text conversion
			if strings.Contains(resp.Header.Get("Content-Type"), "html") {
				content = stripHTML(content)
			}

			if len(content) > 50000 {
				content = content[:50000] + "\n... [truncated]"
			}

			return TextResponse(content), nil
		},
	)
}

// stripHTML does basic HTML tag removal.
func stripHTML(html string) string {
	var sb strings.Builder
	inTag := false
	for _, r := range html {
		switch {
		case r == '<':
			inTag = true
		case r == '>':
			inTag = false
			sb.WriteByte('\n')
		case !inTag:
			sb.WriteRune(r)
		}
	}
	result := sb.String()
	for strings.Contains(result, "\n\n\n") {
		result = strings.ReplaceAll(result, "\n\n\n", "\n\n")
	}
	return strings.TrimSpace(result)
}

// validateURL checks if a URL is safe to fetch (blocks private/internal IPs).
func validateURL(rawURL string) error {
	u, err := url.Parse(rawURL)
	if err != nil {
		return fmt.Errorf("invalid URL: %w", err)
	}

	if u.Scheme != "http" && u.Scheme != "https" {
		return fmt.Errorf("only http/https URLs are allowed")
	}

	host := u.Hostname()
	if host == "" {
		return fmt.Errorf("missing hostname")
	}

	// Block private/internal IPs
	ip := net.ParseIP(host)
	if ip != nil {
		if ip.IsPrivate() || ip.IsLoopback() || ip.IsUnspecified() || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() {
			return fmt.Errorf("private/internal URLs are not allowed")
		}
	}

	// Block common internal hostnames
	blocked := []string{"localhost", "127.0.0.1", "0.0.0.0", "metadata.google.internal", "169.254.169.254"}
	for _, b := range blocked {
		if host == b {
			return fmt.Errorf("internal URLs are not allowed")
		}
	}

	return nil
}
