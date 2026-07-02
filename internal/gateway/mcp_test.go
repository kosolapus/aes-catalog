package gateway

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// fakeToolSource returns canned tools.
type fakeToolSource struct {
	tools    []Tool
	err      error
	lastOpts ListToolsOptions
}

func (f *fakeToolSource) ListTools(_ context.Context, _ Session, opts ListToolsOptions) ([]Tool, error) {
	f.lastOpts = opts
	return f.tools, f.err
}

// fakeExecutor executes tools by name.
type fakeExecutor struct {
	results map[string]map[string]any
	calls   []string
}

func (f *fakeExecutor) Execute(ctx context.Context, session Session, name string, args map[string]any) (map[string]any, error) {
	f.calls = append(f.calls, name)
	if r, ok := f.results[name]; ok {
		return r, nil
	}
	return nil, ErrToolNotFound
}

// fakeResourceSource lists artifacts as MCP resources.
type fakeResourceSource struct {
	resources map[string]Resource
}

func (f *fakeResourceSource) ListResources(ctx context.Context) ([]Resource, error) {
	var out []Resource
	for _, r := range f.resources {
		out = append(out, r)
	}
	return out, nil
}

func (f *fakeResourceSource) ReadResource(ctx context.Context, uri string) (Resource, error) {
	r, ok := f.resources[uri]
	if !ok {
		return Resource{}, errors.New("not found")
	}
	return r, nil
}

func newTestHandler(tools *fakeToolSource, exec *fakeExecutor) *MCPHandler {
	if tools == nil {
		tools = &fakeToolSource{}
	}
	if exec == nil {
		exec = &fakeExecutor{}
	}
	return NewMCPHandler(tools, exec, &fakeResourceSource{}, nil, nil)
}

func rpc(t *testing.T, h http.Handler, body string) (int, map[string]any) {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/mcp", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	var resp map[string]any
	if rec.Body.Len() > 0 {
		if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
			t.Fatalf("response not JSON: %v\n%s", err, rec.Body.String())
		}
	}
	return rec.Code, resp
}

func TestMCPInitialize(t *testing.T) {
	h := newTestHandler(nil, nil)
	code, resp := rpc(t, h, `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{}}`)

	if code != http.StatusOK {
		t.Fatalf("status = %d", code)
	}
	result := resp["result"].(map[string]any)
	if result["protocolVersion"] == "" {
		t.Error("no protocolVersion in initialize result")
	}
	if resp["id"] != 1.0 {
		t.Errorf("id = %v, want 1", resp["id"])
	}
}

func TestMCPPing(t *testing.T) {
	h := newTestHandler(nil, nil)
	code, resp := rpc(t, h, `{"jsonrpc":"2.0","id":2,"method":"ping"}`)
	if code != http.StatusOK || resp["result"] == nil {
		t.Errorf("ping failed: %d %v", code, resp)
	}
}

func TestMCPInvalidMethod(t *testing.T) {
	h := newTestHandler(nil, nil)
	_, resp := rpc(t, h, `{"jsonrpc":"2.0","id":3,"method":"bogus/method"}`)

	errObj, ok := resp["error"].(map[string]any)
	if !ok {
		t.Fatalf("no error in response: %v", resp)
	}
	if errObj["code"] != float64(-32601) {
		t.Errorf("code = %v, want -32601 (method not found)", errObj["code"])
	}
}

func TestMCPMalformedJSON(t *testing.T) {
	h := newTestHandler(nil, nil)
	_, resp := rpc(t, h, `{not json`)

	errObj, ok := resp["error"].(map[string]any)
	if !ok {
		t.Fatalf("no error in response: %v", resp)
	}
	if errObj["code"] != float64(-32700) {
		t.Errorf("code = %v, want -32700 (parse error)", errObj["code"])
	}
}

func TestMCPToolsList(t *testing.T) {
	tools := &fakeToolSource{tools: []Tool{
		{Name: "http_get", Description: "HTTP GET", InputSchema: map[string]any{"type": "object"}},
		{Name: "fetch_json", Description: "Fetch and parse JSON"},
	}}
	h := newTestHandler(tools, nil)

	_, resp := rpc(t, h, `{"jsonrpc":"2.0","id":4,"method":"tools/list"}`)
	result := resp["result"].(map[string]any)
	list := result["tools"].([]any)
	if len(list) != 2 {
		t.Fatalf("tools = %d, want 2", len(list))
	}
	first := list[0].(map[string]any)
	if first["name"] != "http_get" {
		t.Errorf("first tool = %v", first["name"])
	}
}

func TestMCPToolsListEmpty(t *testing.T) {
	h := newTestHandler(&fakeToolSource{}, nil)
	_, resp := rpc(t, h, `{"jsonrpc":"2.0","id":5,"method":"tools/list"}`)
	result := resp["result"].(map[string]any)
	if tools, ok := result["tools"].([]any); !ok || len(tools) != 0 {
		t.Errorf("tools = %v, want empty array", result["tools"])
	}
}

