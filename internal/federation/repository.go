package federation

import (
	"context"
	"fmt"

	registryv1 "github.com/aes-platform/aes/gen/registry/v1"
)

// RepositoryProvider marks repository-backed artifacts as a managed source kind.
// Tool listing and execution remain in the gateway ArtifactExecutor; this
// provider exists for registry completeness and health checks.
type RepositoryProvider struct{}

// NewRepositoryProvider creates a repository marker provider.
func NewRepositoryProvider() *RepositoryProvider {
	return &RepositoryProvider{}
}

// Kind implements Provider.
func (p *RepositoryProvider) Kind() registryv1.ToolSourceKind {
	return registryv1.ToolSourceKind_TOOL_SOURCE_KIND_REPOSITORY
}

// ListTools implements Provider.
func (p *RepositoryProvider) ListTools(_ context.Context, _ Source) ([]Tool, error) {
	return nil, fmt.Errorf("repository tools are listed via projection/repository, not sync")
}

// CallTool implements Provider.
func (p *RepositoryProvider) CallTool(_ context.Context, _ Source, _ string, _ map[string]any) (map[string]any, error) {
	return nil, fmt.Errorf("repository tools are executed via ArtifactExecutor")
}

// HealthCheck implements Provider.
func (p *RepositoryProvider) HealthCheck(_ context.Context, _ Source) error {
	return nil
}

// NewDefaultFactory wires all built-in provider implementations.
func NewDefaultFactory(call BuiltinCallFunc) *Factory {
	f := NewFactory()
	f.Register(NewMCPHTTPProvider())
	f.Register(NewMCPStdioProvider())
	f.Register(NewBuiltinProvider(call))
	f.Register(NewScriptProvider())
	f.Register(NewRepositoryProvider())
	return f
}
