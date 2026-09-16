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
		Status:  repository.StatusApproved,
		Content: map[string]any{"catalog_kind": "package", "changelog": "v1"},
	}
	atoms := []catalog.ResolvedAtom{
		{
			Pin: catalog.PackagePin{Kind: "rule", ID: "style", Version: "1.0.0"},
			Artifact: repository.Artifact{
				ID: "r1", Name: "style", Type: repository.TypeRule, Version: "1.0.0",
				Status: repository.StatusApproved, ContentHash: "hash-rule",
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
				Status: repository.StatusApproved, ContentHash: "hash-skill",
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
				Status: repository.StatusApproved, ContentHash: "hash-prompt",
				Content: map[string]any{"body": "Summarize the diff.", "catalog_kind": "prompt"},
			},
		},
		{
			Pin: catalog.PackagePin{Kind: "tool", ID: "fetch", Version: "0.2.0"},
			Artifact: repository.Artifact{
				ID: "t1", Name: "fetch", Type: repository.TypeTool, Version: "0.2.0",
				Status: repository.StatusExperimental, ContentHash: "hash-tool",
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
				Status: repository.StatusApproved, ContentHash: "hash-prop",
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
		".cursor/prompts/summarize.md",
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