func TestMCPToolsCall(t *testing.T) {
	exec := &fakeExecutor{results: map[string]map[string]any{
		"http_get": {"status": 200.0, "body": "ok"},
	}}
	h := newTestHandler(nil, exec)

	_, resp := rpc(t, h, `{"jsonrpc":"2.0","id":6,"method":"tools/call","params":{"name":"http_get","arguments":{"url":"https://x"}}}`)
	result := resp["result"].(map[string]any)
	content := result["content"].([]any)
	if len(content) == 0 {
		t.Fatal("empty content")
	}
	if exec.calls[0] != "http_get" {
		t.Errorf("executor called with %v", exec.calls)
	}
	if result["isError"] == true {
		t.Error("isError = true for successful call")
	}
}

func TestMCPToolsCallNotFound(t *testing.T) {
	h := newTestHandler(nil, &fakeExecutor{})
	_, resp := rpc(t, h, `{"jsonrpc":"2.0","id":7,"method":"tools/call","params":{"name":"missing"}}`)

	result, ok := resp["result"].(map[string]any)
	if !ok {
		t.Fatalf("no result: %v", resp)
	}
	if result["isError"] != true {
		t.Error("isError != true for unknown tool")
	}
}

func TestMCPSessionFromHeader(t *testing.T) {
	var seen Session
	tools := &fakeToolSource{}
	h := NewMCPHandler(toolSourceFunc(func(ctx context.Context, s Session) ([]Tool, error) {
		seen = s
		return nil, nil
	}), &fakeExecutor{}, &fakeResourceSource{}, nil, nil)
	_ = tools

	req := httptest.NewRequest(http.MethodPost, "/mcp",
		strings.NewReader(`{"jsonrpc":"2.0","id":8,"method":"tools/list"}`))
	req.Header.Set("Mcp-Session-Id", "sess-99")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if seen.ID != "sess-99" {
		t.Errorf("session id = %q, want sess-99", seen.ID)
	}
}

type toolSourceFunc func(ctx context.Context, s Session) ([]Tool, error)

func (f toolSourceFunc) ListTools(ctx context.Context, s Session, _ ListToolsOptions) ([]Tool, error) {
	return f(ctx, s)
}

// fakeFeedback captures feedback calls.
type fakeFeedback struct {
	selected string
	offered  []string
	calls    int
}

func (f *fakeFeedback) RecordFeedback(_ context.Context, _ Session, selected string, offered []string) error {
	f.calls++
	f.selected = selected
	f.offered = offered
	return nil
}

// TestToolsListPassesContext covers P6: the MCP params reach projection.
func TestToolsListPassesContext(t *testing.T) {
	tools := &fakeToolSource{tools: []Tool{{Name: "a"}}}
	h := newTestHandler(tools, nil)

	_, resp := rpc(t, h, `{"jsonrpc":"2.0","id":10,"method":"tools/list","params":{
		"context":"analyze quarterly finance report",
		"ontologyRefs":["domain.finance"],
		"history":["fetch","parse"],
		"budget":{"maxTools":5,"maxTokens":900}}}`)
	if resp["error"] != nil {
		t.Fatalf("error: %v", resp["error"])
	}

	got := tools.lastOpts
	if got.Context != "analyze quarterly finance report" {
		t.Errorf("context = %q", got.Context)
	}
	if len(got.OntologyRefs) != 1 || got.OntologyRefs[0] != "domain.finance" {
		t.Errorf("ontologyRefs = %v", got.OntologyRefs)
	}
	if len(got.History) != 2 {
		t.Errorf("history = %v", got.History)
	}
	if got.MaxTools != 5 || got.MaxTokens != 900 {
		t.Errorf("budget = %d tools / %d tokens", got.MaxTools, got.MaxTokens)
	}
}

// TestFeedbackPublish covers C8: tools/call reports the selection with the
// offered set remembered from the preceding tools/list.
func TestFeedbackPublish(t *testing.T) {
	tools := &fakeToolSource{tools: []Tool{{Name: "http_get"}, {Name: "fetch_json"}}}
	exec := &fakeExecutor{results: map[string]map[string]any{"http_get": {"ok": true}}}
	fb := &fakeFeedback{}
	h := newTestHandler(tools, exec).WithFeedback(fb)

	list := httptest.NewRequest(http.MethodPost, "/mcp",
		strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"tools/list"}`))
	list.Header.Set("Mcp-Session-Id", "sess-fb")
	h.ServeHTTP(httptest.NewRecorder(), list)

	call := httptest.NewRequest(http.MethodPost, "/mcp",
		strings.NewReader(`{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"http_get"}}`))
	call.Header.Set("Mcp-Session-Id", "sess-fb")
	h.ServeHTTP(httptest.NewRecorder(), call)

	if fb.calls != 1 {
		t.Fatalf("feedback calls = %d, want 1", fb.calls)
	}
	if fb.selected != "http_get" {
		t.Errorf("selected = %q", fb.selected)
	}
	if len(fb.offered) != 2 || fb.offered[0] != "http_get" || fb.offered[1] != "fetch_json" {
		t.Errorf("offered = %v", fb.offered)
	}
}
