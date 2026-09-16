package federation

import (
	"context"
	"fmt"
	"strings"

	registryv1 "github.com/aes-platform/aes/gen/registry/v1"
)

// Tool is a provider-neutral tool descriptor.
type Tool struct {
	Name        string
	Description string
	InputSchema map[string]any
}

// Source is a runtime view of a configured tool source.
type Source struct {
	ID     string
	Name   string
	Kind   registryv1.ToolSourceKind
	Config map[string]any
}

// Provider implements tool listing and execution for one source kind.
type Provider interface {
	Kind() registryv1.ToolSourceKind
	ListTools(ctx context.Context, src Source) ([]Tool, error)
	CallTool(ctx context.Context, src Source, name string, args map[string]any) (map[string]any, error)
	HealthCheck(ctx context.Context, src Source) error
}

// Factory routes operations to registered providers by kind.
type Factory struct {
	providers map[registryv1.ToolSourceKind]Provider
}

// NewFactory builds an empty factory.
func NewFactory() *Factory {
	return &Factory{providers: map[registryv1.ToolSourceKind]Provider{}}
}

// Register adds a provider implementation.
func (f *Factory) Register(p Provider) {
	f.providers[p.Kind()] = p
}

// ListTools delegates to the provider for src.Kind.
func (f *Factory) ListTools(ctx context.Context, src Source) ([]Tool, error) {
	p, ok := f.providers[src.Kind]
	if !ok {
		return nil, fmt.Errorf("no provider for kind %v", src.Kind)
	}
	return p.ListTools(ctx, src)
}

// CallTool delegates to the provider for src.Kind.
func (f *Factory) CallTool(ctx context.Context, src Source, name string, args map[string]any) (map[string]any, error) {
	p, ok := f.providers[src.Kind]
	if !ok {
		return nil, fmt.Errorf("no provider for kind %v", src.Kind)
	}
	return p.CallTool(ctx, src, name, args)
}

// HealthCheck delegates to the provider for src.Kind.
func (f *Factory) HealthCheck(ctx context.Context, src Source) error {
	p, ok := f.providers[src.Kind]
	if !ok {
		return fmt.Errorf("no provider for kind %v", src.Kind)
	}
	return p.HealthCheck(ctx, src)
}

// NamespacedName builds the gateway-visible tool name for a federated tool.
func NamespacedName(sourceID, toolName string) string {
	return sourceID + "__" + toolName
}

// ParseNamespacedName splits a federated tool name into source id and local name.
func ParseNamespacedName(full string) (sourceID, toolName string, ok bool) {
	sourceID, toolName, ok = strings.Cut(full, "__")
	return sourceID, toolName, ok
}
