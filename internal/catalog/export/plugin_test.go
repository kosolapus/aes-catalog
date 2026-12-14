package export_test

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/aes-platform/aes/internal/catalog"
	"github.com/aes-platform/aes/internal/catalog/export"
	"github.com/aes-platform/aes/internal/repository"
)

func agentPrompt(name, desc string) repository.Artifact {
	return repository.Artifact{
		ID: name, Name: name, Type: repository.TypePrompt, Version: "0.1.0",
		Status: repository.StatusPublished, ContentHash: "h-" + name, Description: desc,
		Content: map[string]any{
			"catalog_kind": "prompt", "delivery": "agent",
			"front_matter": map[string]any{"readonly": "true"},
			// Body carries its own front matter, as imported from `.cursor/agents/*.md`.
			"body": "---\nname: " + name + "\ndescription: stale\nmodel: inherit\n---\n\nYou are " + name + ".\n",
		},
	}
}

func TestRenderCursorPlugin_LayoutAndManifest(t *testing.T) {
	rule := approvedRule()
	skill := repository.Artifact{
		ID: "s1", Name: "Review PR", Type: repository.TypeSkill, Version: "1.0.0",
		Status: repository.StatusPublished, ContentHash: "h", Description: "review",
		Content: map[string]any{"catalog_kind": "skill", "body": "Read the diff."},
	}
	tool := repository.Artifact{
		ID: "t1", Name: "fetch", Type: repository.TypeTool, Version: "0.2.0",
		Status: repository.StatusDraft, ContentHash: "h-tool", Description: "fetch",
		Content: map[string]any{"catalog_kind": "tool", "backend": "mcp", "mcp_source": "web-src", "mcp_tool": "fetch"},
	}
	cmd := repository.Artifact{
		ID: "p1", Name: "summarize", Type: repository.TypePrompt, Version: "1.0.0",
		Status: repository.StatusPublished, ContentHash: "h-p", Description: "Summarize",
		Content: map[string]any{"catalog_kind": "prompt", "body": "Summarize the diff."},
	}
	pkg := repository.Artifact{
		Name: "pkg.sdlc_roles", Type: repository.TypePackage, Version: "0.3.0",
		Status: repository.StatusPublished, Description: "SDLC roles",
		Content: map[string]any{"catalog_kind": "package"},
	}
	snap := catalog.NewSnapshot(pkg, []catalog.ResolvedAtom{
		atom(rule), atom(skill), atom(tool), atom(cmd), atom(agentPrompt("sdlc-devops", "DevOps agent")),
	})
	bundle, err := export.RenderCursorPlugin(snap)
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{
		export.PluginManifest, "rules/style.mdc", "skills/review-pr/SKILL.md", "mcp.json",
		"commands/summarize.md", "agents/sdlc-devops.md", export.LockFile,
	} {
		if _, ok := bundle[p]; !ok {
			t.Fatalf("missing %s in %v", p, export.SortedPaths(bundle))
		}
	}
	var man map[string]any
	if err := json.Unmarshal(bundle[export.PluginManifest], &man); err != nil {
		t.Fatal(err)
	}
	if man["name"] != "pkg.sdlc-roles" || man["version"] != "0.3.0" || man["description"] != "SDLC roles" {
		t.Fatalf("manifest = %v", man)
	}
	vars, _ := man["variables"].(map[string]any)
	props, _ := vars["properties"].(map[string]any)
	if _, ok := props["AES_MCP_WEB_SRC_URL"]; !ok {
		t.Fatalf("variables = %v", vars)
	}

	agent := string(bundle["agents/sdlc-devops.md"])
	if strings.Count(agent, "---\n") != 2 {
		t.Fatalf("agent must have exactly one front matter block:\n%s", agent)
	}
	for _, want := range []string{"name: sdlc-devops\n", "description: DevOps agent\n", "model: inherit\n", "readonly: true\n", "You are sdlc-devops."} {
		if !strings.Contains(agent, want) {
			t.Fatalf("agent missing %q:\n%s", want, agent)
		}
	}
	if strings.Contains(agent, "stale") {
		t.Fatalf("body front matter must not override catalog description:\n%s", agent)
	}
	if err := export.Validate(export.TargetCursorPlugin, bundle); err != nil {
		t.Fatal(err)
	}
}

func TestValidate_RejectsUndeclaredVariableAndBadName(t *testing.T) {
	bundle := export.Bundle{
		export.PluginManifest: []byte(`{"name":"Bad_Name"}`),
		"mcp.json":            []byte(`{"mcpServers":{"x":{"url":"${TOKEN}"}}}`),
		"skills/a/SKILL.md":   []byte("---\nname: a\n---\nbody\n"),
		"../escape.md":        []byte("x"),
	}
	err := export.Validate(export.TargetCursorPlugin, bundle)
	if !errors.Is(err, export.ErrInvalidBundle) {
		t.Fatalf("err = %v", err)
	}
	for _, want := range []string{"Bad_Name", "${TOKEN}", "`description` is required", "`..`"} {
		if !strings.Contains(err.Error(), want) {
			t.Fatalf("error lacks %q: %v", want, err)
		}
	}
}

type memLister struct {
	*memStore
	all []repository.Artifact
}

