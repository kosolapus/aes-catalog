package export_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/aes-platform/aes/internal/catalog"
	"github.com/aes-platform/aes/internal/catalog/export"
	"github.com/aes-platform/aes/internal/repository"
)

func TestCompat(t *testing.T) {
	c := export.Compat("cursor")
	if !c.Supported || c.Compat != "supported" {
		t.Fatalf("cursor compat = %+v", c)
	}
	c = export.Compat("claude")
	if c.Supported || c.Compat != "unsupported" {
		t.Fatalf("claude compat = %+v", c)
	}
}

func TestRenderCursor(t *testing.T) {
	pkg := repository.Artifact{
		Name: "demo-pkg", Type: repository.TypePackage, Version: "1.0.0",
		Status:  repository.StatusPublished,
		Content: map[string]any{"catalog_kind": "package", "changelog": "v1"},
	}
	atoms := []catalog.ResolvedAtom{
		{
			Pin: catalog.PackagePin{Kind: "rule", ID: "style", Version: "1.0.0"},
			Artifact: repository.Artifact{
				ID: "r1", Name: "style", Type: repository.TypeRule, Version: "1.0.0",
				Status: repository.StatusPublished, ContentHash: "hash-rule",
				Description: "style rule",
				Content: map[string]any{
					"body": "Be concise.", "always_apply": true, "globs": []any{"**/*.go"},
					"catalog_kind": "rule",
				},
			},
		},
		{
			Pin: catalog.PackagePin{Kind: "skill", ID: "review", Version: "1.0.0"},
			Artifact: repository.Artifact{
				ID: "s1", Name: "review", Type: repository.TypeSkill, Version: "1.0.0",
				Status: repository.StatusPublished, ContentHash: "hash-skill", Description: "Review a diff",
				Content: map[string]any{
					"front_matter": map[string]any{"name": "review"},
					"body":         "Review carefully.",
					"catalog_kind": "skill",
				},
			},
		},
		{
			Pin: catalog.PackagePin{Kind: "prompt", ID: "summarize", Version: "1.0.0"},
			Artifact: repository.Artifact{
				ID: "p1", Name: "summarize", Type: repository.TypePrompt, Version: "1.0.0",
				Status: repository.StatusPublished, ContentHash: "hash-prompt", Description: "Summarize a diff",
				Content: map[string]any{"body": "Summarize the diff.", "catalog_kind": "prompt"},
			},
		},
		{
			Pin: catalog.PackagePin{Kind: "tool", ID: "fetch", Version: "0.2.0"},
			Artifact: repository.Artifact{
				ID: "t1", Name: "fetch", Type: repository.TypeTool, Version: "0.2.0",
				Status: repository.StatusDraft, ContentHash: "hash-tool",
				Content: map[string]any{
					"backend": "mcp", "mcp_source": "fixture", "mcp_tool": "fetch",
					"catalog_kind": "tool",
				},
			},
		},
		{
			ChangeID: "catalog-collections-export",
			Role:     "proposal",
			Pin:      catalog.PackagePin{Kind: "openspec_change", ID: "catalog-collections-export"},
			Artifact: repository.Artifact{
				ID: "a1", Name: "proposal", Type: repository.TypePrompt, Version: "1.0.0",
				Status: repository.StatusPublished, ContentHash: "hash-prop",
				Content: map[string]any{
					"body": "# Proposal\n", "catalog_kind": "openspec_document", "role": "proposal",
				},
			},
		},
	}
	snap := catalog.NewSnapshot(pkg, atoms)
	files, err := export.RenderCursor(snap)
	if err != nil {
		t.Fatal(err)
	}
	wantPaths := []string{
		".cursor/rules/style.mdc",
		".cursor/skills/review/SKILL.md",
		".cursor/commands/summarize.md",
		".cursor/mcp.json",
		"openspec/changes/catalog-collections-export/proposal.md",
		"harness.lock",
	}
	for _, p := range wantPaths {
		if _, ok := files[p]; !ok {
			t.Fatalf("missing file %s; got %v", p, keys(files))
		}
	}
	if !strings.Contains(string(files[".cursor/rules/style.mdc"]), "alwaysApply: true") {
		t.Fatalf("rule mdc = %s", files[".cursor/rules/style.mdc"])
	}
	var lock map[string]any
	if err := json.Unmarshal(files["harness.lock"], &lock); err != nil {
		t.Fatal(err)
	}
	if lock["package"] != "demo-pkg" || lock["target"] != "cursor" {
		t.Fatalf("lock = %+v", lock)
	}
	if dig, _ := lock["digest"].(string); dig != snap.Digest {
		t.Fatalf("digest = %v, want %s", lock["digest"], snap.Digest)
	}

	files2, err := export.RenderCursor(snap)
	if err != nil {
		t.Fatal(err)
	}
	var lock2 map[string]any
	if err := json.Unmarshal(files2["harness.lock"], &lock2); err != nil {
		t.Fatal(err)
	}
	if lock["digest"] != lock2["digest"] {
		t.Fatalf("digest drift: %v vs %v", lock["digest"], lock2["digest"])
	}
}

