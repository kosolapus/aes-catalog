package gateway

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"sync"
	"time"
)

// ProtocolVersion is the MCP protocol revision the gateway speaks.
const ProtocolVersion = "2024-11-05"

// ErrToolNotFound is returned by executors for unknown tools.
var ErrToolNotFound = errors.New("tool not found")

// Session identifies the calling agent connection.
type Session struct {
	ID      string
	AgentID string
}

// Tool is an MCP tool descriptor.
type Tool struct {
	Name        string         `json:"name"`
	Description string         `json:"description"`
	InputSchema map[string]any `json:"inputSchema"`
}

// Resource is an MCP resource descriptor with inline content for reads.
type Resource struct {
	URI         string `json:"uri"`
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	MimeType    string `json:"mimeType,omitempty"`
	Text        string `json:"text,omitempty"`
}

// ListToolsOptions carries the agent context forwarded to the Projection
// Operator (TRS §4.5: Context, History, budget).
type ListToolsOptions struct {
	Context      string
	OntologyRefs []string
	History      []string
	MaxTools     int
	MaxTokens    int
}

// ToolSource supplies the tool set for a session (Projection Operator in
// the full topology; a repository-backed lister in Phase 1).
type ToolSource interface {
	ListTools(ctx context.Context, session Session, opts ListToolsOptions) ([]Tool, error)
}

// FeedbackSink receives the agent's tool selection so the evolution loop
// can boost chosen artifacts (TRS §4.5). nil disables feedback.
type FeedbackSink interface {
	RecordFeedback(ctx context.Context, session Session, selectedTool string, offeredTools []string) error
}

// Executor runs a tool call against the execution backend.
type Executor interface {
	Execute(ctx context.Context, session Session, name string, args map[string]any) (map[string]any, error)
}

// ResourceSource exposes artifacts as MCP resources.
type ResourceSource interface {
	ListResources(ctx context.Context) ([]Resource, error)
	ReadResource(ctx context.Context, uri string) (Resource, error)
}

// Tracer records completed tool calls; nil disables tracing.
type Tracer interface {
	Record(ctx context.Context, in TraceInput)
}

// MCPHandler is the JSON-RPC 2.0 HTTP handler.
type MCPHandler struct {
	tools     ToolSource
	executor  Executor
	resources ResourceSource
	tracer    Tracer
	feedback  FeedbackSink
	log       *slog.Logger

	// offered remembers the last tool set returned per session so
	// tools/call feedback can report the full offered set.
	mu      sync.Mutex
	offered map[string][]string
}

// NewMCPHandler wires the handler; tracer and log may be nil.
func NewMCPHandler(tools ToolSource, executor Executor, resources ResourceSource, tracer Tracer, log *slog.Logger) *MCPHandler {
	if log == nil {
		log = slog.Default()
	}
	return &MCPHandler{
		tools: tools, executor: executor, resources: resources, tracer: tracer,
		log: log, offered: map[string][]string{},
	}
}

// WithFeedback enables projection feedback reporting on tools/call.
func (h *MCPHandler) WithFeedback(sink FeedbackSink) *MCPHandler {
	h.feedback = sink
	return h
}

