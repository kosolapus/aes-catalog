package federation

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	registryv1 "github.com/aes-platform/aes/gen/registry/v1"
)

const mcpProtocolVersion = "2025-03-26"

const mcpAcceptHeader = "application/json, text/event-stream"

// MCPHTTPProvider talks to an external MCP server over HTTP JSON-RPC.
type MCPHTTPProvider struct {
	client *http.Client
}

// NewMCPHTTPProvider creates an HTTP MCP client provider.
func NewMCPHTTPProvider() *MCPHTTPProvider {
	return &MCPHTTPProvider{client: &http.Client{Timeout: 30 * time.Second}}
}

// WithHTTPClient replaces the default HTTP client (tests).
func (p *MCPHTTPProvider) WithHTTPClient(c *http.Client) *MCPHTTPProvider {
	p.client = c
	return p
}

// Kind implements Provider.
func (p *MCPHTTPProvider) Kind() registryv1.ToolSourceKind {
	return registryv1.ToolSourceKind_TOOL_SOURCE_KIND_MCP_HTTP
}

func (p *MCPHTTPProvider) endpoint(cfg map[string]any) (string, string, error) {
	url, _ := cfg["url"].(string)
	if url == "" {
		return "", "", fmt.Errorf("mcp_http: config.url is required")
	}
	url = strings.TrimSuffix(url, "/")
	if !strings.HasSuffix(url, "/mcp") {
		url += "/mcp"
	}
	apiKey, _ := cfg["api_key"].(string)
	return url, apiKey, nil
}

type mcpHTTPClient struct {
	provider  *MCPHTTPProvider
	url       string
	apiKey    string
	sessionID string
}

func (p *MCPHTTPProvider) newClient(url, apiKey string) *mcpHTTPClient {
	return &mcpHTTPClient{provider: p, url: url, apiKey: apiKey}
}