func (m *memLister) List(_ context.Context, f repository.ListFilter) ([]repository.Artifact, error) {
	var out []repository.Artifact
	for _, a := range m.all {
		if f.Type != "" && a.Type != f.Type {
			continue
		}
		if f.Status != "" && a.Status != f.Status {
			continue
		}
		if f.OntologyRef != "" {
			found := false
			for _, r := range a.OntologyRefs {
				found = found || r == f.OntologyRef
			}
			if !found {
				continue
			}
		}
		out = append(out, a)
	}
	return out, nil
}

func TestResolveAndRenderRef_Marketplace(t *testing.T) {
	rule := approvedRule()
	agent := agentPrompt("sdlc-devops", "DevOps agent")
	pkgA := repository.Artifact{
		ID: "pa", Name: "pkg.sdlc.runtime", Type: repository.TypePackage, Version: "0.1.0",
		Status: repository.StatusPublished, Description: "runtime", OntologyRefs: []string{"role.ai-sdlc"},
		Content: map[string]any{"catalog_kind": "package", "pins": []any{"rule:style@1.0.0"}},
	}
	pkgB := repository.Artifact{
		ID: "pb", Name: "pkg.sdlc.roles", Type: repository.TypePackage, Version: "0.1.0",
		Status: repository.StatusPublished, Description: "roles", OntologyRefs: []string{"role.ai-sdlc"},
		Content: map[string]any{"catalog_kind": "package", "pins": []any{"prompt:sdlc-devops"}},
	}
	other := repository.Artifact{
		ID: "pc", Name: "pkg-other", Type: repository.TypePackage, Version: "0.1.0",
		Status: repository.StatusPublished, OntologyRefs: []string{"role.other"},
		Content: map[string]any{"catalog_kind": "package", "pins": []any{}},
	}
	store := &memLister{memStore: newMem(rule, agent, pkgA, pkgB, other), all: []repository.Artifact{rule, agent, pkgA, pkgB, other}}

	out, err := export.ResolveAndRenderRef(context.Background(), store, "role.ai-sdlc", "", catalog.ResolveOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if len(out.Packages) != 2 {
		t.Fatalf("packages = %d", len(out.Packages))
	}
	for _, p := range []string{
		export.MarketplaceManifest,
		"pkg.sdlc.runtime/.cursor-plugin/plugin.json", "pkg.sdlc.runtime/rules/style.mdc",
		"pkg.sdlc.roles/.cursor-plugin/plugin.json", "pkg.sdlc.roles/agents/sdlc-devops.md",
	} {
		if _, ok := out.Bundle[p]; !ok {
			t.Fatalf("missing %s in %v", p, export.SortedPaths(out.Bundle))
		}
	}
	var mk struct {
		Name    string           `json:"name"`
		Plugins []map[string]any `json:"plugins"`
	}
	if err := json.Unmarshal(out.Bundle[export.MarketplaceManifest], &mk); err != nil {
		t.Fatal(err)
	}
	if mk.Name != "role.ai-sdlc" || len(mk.Plugins) != 2 || mk.Plugins[0]["source"] != "pkg.sdlc.roles" {
		t.Fatalf("marketplace = %+v", mk)
	}

	ws, err := export.ResolveAndRenderRef(context.Background(), store, "role.ai-sdlc", export.TargetCursor, catalog.ResolveOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := ws.Bundle[".cursor/agents/sdlc-devops.md"]; !ok {
		t.Fatalf("workspace merge lacks agent: %v", export.SortedPaths(ws.Bundle))
	}
	if _, ok := ws.Bundle[export.LockFile]; !ok {
		t.Fatal("workspace merge lacks combined lock")
	}

	if _, err := export.ResolveAndRenderRef(context.Background(), store, "role.none", "", catalog.ResolveOptions{}); !errors.Is(err, repository.ErrNotFound) {
		t.Fatalf("err = %v, want not found", err)
	}
}

func TestResolveAndRenderRef_WorkspaceConflict(t *testing.T) {
	a := approvedRule()
	b := approvedRule()
	b.ID, b.Name, b.Description = "r2", "style", "Other style"
	b.Content = map[string]any{"body": "Be verbose.", "catalog_kind": "rule"}
	// Two packages pin two different artifacts that slug to the same rule path.
	b.Name = "Style"
	pkgA := repository.Artifact{
		ID: "pa", Name: "pa", Type: repository.TypePackage, Version: "0.1.0", Status: repository.StatusPublished,
		OntologyRefs: []string{"role.x"}, Content: map[string]any{"catalog_kind": "package", "pins": []any{"rule:style"}},
	}
	pkgB := repository.Artifact{
		ID: "pb", Name: "pb", Type: repository.TypePackage, Version: "0.1.0", Status: repository.StatusPublished,
		OntologyRefs: []string{"role.x"}, Content: map[string]any{"catalog_kind": "package", "pins": []any{"rule:Style"}},
	}
	store := &memLister{memStore: newMem(a, b, pkgA, pkgB), all: []repository.Artifact{a, b, pkgA, pkgB}}
	_, err := export.ResolveAndRenderRef(context.Background(), store, "role.x", export.TargetCursor, catalog.ResolveOptions{})
	if !errors.Is(err, export.ErrBundleConflict) {
		t.Fatalf("err = %v, want conflict", err)
	}
}
