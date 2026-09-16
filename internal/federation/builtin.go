package federation

import (
	"context"
	"fmt"

	registryv1 "github.com/aes-platform/aes/gen/registry/v1"
)

// BuiltinCallFunc executes one in-process builtin tool.
type BuiltinCallFunc func(ctx context.Context, name string, args map[string]any) (map[string]any, error)

// BuiltinProvider exposes in-process builtin tools configured in the source.
type BuiltinProvider struct {
	call BuiltinCallFunc
}

// NewBuiltinProvider wraps a builtin call function.
func NewBuiltinProvider(call BuiltinCallFunc) *BuiltinProvider {
	return &BuiltinProvider{call: call}
}

// Kind implements Provider.
func (p *BuiltinProvider) Kind() registryv1.ToolSourceKind {
	return registryv1.ToolSourceKind_TOOL_SOURCE_KIND_BUILTIN
}

// ListTools implements Provider.
func (p *BuiltinProvider) ListTools(_ context.Context, src Source) ([]Tool, error) {
	names, ok := src.Config["tools"].([]any)
	if !ok {
		return nil, fmt.Errorf("builtin: config.tools array is required")
	}
	out := make([]Tool, 0, len(names))
	for _, raw := range names {
		name, _ := raw.(string)
		if name == "" {
			continue
		}
		out = append(out, Tool{Name: name, Description: "builtin:" + name})
	}
	return out, nil
}

// CallTool implements Provider.
func (p *BuiltinProvider) CallTool(ctx context.Context, _ Source, name string, args map[string]any) (map[string]any, error) {
	if p.call == nil {
		return nil, fmt.Errorf("builtin executor not configured")
	}
	return p.call(ctx, name, args)
}

// HealthCheck implements Provider.
func (p *BuiltinProvider) HealthCheck(_ context.Context, _ Source) error {
	return nil
}