func (c *mcpHTTPClient) rpc(ctx context.Context, method string, params any) (json.RawMessage, error) {
	msg := map[string]any{"jsonrpc": "2.0", "method": method, "params": params}
	notify := strings.HasPrefix(method, "notifications/")
	if !notify {
		msg["id"] = 1
	}
	body, err := json.Marshal(msg)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.url, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", mcpAcceptHeader)
	req.Header.Set("MCP-Protocol-Version", mcpProtocolVersion)
	if c.apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+c.apiKey)
	}
	if c.sessionID != "" {
		req.Header.Set("Mcp-Session-Id", c.sessionID)
	}

	resp, err := c.provider.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()

	if sid := resp.Header.Get("Mcp-Session-Id"); sid != "" {
		c.sessionID = sid
	}

	raw, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		msg := strings.TrimSpace(string(raw))
		if msg == "" {
			msg = resp.Status
		}
		return nil, fmt.Errorf("mcp rpc: %s", msg)
	}
	if notify {
		return nil, nil
	}
	// Streamable HTTP servers may answer with an SSE stream; the response
	// is the data of the event that carries a result or an error.
	if strings.HasPrefix(resp.Header.Get("Content-Type"), "text/event-stream") {
		raw = sseResponse(raw)
	}

	var envelope struct {
		Result json.RawMessage `json:"result"`
		Error  *struct {
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.Unmarshal(raw, &envelope); err != nil {
		return nil, fmt.Errorf("decode mcp response: %w", err)
	}
	if envelope.Error != nil {
		return nil, fmt.Errorf("mcp rpc: %s", envelope.Error.Message)
	}
	return envelope.Result, nil
}

func (c *mcpHTTPClient) initialize(ctx context.Context) error {
	_, err := c.rpc(ctx, "initialize", map[string]any{
		"protocolVersion": mcpProtocolVersion,
		"capabilities":    map[string]any{},
		"clientInfo":      map[string]any{"name": "aes-federation", "version": "1.0.0"},
	})
	if err != nil {
		return err
	}
	// Best effort: a notification has no response, and servers that do not
	// track it may reject it.
	_, _ = c.rpc(ctx, "notifications/initialized", map[string]any{})
	return nil
}

// sseResponse returns the JSON-RPC response in an SSE body: the last data
// payload that has a result or an error (multi-line data is joined).
func sseResponse(raw []byte) []byte {
	var out []byte
	var data []string
	flush := func() {
		if len(data) == 0 {
			return
		}
		payload := []byte(strings.Join(data, "\n"))
		data = data[:0]
		var probe struct {
			Result json.RawMessage `json:"result"`
			Error  json.RawMessage `json:"error"`
		}
		if json.Unmarshal(payload, &probe) == nil && (probe.Result != nil || probe.Error != nil) {
			out = payload
		}
	}
	for _, line := range strings.Split(strings.ReplaceAll(string(raw), "\r\n", "\n"), "\n") {
		switch {
		case line == "":
			flush()
		case strings.HasPrefix(line, "data:"):
			data = append(data, strings.TrimPrefix(strings.TrimPrefix(line, "data:"), " "))
		}
	}
	flush()
	if out == nil {
		return raw
	}
	return out
}

// ListTools implements Provider.
func (p *MCPHTTPProvider) ListTools(ctx context.Context, src Source) ([]Tool, error) {
	url, apiKey, err := p.endpoint(src.Config)
	if err != nil {
		return nil, err
	}
	client := p.newClient(url, apiKey)
	if err := client.initialize(ctx); err != nil {
		return nil, fmt.Errorf("initialize: %w", err)
	}
	raw, err := client.rpc(ctx, "tools/list", map[string]any{})
	if err != nil {
		return nil, err
	}
	var result struct {
		Tools []struct {
			Name        string         `json:"name"`
			Description string         `json:"description"`
			InputSchema map[string]any `json:"inputSchema"`
		} `json:"tools"`
	}
	if err := json.Unmarshal(raw, &result); err != nil {
		return nil, err
	}
	out := make([]Tool, 0, len(result.Tools))
	for _, t := range result.Tools {
		out = append(out, Tool{
			Name:        t.Name,
			Description: t.Description,
			InputSchema: t.InputSchema,
		})
	}
	return out, nil
}

// CallTool implements Provider.
func (p *MCPHTTPProvider) CallTool(ctx context.Context, src Source, name string, args map[string]any) (map[string]any, error) {
	url, apiKey, err := p.endpoint(src.Config)
	if err != nil {
		return nil, err
	}
	client := p.newClient(url, apiKey)
	if err := client.initialize(ctx); err != nil {
		return nil, fmt.Errorf("initialize: %w", err)
	}
	raw, err := client.rpc(ctx, "tools/call", map[string]any{
		"name":      name,
		"arguments": args,
	})
	if err != nil {
		return nil, err
	}
	var result struct {
		Content []struct {
			Type string `json:"type"`
			Text string `json:"text"`
		} `json:"content"`
		IsError bool `json:"isError"`
	}
	if err := json.Unmarshal(raw, &result); err != nil {
		return nil, err
	}
	if result.IsError && len(result.Content) > 0 {
		return nil, fmt.Errorf("%s", result.Content[0].Text)
	}
	out := map[string]any{"content": result.Content}
	if len(result.Content) == 1 && result.Content[0].Type == "text" {
		var parsed map[string]any
		if json.Unmarshal([]byte(result.Content[0].Text), &parsed) == nil {
			return parsed, nil
		}
		out["text"] = result.Content[0].Text
	}
	return out, nil
}

// HealthCheck implements Provider.
func (p *MCPHTTPProvider) HealthCheck(ctx context.Context, src Source) error {
	url, apiKey, err := p.endpoint(src.Config)
	if err != nil {
		return err
	}
	client := p.newClient(url, apiKey)
	return client.initialize(ctx)
}
