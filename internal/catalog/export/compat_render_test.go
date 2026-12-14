package export_test

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/aes-platform/aes/internal/catalog"
	"github.com/aes-platform/aes/internal/catalog/export"
	"github.com/aes-platform/aes/internal/repository"
)

func atom(art repository.Artifact) catalog.ResolvedAtom {
	return catalog.ResolvedAtom{
		Pin:      catalog.PackagePin{Kind: string(art.Type), ID: art.Name, Version: art.Version},
		Artifact: art,
	}
}

func snapshotOf(atoms ...catalog.ResolvedAtom) catalog.Snapshot {
	pkg := repository.Artifact{
		Name: "demo-pkg", Type: repository.TypePackage, Version: "1.0.0",
		Status:  repository.StatusPublished,
		Content: map[string]any{"catalog_kind": "package"},
	}
	return catalog.NewSnapshot(pkg, atoms)
}

func TestRenderUnsupportedTargetProducesNoFiles(t *testing.T) {
	for _, target := range []string{"claude", "copilot", "agents", "made-up"} {
		bundle, err := export.Render(target, snapshotOf())
		if !errors.Is(err, export.ErrUnsupportedTarget) {
			t.Fatalf("target %s: err = %v, want ErrUnsupportedTarget", target, err)
		}
		if len(bundle) != 0 {
			t.Fatalf("target %s rendered %d files", target, len(bundle))
		}
	}
}

func TestRenderCursorTargetIsSupported(t *testing.T) {
	bundle, err := export.Render("Cursor", snapshotOf())
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := bundle[export.LockFile]; !ok {
		t.Fatalf("empty package rendered %v, want a lock file", keys(bundle))
	}
}

func TestRenderCursorSkillScripts(t *testing.T) {
	bundle, err := export.RenderCursor(snapshotOf(atom(repository.Artifact{
		ID: "s1", Name: "Review PR", Type: repository.TypeSkill, Version: "1.0.0",
		Status: repository.StatusPublished, ContentHash: "h", Description: "review",
		Content: map[string]any{
			"catalog_kind": "skill",
			"body":         "Read the diff.",
			"front_matter": map[string]any{"description": "override", "model": "opus"},
			"scripts":      map[string]any{"run.sh": "#!/bin/sh\necho hi\n"},
		},
	})))
	if err != nil {
		t.Fatal(err)
	}
	skill := string(bundle[".cursor/skills/review-pr/SKILL.md"])
	// The catalog description is the identity; stored front matter adds
	// harness fields but does not override it.
	if !strings.Contains(skill, "description: review") || !strings.Contains(skill, "model: opus") {
		t.Fatalf("SKILL.md = %s", skill)
	}
	if !strings.HasPrefix(skill, "---\nname: review-pr\n") {
		t.Fatalf("name must lead the front matter: %s", skill)
	}
	if _, ok := bundle[".cursor/skills/review-pr/run.sh"]; !ok {
		t.Fatalf("missing script; got %v", keys(bundle))
	}
}

func TestRenderCursorRejectsEscapingScriptPath(t *testing.T) {
	_, err := export.RenderCursor(snapshotOf(atom(repository.Artifact{
		ID: "s1", Name: "bad", Type: repository.TypeSkill, Version: "1.0.0",
		Status: repository.StatusPublished,
		Content: map[string]any{
			"catalog_kind": "skill", "body": "x",
			"scripts": map[string]any{"../../evil.sh": "boom"},
		},
	})))
	if err == nil {
		t.Fatal("path traversal accepted")
	}
}