type rpcRequest struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      any             `json:"id"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type rpcResponse struct {
	JSONRPC string    `json:"jsonrpc"`
	ID      any       `json:"id"`
	Result  any       `json:"result,omitempty"`
	Error   *rpcError `json:"error,omitempty"`
}

const (
	codeParseError     = -32700
	codeMethodNotFound = -32601
	codeInvalidParams  = -32602
	codeInternalError  = -32603
)

func (h *MCPHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	var req rpcRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeResponse(w, rpcResponse{JSONRPC: "2.0", Error: &rpcError{Code: codeParseError, Message: "parse error"}})
		return
	}

	session := Session{
		ID:      r.Header.Get("Mcp-Session-Id"),
		AgentID: r.Header.Get("X-Agent-Id"),
	}

	resp := rpcResponse{JSONRPC: "2.0", ID: req.ID}
	switch req.Method {
	case "initialize":
		resp.Result = map[string]any{
			"protocolVersion": ProtocolVersion,
			"serverInfo":      map[string]any{"name": "aes-gateway", "version": "0.1.0"},
			"capabilities": map[string]any{
				"tools":     map[string]any{"listChanged": true},
				"resources": map[string]any{},
			},
		}
	case "ping":
		resp.Result = map[string]any{}
	case "tools/list":
		resp = h.handleToolsList(r.Context(), session, req.Params, resp)
	case "tools/call":
		resp = h.handleToolsCall(r.Context(), session, req.Params, resp)
	case "resources/list":
		resp = h.handleResourcesList(r.Context(), resp)
	case "resources/read":
		resp = h.handleResourcesRead(r.Context(), req.Params, resp)
	default:
		resp.Error = &rpcError{Code: codeMethodNotFound, Message: fmt.Sprintf("method %q not found", req.Method)}
	}

	writeResponse(w, resp)
}

// toolsListParams are AES extensions to tools/list: the agent describes
// its task so projection can rank tools semantically (TRS §4.5).
type toolsListParams struct {
	Context      string   `json:"context"`
	OntologyRefs []string `json:"ontologyRefs"`
	History      []string `json:"history"`
	Budget       struct {
		MaxTools  int `json:"maxTools"`
		MaxTokens int `json:"maxTokens"`
	} `json:"budget"`
}

func (h *MCPHandler) handleToolsList(ctx context.Context, session Session, params json.RawMessage, resp rpcResponse) rpcResponse {
	var p toolsListParams
	if len(params) > 0 {
		if err := json.Unmarshal(params, &p); err != nil {
			resp.Error = &rpcError{Code: codeInvalidParams, Message: "malformed tools/list params"}
			return resp
		}
	}
	opts := ListToolsOptions{
		Context:      p.Context,
		OntologyRefs: p.OntologyRefs,
		History:      p.History,
		MaxTools:     p.Budget.MaxTools,
		MaxTokens:    p.Budget.MaxTokens,
	}

	tools, err := h.tools.ListTools(ctx, session, opts)
	if err != nil {
		resp.Error = &rpcError{Code: codeInternalError, Message: err.Error()}
		return resp
	}
	if tools == nil {
		tools = []Tool{}
	}

	if session.ID != "" {
		names := make([]string, len(tools))
		for i, t := range tools {
			names[i] = t.Name
		}
		h.mu.Lock()
		h.offered[session.ID] = names
		h.mu.Unlock()
	}

	resp.Result = map[string]any{"tools": tools}
	return resp
}

type toolsCallParams struct {
	Name      string         `json:"name"`
	Arguments map[string]any `json:"arguments"`
}

func (h *MCPHandler) handleToolsCall(ctx context.Context, session Session, params json.RawMessage, resp rpcResponse) rpcResponse {
	var p toolsCallParams
	if err := json.Unmarshal(params, &p); err != nil || p.Name == "" {
		resp.Error = &rpcError{Code: codeInvalidParams, Message: "tools/call requires params.name"}
		return resp
	}

	start := time.Now()
	result, err := h.executor.Execute(ctx, session, p.Name, p.Arguments)
	latency := time.Since(start)

	// A call is a selection: close the feedback loop so the evolution
	// engine can boost the chosen artifact (TRS §4.5).
	if h.feedback != nil {
		h.mu.Lock()
		offered := h.offered[session.ID]
		h.mu.Unlock()
		if ferr := h.feedback.RecordFeedback(ctx, session, p.Name, offered); ferr != nil {
			h.log.WarnContext(ctx, "feedback publish failed", "tool", p.Name, "err", ferr)
		}
	}

	if h.tracer != nil {
		h.tracer.Record(ctx, TraceInput{
			Session:  session,
			ToolName: p.Name,
			Args:     p.Arguments,
			Result:   result,
			Err:      err,
			Latency:  latency,
		})
	}

	if err != nil {
		// Per MCP, tool-level failures are results with isError, not
		// protocol errors.
		resp.Result = map[string]any{
			"isError": true,
			"content": []map[string]any{{"type": "text", "text": err.Error()}},
		}
		return resp
	}

	payload, merr := json.Marshal(result)
	if merr != nil {
		resp.Error = &rpcError{Code: codeInternalError, Message: merr.Error()}
		return resp
	}
	resp.Result = map[string]any{
		"isError": false,
		"content": []map[string]any{{"type": "text", "text": string(payload)}},
	}
	return resp
}

func (h *MCPHandler) handleResourcesList(ctx context.Context, resp rpcResponse) rpcResponse {
	resources, err := h.resources.ListResources(ctx)
	if err != nil {
		resp.Error = &rpcError{Code: codeInternalError, Message: err.Error()}
		return resp
	}
	if resources == nil {
		resources = []Resource{}
	}
	resp.Result = map[string]any{"resources": resources}
	return resp
}

type resourcesReadParams struct {
	URI string `json:"uri"`
}

func (h *MCPHandler) handleResourcesRead(ctx context.Context, params json.RawMessage, resp rpcResponse) rpcResponse {
	var p resourcesReadParams
	if err := json.Unmarshal(params, &p); err != nil || p.URI == "" {
		resp.Error = &rpcError{Code: codeInvalidParams, Message: "resources/read requires params.uri"}
		return resp
	}
	res, err := h.resources.ReadResource(ctx, p.URI)
	if err != nil {
		resp.Error = &rpcError{Code: codeInternalError, Message: err.Error()}
		return resp
	}
	resp.Result = map[string]any{
		"contents": []Resource{res},
	}
	return resp
}

func writeResponse(w http.ResponseWriter, resp rpcResponse) {
	_ = json.NewEncoder(w).Encode(resp)
}
