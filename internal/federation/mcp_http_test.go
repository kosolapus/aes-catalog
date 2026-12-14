package federation

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	registryv1 "github.com/aes-platform/aes/gen/registry/v1"
)

func TestMCPHTTPProvider_AcceptHeader(t *testing.T) {
	srv := newMockMCPServer(t, mockMCPOptions{strictAccept: true})
	defer srv.Close()

	p := NewMCPHTTPProvider().WithHTTPClient(srv.Client())
	src := Source{
		Kind:   registryv1.ToolSourceKind_TOOL_SOURCE_KIND_MCP_HTTP,
		Config: map[string]any{"url": srv.URL},
	}
	tools, err := p.ListTools(context.Background(), src)
	if err != nil {
		t.Fatalf("ListTools: %v", err)
	}
	if len(tools) != 1 || tools[0].Name != "echo" {
		t.Fatalf("tools: %+v", tools)
	}
}

func TestMCPHTTPProvider_ListTools_SessionHeader(t *testing.T) {
	srv := newMockMCPServer(t, mockMCPOptions{strictSession: true})
	defer srv.Close()

	p := NewMCPHTTPProvider().WithHTTPClient(srv.Client())
	src := Source{
		Kind:   registryv1.ToolSourceKind_TOOL_SOURCE_KIND_MCP_HTTP,
		Config: map[string]any{"url": srv.URL},
	}
	if _, err := p.ListTools(context.Background(), src); err != nil {
		t.Fatalf("ListTools: %v", err)
	}
}

func TestMCPHTTPProvider_CallTool(t *testing.T) {
	srv := newMockMCPServer(t, mockMCPOptions{})
	defer srv.Close()

	p := NewMCPHTTPProvider().WithHTTPClient(srv.Client())
	src := Source{
		Kind:   registryv1.ToolSourceKind_TOOL_SOURCE_KIND_MCP_HTTP,
		Config: map[string]any{"url": srv.URL},
	}
	out, err := p.CallTool(context.Background(), src, "echo", map[string]any{"text": "hi"})
	if err != nil {
		t.Fatalf("CallTool: %v", err)
	}
	if out["text"] != "hi" {
		t.Fatalf("out: %+v", out)
	}
}

func TestMCPHTTPProvider_HTTPErrorStatus(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "bad gateway", http.StatusBadGateway)
	}))
	defer srv.Close()

	p := NewMCPHTTPProvider().WithHTTPClient(srv.Client())
	src := Source{
		Kind:   registryv1.ToolSourceKind_TOOL_SOURCE_KIND_MCP_HTTP,
		Config: map[string]any{"url": srv.URL},
	}
	_, err := p.ListTools(context.Background(), src)
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(strings.ToLower(err.Error()), "502") && !strings.Contains(strings.ToLower(err.Error()), "bad gateway") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestMCPHTTPProvider_HealthCheck(t *testing.T) {
	srv := newMockMCPServer(t, mockMCPOptions{})
	defer srv.Close()

	p := NewMCPHTTPProvider().WithHTTPClient(srv.Client())
	src := Source{
		Kind:   registryv1.ToolSourceKind_TOOL_SOURCE_KIND_MCP_HTTP,
		Config: map[string]any{"url": srv.URL},
	}
	if err := p.HealthCheck(context.Background(), src); err != nil {
		t.Fatalf("HealthCheck: %v", err)
	}
}

type mockMCPOptions struct {
	strictAccept  bool
	strictSession bool
}

type mockMCPServer struct {
	*httptest.Server
	sessionID string
}

func newMockMCPServer(t *testing.T, opts mockMCPOptions) *mockMCPServer {
	t.Helper()
	m := &mockMCPServer{sessionID: "mock-session-1"}
	var mu sync.Mutex
	m.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if opts.strictAccept {
			accept := r.Header.Get("Accept")
			if !strings.Contains(accept, "application/json") || !strings.Contains(accept, "text/event-stream") {
				http.Error(w, "Not Acceptable: Client must accept both application/json and text/event-stream", http.StatusNotAcceptable)
				return
			}
		}
		if r.URL.Path != "/mcp" {
			http.NotFound(w, r)
			return
		}
		bodyBytes, err := io.ReadAll(r.Body)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		var req struct {
			JSONRPC string         `json:"jsonrpc"`
			Method  string         `json:"method"`
			Params  map[string]any `json:"params"`
		}
		if err := json.Unmarshal(bodyBytes, &req); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		mu.Lock()
		defer mu.Unlock()
		if opts.strictSession && r.Header.Get("Mcp-Session-Id") == "" && req.Method != "initialize" {
			http.Error(w, "missing session", http.StatusUnauthorized)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		switch req.Method {
		case "initialize":
			w.Header().Set("Mcp-Session-Id", m.sessionID)
			_ = json.NewEncoder(w).Encode(map[string]any{
				"jsonrpc": "2.0",
				"id":      1,
				"result":  map[string]any{"protocolVersion": mcpProtocolVersion},
			})
		case "tools/list":
			if opts.strictSession && r.Header.Get("Mcp-Session-Id") != m.sessionID {
				http.Error(w, "wrong session", http.StatusUnauthorized)
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"jsonrpc": "2.0",
				"id":      1,
				"result": map[string]any{
					"tools": []map[string]any{{
						"name":        "echo",
						"description": "echo tool",
						"inputSchema": map[string]any{"type": "object"},
					}},
				},
			})
		case "tools/call":
			text := "ok"
			if args, ok := req.Params["arguments"].(map[string]any); ok {
				if v, ok := args["text"].(string); ok {
					text = v
				}
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"jsonrpc": "2.0",
				"id":      1,
				"result": map[string]any{
					"content": []map[string]any{{"type": "text", "text": text}},
				},
			})
		case "ping":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"jsonrpc": "2.0",
				"id":      1,
				"result":  map[string]any{},
			})
		default:
			http.Error(w, "unknown method", http.StatusBadRequest)
		}
	}))
	return m
}

func TestSSEResponse(t *testing.T) {
	body := "event: message\nid: 1\ndata: {\"jsonrpc\":\"2.0\",\"method\":\"notifications/progress\"}\n\nevent: message\ndata: {\"jsonrpc\":\"2.0\",\"id\":1,\ndata: \"result\":{\"tools\":[]}}\n\n"
	got := string(sseResponse([]byte(body)))
	if !strings.Contains(got, `"result"`) || strings.Contains(got, "progress") {
		t.Fatalf("got %q", got)
	}
}