func TestRenderCursorMCPConfig(t *testing.T) {
	withServer := atom(repository.Artifact{
		ID: "t1", Name: "pinned", Type: repository.TypeTool, Version: "1.0.0",
		Status: repository.StatusPublished,
		Content: map[string]any{
			"catalog_kind": "tool", "backend": "mcp", "mcp_source": "fixture", "mcp_tool": "a",
			"mcp_server": map[string]any{"url": "https://mcp.example/sse"},
		},
	})
	placeholder := atom(repository.Artifact{
		ID: "t2", Name: "unpinned", Type: repository.TypeTool, Version: "1.0.0",
		Status: repository.StatusPublished,
		Content: map[string]any{
			"catalog_kind": "tool", "backend": "mcp", "mcp_source": "other-src", "mcp_tool": "b",
		},
	})
	script := atom(repository.Artifact{
		ID: "t3", Name: "local", Type: repository.TypeTool, Version: "1.0.0",
		Status:  repository.StatusPublished,
		Content: map[string]any{"catalog_kind": "tool", "backend": "script"},
	})

	bundle, err := export.RenderCursor(snapshotOf(withServer, placeholder, script))
	if err != nil {
		t.Fatal(err)
	}
	var cfg struct {
		MCPServers map[string]map[string]any `json:"mcpServers"`
	}
	if err := json.Unmarshal(bundle[".cursor/mcp.json"], &cfg); err != nil {
		t.Fatal(err)
	}
	if got := cfg.MCPServers["fixture"]["url"]; got != "https://mcp.example/sse" {
		t.Fatalf("fixture url = %v", got)
	}
	if got := cfg.MCPServers["other-src"]["url"]; got != "${AES_MCP_OTHER_SRC_URL}" {
		t.Fatalf("placeholder url = %v", got)
	}
	if len(cfg.MCPServers) != 2 {
		t.Fatalf("servers = %v, script tools must not appear", cfg.MCPServers)
	}
}

func TestRenderCursorRejectsConflictingMCPSource(t *testing.T) {
	makeTool := func(name, url string) catalog.ResolvedAtom {
		return atom(repository.Artifact{
			ID: name, Name: name, Type: repository.TypeTool, Version: "1.0.0",
			Status: repository.StatusPublished,
			Content: map[string]any{
				"catalog_kind": "tool", "backend": "mcp", "mcp_source": "fixture",
				"mcp_server": map[string]any{"url": url},
			},
		})
	}
	_, err := export.RenderCursor(snapshotOf(makeTool("a", "https://one"), makeTool("b", "https://two")))
	if err == nil {
		t.Fatal("conflicting mcp source accepted")
	}
}

func TestRenderCursorOpenSpecSpecFolder(t *testing.T) {
	doc := catalog.ResolvedAtom{
		Pin:        catalog.PackagePin{Kind: "openspec_change", ID: "my-change"},
		ChangeID:   "my-change",
		Role:       catalog.RoleSpec,
		Capability: "Catalog Kinds",
		Artifact: repository.Artifact{
			ID: "d1", Name: "catalog-kinds-spec", Type: repository.TypePrompt, Version: "1.0.0",
			Status: repository.StatusPublished,
			Content: map[string]any{
				"catalog_kind": "openspec_document", "role": "spec",
				"capability": "Catalog Kinds", "body": "# Delta\n",
			},
		},
	}
	bundle, err := export.RenderCursor(snapshotOf(doc))
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := bundle["openspec/changes/my-change/specs/catalog-kinds/spec.md"]; !ok {
		t.Fatalf("missing spec file; got %v", keys(bundle))
	}
}

func TestRenderCursorRejectsEmptyBodies(t *testing.T) {
	cases := map[string]repository.Artifact{
		"rule": {
			ID: "r", Name: "r", Type: repository.TypeRule, Version: "1.0.0",
			Content: map[string]any{"catalog_kind": "rule"},
		},
		"prompt": {
			ID: "p", Name: "p", Type: repository.TypePrompt, Version: "1.0.0",
			Content: map[string]any{"catalog_kind": "prompt"},
		},
		"unrenderable type": {
			ID: "x", Name: "x", Type: repository.TypeRoutine, Version: "1.0.0",
			Content: map[string]any{},
		},
	}
	for name, art := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := export.RenderCursor(snapshotOf(atom(art))); err == nil {
				t.Fatal("rendered without content")
			}
		})
	}
}

func TestTargetsListsPluginFirst(t *testing.T) {
	targets := export.Targets()
	if len(targets) < 2 || targets[0] != export.TargetCursorPlugin || targets[1] != export.TargetCursor {
		t.Fatalf("targets = %v", targets)
	}
	if export.NormalizeTarget("") != export.TargetCursorPlugin {
		t.Fatal("default target must be the plugin")
	}
}
