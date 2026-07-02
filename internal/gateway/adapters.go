package gateway

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"sync"

	eventsv1 "github.com/aes-platform/aes/gen/events/v1"
	projectionv1 "github.com/aes-platform/aes/gen/projection/v1"
	repositoryv1 "github.com/aes-platform/aes/gen/repository/v1"
)

// ProjectionToolSource asks the Projection Operator (E04) for a
// context-aware tool set. Preferred over RepoToolSource when the
// projection service is deployed.
type ProjectionToolSource struct {
	client projectionv1.ProjectionServiceClient
}

// NewProjectionToolSource wraps a projection gRPC client.
func NewProjectionToolSource(client projectionv1.ProjectionServiceClient) *ProjectionToolSource {
	return &ProjectionToolSource{client: client}
}

// ListTools implements ToolSource, forwarding the agent context, history
// and budget so projection can run its multi-stage retrieval (TRS §4.5).
func (p *ProjectionToolSource) ListTools(ctx context.Context, session Session, opts ListToolsOptions) ([]Tool, error) {
	req := &projectionv1.ProjectToolsRequest{
		AgentId:      session.AgentID,
		SessionId:    session.ID,
		Context:      opts.Context,
		OntologyRefs: opts.OntologyRefs,
		History:      opts.History,
	}
	if opts.MaxTools > 0 || opts.MaxTokens > 0 {
		req.Budget = &projectionv1.Budget{
			MaxTools:  int32(opts.MaxTools),  // #nosec G115 -- budgets are small
			MaxTokens: int32(opts.MaxTokens), // #nosec G115
		}
	}
	resp, err := p.client.ProjectTools(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("project tools: %w", err)
	}
	var tools []Tool
	for _, t := range resp.GetTools() {
		tool := Tool{
			Name:        t.GetName(),
			Description: t.GetDescription(),
		}
		if s := t.GetInputSchema(); s != nil {
			tool.InputSchema = s.AsMap()
		}
		tools = append(tools, tool)
	}
	return tools, nil
}

// RecordFeedback implements FeedbackSink over the projection gRPC API.
func (p *ProjectionToolSource) RecordFeedback(ctx context.Context, session Session, selectedTool string, offeredTools []string) error {
	_, err := p.client.RecordFeedback(ctx, &projectionv1.RecordFeedbackRequest{
		SessionId:      session.ID,
		SelectedToolId: selectedTool,
		OfferedToolIds: offeredTools,
	})
	return err
}

// RepoToolSource lists APPROVED artifacts from the Execution Repository as
// MCP tools. In the full topology the Projection Operator (E04) replaces
// this with context-aware selection; the gateway depends only on the
// ToolSource interface either way.
type RepoToolSource struct {
	client repositoryv1.RepositoryServiceClient
}

// NewRepoToolSource wraps a repository gRPC client.
func NewRepoToolSource(client repositoryv1.RepositoryServiceClient) *RepoToolSource {
	return &RepoToolSource{client: client}
}

// ListTools implements ToolSource.
func (r *RepoToolSource) ListTools(ctx context.Context, _ Session, _ ListToolsOptions) ([]Tool, error) {
	resp, err := r.client.ListArtifacts(ctx, &repositoryv1.ListArtifactsRequest{
		Status: eventsv1.ArtifactStatus_ARTIFACT_STATUS_APPROVED,
	})
	if err != nil {
		return nil, fmt.Errorf("list artifacts: %w", err)
	}
	var tools []Tool
	for _, a := range resp.GetArtifacts() {
		t := Tool{
			Name:        a.GetName(),
			Description: a.GetDescription(),
		}
		if s := a.GetParametersSchema(); s != nil {
			t.InputSchema = s.AsMap()
		}
		tools = append(tools, t)
	}
	return tools, nil
}

// RepoResourceSource exposes repository artifacts as MCP resources under
// the aes://artifacts/{id} URI scheme.
type RepoResourceSource struct {
	client repositoryv1.RepositoryServiceClient
}

// NewRepoResourceSource wraps a repository gRPC client.
func NewRepoResourceSource(client repositoryv1.RepositoryServiceClient) *RepoResourceSource {
	return &RepoResourceSource{client: client}
}

const artifactURIPrefix = "aes://artifacts/"

// ListResources implements ResourceSource.
func (r *RepoResourceSource) ListResources(ctx context.Context) ([]Resource, error) {
	resp, err := r.client.ListArtifacts(ctx, &repositoryv1.ListArtifactsRequest{})
	if err != nil {
		return nil, fmt.Errorf("list artifacts: %w", err)
	}
	var out []Resource
	for _, a := range resp.GetArtifacts() {
		out = append(out, Resource{
			URI:         artifactURIPrefix + a.GetId(),
			Name:        a.GetName(),
			Description: a.GetDescription(),
			MimeType:    "application/json",
		})
	}
	return out, nil
}

// ReadResource implements ResourceSource.
func (r *RepoResourceSource) ReadResource(ctx context.Context, uri string) (Resource, error) {
	id := strings.TrimPrefix(uri, artifactURIPrefix)
	if id == uri {
		return Resource{}, fmt.Errorf("unsupported resource uri %q", uri)
	}
	resp, err := r.client.GetArtifact(ctx, &repositoryv1.GetArtifactRequest{Id: id})
	if err != nil {
		return Resource{}, fmt.Errorf("get artifact: %w", err)
	}
	a := resp.GetArtifact()
	body, err := json.Marshal(map[string]any{
		"id":          a.GetId(),
		"name":        a.GetName(),
		"description": a.GetDescription(),
		"status":      a.GetStatus().String(),
		"version":     a.GetVersion(),
	})
	if err != nil {
		return Resource{}, err
	}
	return Resource{
		URI:      uri,
		Name:     a.GetName(),
		MimeType: "application/json",
		Text:     string(body),
	}, nil
}

// BuiltinFunc executes one builtin tool.
type BuiltinFunc func(ctx context.Context, args map[string]any) (map[string]any, error)

// BuiltinExecutor runs statically registered tools in-process. The real
// execution runtime (DSL interpreter, Reflex sandbox) arrives with later
// epics; the gateway depends only on the Executor interface.
type BuiltinExecutor struct {
	mu    sync.RWMutex
	tools map[string]BuiltinFunc
}

// NewBuiltinExecutor creates an empty registry.
func NewBuiltinExecutor() *BuiltinExecutor {
	return &BuiltinExecutor{tools: map[string]BuiltinFunc{}}
}

// Register adds a builtin tool.
func (b *BuiltinExecutor) Register(name string, fn BuiltinFunc) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.tools[name] = fn
}

// Execute implements Executor.
func (b *BuiltinExecutor) Execute(ctx context.Context, _ Session, name string, args map[string]any) (map[string]any, error) {
	b.mu.RLock()
	fn, ok := b.tools[name]
	b.mu.RUnlock()
	if !ok {
		return nil, fmt.Errorf("%w: %s", ErrToolNotFound, name)
	}
	return fn(ctx, args)
}
