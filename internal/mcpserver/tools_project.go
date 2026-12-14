package mcpserver

import (
	"context"
	"errors"
	"net/http"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/aes-platform/aes/internal/catalog/registryhttp"
	"github.com/aes-platform/aes/internal/project"
)

// ProjectCheckInput carries a project's manifest (and optionally its lock).
type ProjectCheckInput struct {
	Manifest string `json:"manifest" jsonschema:"the text of .aes/project.yaml"`
	Lock     string `json:"lock,omitempty" jsonschema:"the text of .aes/lock.json; with frozen=true the check uses its revisions instead of resolving ranges"`
	Frozen   bool   `json:"frozen,omitempty"`
}

// ProjectCheckOutput is the same report `aes check` prints.
type ProjectCheckOutput = registryhttp.CheckResponse

// ResolveInput asks what a manifest's sources resolve to.
type ResolveInput struct {
	Manifest string `json:"manifest" jsonschema:"the text of .aes/project.yaml"`
}

// ResolveOutput lists the releases and atoms a sync would lock.
type ResolveOutput struct {
	Packages map[string]string        `json:"packages"`
	Atoms    []registryhttp.CheckAtom `json:"atoms"`
	Findings []project.Finding        `json:"findings,omitempty"`
}

func (s *Server) registerProjectTools(srv *mcp.Server) {
	if s.opts.Registry == nil {
		return
	}
	ro := &mcp.ToolAnnotations{ReadOnlyHint: true}
	mcp.AddTool(srv, &mcp.Tool{
		Name: "registry_resolve",
		Description: "Resolve a project's .aes/project.yaml against the registry: which package releases and atom revisions " +
			"`aes sync` would lock. Read-only; nothing about the project is stored.",
		Annotations: ro,
	}, s.registryResolve)
	mcp.AddTool(srv, &mcp.Tool{
		Name: "project_check",
		Description: "Check a project's harness: format, dependencies (mcp, env, atoms), conflicts, stack applicability, " +
			"requirement coverage, always-on context budget and freshness, with manifest waivers applied. " +
			"Same findings as `aes check`. Read-only; nothing about the project is stored.",
		Annotations: ro,
	}, s.projectCheck)
}

func (s *Server) registryResolve(ctx context.Context, _ *mcp.CallToolRequest, in ResolveInput) (*mcp.CallToolResult, ResolveOutput, error) {
	m, err := project.ParseManifest([]byte(in.Manifest))
	if err != nil {
		return nil, ResolveOutput{}, err
	}
	res, err := project.Resolve(ctx, m, s.opts.Registry)
	if err != nil {
		return nil, ResolveOutput{}, err
	}
	out := ResolveOutput{Packages: res.Packages, Atoms: []registryhttp.CheckAtom{}, Findings: res.Findings}
	for _, a := range res.Atoms {
		out.Atoms = append(out.Atoms, registryhttp.CheckAtom{Ref: a.Ref(), Revision: a.Revision, Source: a.Source, Alias: a.Alias, Status: a.Status})
	}
	return nil, out, nil
}

func (s *Server) projectCheck(ctx context.Context, _ *mcp.CallToolRequest, in ProjectCheckInput) (*mcp.CallToolResult, ProjectCheckOutput, error) {
	body := registryhttp.CheckBody{Manifest: in.Manifest, Frozen: in.Frozen}
	if in.Lock != "" {
		var lock project.Lock
		if err := jsonUnmarshal([]byte(in.Lock), &lock); err != nil {
			return nil, ProjectCheckOutput{}, errors.New("lock is not valid JSON: " + err.Error())
		}
		body.Lock = &lock
	}
	req, _ := http.NewRequestWithContext(ctx, http.MethodPost, "/", nil)
	out, err := registryhttp.RunCheck(req, s.opts.Registry, body)
	return nil, out, err
}
