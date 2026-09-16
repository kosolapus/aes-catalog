package federation

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os/exec"
	"strings"
	"sync"
	"time"

	registryv1 "github.com/aes-platform/aes/gen/registry/v1"
)

// MCPStdioProvider talks to an external MCP server over stdin/stdout JSON-RPC.
type MCPStdioProvider struct {
	mu      sync.Mutex
	sessions map[string]*stdioSession
}

type stdioSession struct {
	cmd    *exec.Cmd
	stdin  io.WriteCloser
	stdout *bufio.Reader
}

// NewMCPStdioProvider creates a stdio MCP client provider.
func NewMCPStdioProvider() *MCPStdioProvider {
	return &MCPStdioProvider{sessions: map[string]*stdioSession{}}
}

// Kind implements Provider.
func (p *MCPStdioProvider) Kind() registryv1.ToolSourceKind {
	return registryv1.ToolSourceKind_TOOL_SOURCE_KIND_MCP_STDIO
}

func (p *MCPStdioProvider) command(cfg map[string]any) (string, []string, error) {
	command, _ := cfg["command"].(string)
	if command == "" {
		return "", nil, fmt.Errorf("mcp_stdio: config.command is required")
	}
	args := []string{}
	if raw, ok := cfg["args"].([]any); ok {
		for _, a := range raw {
			if s, ok := a.(string); ok {
				args = append(args, s)
			}
		}
	}
	return command, args, nil
}

func (p *MCPStdioProvider) session(ctx context.Context, src Source) (*stdioSession, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if s, ok := p.sessions[src.ID]; ok && s.cmd.ProcessState == nil {
		return s, nil
	}
	command, args, err := p.command(src.Config)
	if err != nil {
		return nil, err
	}
	runCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	cmd := exec.CommandContext(runCtx, command, args...) // #nosec G204 -- MCP stdio command from registered tool source config
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return nil, err
	}
	stdoutPipe, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("mcp_stdio start: %w", err)
	}
	s := &stdioSession{cmd: cmd, stdin: stdin, stdout: bufio.NewReader(stdoutPipe)}
	if _, err := p.rpc(s, "initialize", map[string]any{}); err != nil {
		_ = cmd.Process.Kill()
		return nil, err
	}
	p.sessions[src.ID] = s
	return s, nil
}

func (p *MCPStdioProvider) rpc(s *stdioSession, method string, params any) (json.RawMessage, error) {
	body, err := json.Marshal(map[string]any{
		"jsonrpc": "2.0",
		"id":      1,
		"method":  method,
		"params":  params,
	})
	if err != nil {
		return nil, err
	}
	if _, err := s.stdin.Write(append(body, '\n')); err != nil {
		return nil, err
	}
	line, err := s.stdout.ReadBytes('\n')
	if err != nil {
		return nil, err
	}
	var envelope struct {
		Result json.RawMessage `json:"result"`
		Error  *struct {
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.Unmarshal(bytesTrimSpace(line), &envelope); err != nil {
		return nil, err
	}
	if envelope.Error != nil {
		return nil, fmt.Errorf("mcp rpc: %s", envelope.Error.Message)
	}
	return envelope.Result, nil
}

func bytesTrimSpace(b []byte) []byte {
	return []byte(strings.TrimSpace(string(b)))
}

// ListTools implements Provider.
func (p *MCPStdioProvider) ListTools(ctx context.Context, src Source) ([]Tool, error) {
	s, err := p.session(ctx, src)
	if err != nil {
		return nil, err
	}
	raw, err := p.rpc(s, "tools/list", map[string]any{})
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
		out = append(out, Tool{Name: t.Name, Description: t.Description, InputSchema: t.InputSchema})
	}
	return out, nil
}

// CallTool implements Provider.
func (p *MCPStdioProvider) CallTool(ctx context.Context, src Source, name string, args map[string]any) (map[string]any, error) {
	s, err := p.session(ctx, src)
	if err != nil {
		return nil, err
	}
	raw, err := p.rpc(s, "tools/call", map[string]any{"name": name, "arguments": args})
	if err != nil {
		return nil, err
	}
	var result map[string]any
	if err := json.Unmarshal(raw, &result); err != nil {
		return map[string]any{"raw": string(raw)}, nil
	}
	return result, nil
}

// HealthCheck implements Provider.
func (p *MCPStdioProvider) HealthCheck(ctx context.Context, src Source) error {
	s, err := p.session(ctx, src)
	if err != nil {
		return err
	}
	_, err = p.rpc(s, "ping", map[string]any{})
	return err
}
