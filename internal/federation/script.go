package federation

import (
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"strings"
	"time"

	registryv1 "github.com/aes-platform/aes/gen/registry/v1"
)

// ScriptProvider runs configured shell scripts with JSON args on stdin.
type ScriptProvider struct {
	timeout time.Duration
}

// NewScriptProvider creates a script runner.
func NewScriptProvider() *ScriptProvider {
	return &ScriptProvider{timeout: 30 * time.Second}
}

// Kind implements Provider.
func (p *ScriptProvider) Kind() registryv1.ToolSourceKind {
	return registryv1.ToolSourceKind_TOOL_SOURCE_KIND_SCRIPT
}

// ListTools implements Provider.
func (p *ScriptProvider) ListTools(_ context.Context, src Source) ([]Tool, error) {
	tools, ok := src.Config["tools"].([]any)
	if !ok {
		return nil, fmt.Errorf("script: config.tools array is required")
	}
	out := make([]Tool, 0, len(tools))
	for _, raw := range tools {
		entry, ok := raw.(map[string]any)
		if !ok {
			continue
		}
		name, _ := entry["name"].(string)
		if name == "" {
			continue
		}
		desc, _ := entry["description"].(string)
		schema, _ := entry["input_schema"].(map[string]any)
		out = append(out, Tool{Name: name, Description: desc, InputSchema: schema})
	}
	return out, nil
}

// CallTool implements Provider.
func (p *ScriptProvider) CallTool(ctx context.Context, src Source, name string, args map[string]any) (map[string]any, error) {
	tools, ok := src.Config["tools"].([]any)
	if !ok {
		return nil, fmt.Errorf("script: config.tools array is required")
	}
	var command string
	for _, raw := range tools {
		entry, ok := raw.(map[string]any)
		if !ok {
			continue
		}
		if entry["name"] == name {
			command, _ = entry["command"].(string)
			break
		}
	}
	if command == "" {
		return nil, fmt.Errorf("script tool %q not found", name)
	}
	runCtx, cancel := context.WithTimeout(ctx, p.timeout)
	defer cancel()
	cmd := exec.CommandContext(runCtx, "sh", "-c", command) // #nosec G204 -- script from registered tool source config
	payload, err := json.Marshal(args)
	if err != nil {
		return nil, err
	}
	cmd.Stdin = strings.NewReader(string(payload))
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("script execution: %w", err)
	}
	var result map[string]any
	if err := json.Unmarshal(out, &result); err != nil {
		return map[string]any{"output": string(out)}, nil
	}
	return result, nil
}

// HealthCheck implements Provider.
func (p *ScriptProvider) HealthCheck(_ context.Context, src Source) error {
	if _, ok := src.Config["tools"].([]any); !ok {
		return fmt.Errorf("script: config.tools array is required")
	}
	return nil
}