func keys(m map[string][]byte) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	return out
}

func TestRender_AliasAndAgentsMD(t *testing.T) {
	pkg := repository.Artifact{
		Name: "frontend-harness", Type: repository.TypePackage, Version: "0.1.0",
		Status: repository.StatusPublished, Description: "Frontend preset",
		Content: map[string]any{"catalog_kind": "package"},
	}
	atoms := []catalog.ResolvedAtom{
		{
			// Catalog name carries a source prefix; the package ships it as `review`.
			Pin: catalog.PackagePin{Kind: "skill", ID: "dsc-review", Version: "0.1.0", Alias: "review"},
			Artifact: repository.Artifact{
				ID: "s1", Name: "dsc-review", Type: repository.TypeSkill, Version: "0.1.0",
				Status: repository.StatusPublished, ContentHash: "h1", Description: "Review a diff",
				Content: map[string]any{"body": "Review.", "catalog_kind": "skill"},
			},
		},
		{
			Pin: catalog.PackagePin{Kind: "prompt", ID: "dsc-reviewer", Version: "0.1.0", Alias: "reviewer"},
			Artifact: repository.Artifact{
				ID: "p1", Name: "dsc-reviewer", Type: repository.TypePrompt, Version: "0.1.0",
				Status: repository.StatusPublished, ContentHash: "h2", Description: "Reviewer agent",
				Content: map[string]any{"body": "You review.", "delivery": "agent", "catalog_kind": "prompt"},
			},
		},
		{
			Pin: catalog.PackagePin{Kind: "prompt", ID: "frontend-agents", Version: "0.1.0", Role: catalog.PinRoleAgentsMD},
			Artifact: repository.Artifact{
				ID: "p2", Name: "frontend-agents", Type: repository.TypePrompt, Version: "0.1.0",
				Status: repository.StatusPublished, ContentHash: "h3", Description: "Root instructions",
				Content: map[string]any{
					"body":         "---\nmodel: gpt\n---\n# Frontend harness\n\nUse the review skill first.\n",
					"catalog_kind": "prompt",
				},
			},
		},
	}
	snap := catalog.NewSnapshot(pkg, atoms)
	bundle, err := export.RenderCursorPlugin(snap)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"skills/review/SKILL.md", "agents/reviewer.md", "AGENTS.md"} {
		if _, ok := bundle[want]; !ok {
			t.Errorf("missing %s in %v", want, keys(bundle))
		}
	}
	for _, absent := range []string{"skills/dsc-review/SKILL.md", "agents/dsc-reviewer.md", "commands/frontend-agents.md", "agents/frontend-agents.md"} {
		if _, ok := bundle[absent]; ok {
			t.Errorf("unexpected %s", absent)
		}
	}
	if got := string(bundle["AGENTS.md"]); got != "# Frontend harness\n\nUse the review skill first.\n" {
		t.Errorf("AGENTS.md must be plain markdown without front matter, got %q", got)
	}
	if !strings.Contains(string(bundle["skills/review/SKILL.md"]), "name: review\n") {
		t.Errorf("skill front matter must use the alias: %s", bundle["skills/review/SKILL.md"])
	}
	var lock struct {
		Atoms []struct {
			Name  string   `json:"name"`
			Files []string `json:"files"`
		} `json:"atoms"`
	}
	if err := json.Unmarshal(bundle["harness.lock"], &lock); err != nil {
		t.Fatal(err)
	}
	if lock.Atoms[2].Name != "frontend-agents" || lock.Atoms[2].Files[0] != "AGENTS.md" {
		t.Errorf("lock must map the agents-md pin to AGENTS.md: %+v", lock.Atoms)
	}
}

func TestParsePackageContent_PinRules(t *testing.T) {
	_, err := catalog.ParsePackageContent(map[string]any{
		"pins": []any{
			map[string]any{"kind": "skill", "id": "a", "role": "agents-md"},
		},
	})
	if err == nil || !strings.Contains(err.Error(), "requires a prompt") {
		t.Errorf("agents-md on a skill must fail, got %v", err)
	}
	_, err = catalog.ParsePackageContent(map[string]any{
		"pins": []any{
			map[string]any{"kind": "prompt", "id": "a", "role": "agents-md"},
			map[string]any{"kind": "prompt", "id": "b", "role": "agents-md"},
		},
	})
	if err == nil || !strings.Contains(err.Error(), "at most one") {
		t.Errorf("two agents-md pins must fail, got %v", err)
	}
	_, err = catalog.ParsePackageContent(map[string]any{
		"pins": []any{map[string]any{"kind": "skill", "id": "a", "alias": "Bad Name"}},
	})
	if err == nil || !strings.Contains(err.Error(), "alias") {
		t.Errorf("invalid alias must fail, got %v", err)
	}
}
