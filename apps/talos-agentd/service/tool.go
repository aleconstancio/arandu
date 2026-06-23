package service

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/aleconstancio/talos/engine/core/gateway"
	"github.com/aleconstancio/talos/engine/providers/llmiface"
)

type DynamicTool struct {
	name        string
	description string
	schema      map[string]any
	handler     func(ctx context.Context, args json.RawMessage) (json.RawMessage, error)
	webhookURL  string
	authHeader  string
	httpClient  *http.Client
}

func (t *DynamicTool) Name() string           { return t.name }
func (t *DynamicTool) Description() string    { return t.description }
func (t *DynamicTool) Schema() map[string]any { return t.schema }

func (t *DynamicTool) Execute(ctx context.Context, input json.RawMessage) (llmiface.ToolResult, error) {
	if t.handler != nil {
		output, err := t.handler(ctx, input)
		if err != nil {
			return llmiface.ToolResult{
				Output:  json.RawMessage(fmt.Sprintf(`"tool error: %s"`, err.Error())),
				IsError: true,
			}, nil
		}
		return llmiface.ToolResult{Output: output}, nil
	}
	if t.webhookURL != "" {
		return t.executeViaWebhook(ctx, input)
	}
	return llmiface.ToolResult{
		Output: json.RawMessage(`"dynamic tool execution not supported via HTTP registration"`),
	}, nil
}

func (t *DynamicTool) executeViaWebhook(ctx context.Context, input json.RawMessage) (llmiface.ToolResult, error) {
	reqBody, err := json.Marshal(map[string]json.RawMessage{
		"tool": json.RawMessage(`"` + t.name + `"`),
		"args": input,
	})
	if err != nil {
		return llmiface.ToolResult{
			Output:  json.RawMessage(fmt.Sprintf(`"failed to marshal webhook request: %s"`, err.Error())),
			IsError: true,
		}, nil
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, t.webhookURL, bytes.NewReader(reqBody))
	if err != nil {
		return llmiface.ToolResult{
			Output:  json.RawMessage(fmt.Sprintf(`"failed to create webhook request: %s"`, err.Error())),
			IsError: true,
		}, nil
	}
	req.Header.Set("Content-Type", "application/json")
	if t.authHeader != "" {
		req.Header.Set("Authorization", t.authHeader)
	}
	resp, err := t.httpClient.Do(req)
	if err != nil {
		return llmiface.ToolResult{
			Output:  json.RawMessage(fmt.Sprintf(`"webhook request failed: %s"`, err.Error())),
			IsError: true,
		}, nil
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 400 {
		return llmiface.ToolResult{Output: body, IsError: true}, nil
	}
	return llmiface.ToolResult{Output: body}, nil
}

var _ gateway.Tool = (*DynamicTool)(nil)

func (s *AgentService) RegisterDynamicTool(organizationID, name, description string, parameters map[string]any, webhookURL, authHeader string) error {
	if webhookURL != "" {
		if err := ValidateWebhookURL(webhookURL); err != nil {
			return err
		}
	}

	tool := &DynamicTool{
		name:        name,
		description: description,
		schema:      parameters,
		webhookURL:  webhookURL,
		authHeader:  authHeader,
		httpClient:  &http.Client{Timeout: 30 * time.Second},
	}

	s.RegisterTool(organizationID, tool)
	return nil
}

func ValidateWebhookURL(rawURL string) error {
	parsed, err := url.Parse(rawURL)
	if err != nil {
		return fmt.Errorf("invalid URL format")
	}

	scheme := strings.ToLower(parsed.Scheme)
	if scheme == "" {
		return fmt.Errorf("URL must include a scheme (https or http)")
	}
	if scheme != "https" && scheme != "http" {
		return fmt.Errorf("URL scheme must be https or http, got %q", scheme)
	}

	host := parsed.Hostname()
	if host == "" {
		return fmt.Errorf("URL must include a host")
	}

	ip := net.ParseIP(host)
	if ip == nil {
		ips, err := net.LookupIP(host)
		if err != nil {
			return fmt.Errorf("failed to resolve hostname %q: %w", host, err)
		}
		for _, resolvedIP := range ips {
			if err := checkPrivateIP(resolvedIP); err != nil {
				return fmt.Errorf("hostname %q resolves to private address: %w", host, err)
			}
		}
	} else {
		if err := checkPrivateIP(ip); err != nil {
			return err
		}
	}

	return nil
}

var privateCIDRs = func() []*net.IPNet {
	cidrs := []string{
		"127.0.0.0/8",
		"10.0.0.0/8",
		"172.16.0.0/12",
		"192.168.0.0/16",
		"169.254.0.0/16",
		"0.0.0.0/8",
		"fc00::/7",
		"fe80::/10",
		"::1/128",
	}
	var nets []*net.IPNet
	for _, cidr := range cidrs {
		_, network, _ := net.ParseCIDR(cidr)
		if network != nil {
			nets = append(nets, network)
		}
	}
	return nets
}()

func checkPrivateIP(ip net.IP) error {
	if ip.IsLoopback() {
		return fmt.Errorf("IP %s is a loopback address", ip)
	}
	if ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() {
		return fmt.Errorf("IP %s is a link-local address", ip)
	}
	for _, cidr := range privateCIDRs {
		if cidr.Contains(ip) {
			return fmt.Errorf("IP %s is in a private/reserved range", ip)
		}
	}
	return nil
}

// marshalOrError marshals v to json.RawMessage, returning an error message on failure.
func marshalOrError(v any) json.RawMessage {
	raw, err := json.Marshal(v)
	if err != nil {
		errJSON, _ := json.Marshal(fmt.Sprintf("marshal error: %s", err.Error()))
		return errJSON
	}
	return raw
}
