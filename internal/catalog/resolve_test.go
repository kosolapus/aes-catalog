package catalog_test

import (
	"context"
	"errors"
	"testing"

	"github.com/aes-platform/aes/internal/catalog"
	"github.com/aes-platform/aes/internal/repository"
)

type memStore struct {
	byID   map[string]repository.Artifact
	byName map[string]repository.Artifact
}

func (m *memStore) Get(_ context.Context, id string) (repository.Artifact, error) {
	a, ok := m.byID[id]
	if !ok {
		return repository.Artifact{}, repository.ErrNotFound
	}
	return a, nil
}

func (m *memStore) GetByName(_ context.Context, name string) (repository.Artifact, error) {
	a, ok := m.byName[name]
	if !ok {
		return repository.Artifact{}, repository.ErrNotFound
	}
	return a, nil
}

func newMem(arts ...repository.Artifact) *memStore {
	m := &memStore{byID: map[string]repository.Artifact{}, byName: map[string]repository.Artifact{}}
	for _, a := range arts {
		m.byID[a.ID] = a
		m.byName[a.Name] = a
	}
	return m
}

func TestResolvePackageFlatPins(t *testing.T) {
	store := newMem(
		repository.Artifact{
			ID: "11111111-1111-1111-1111-111111111111", Name: "style", Type: repository.TypeRule,
			Status: repository.StatusPublished, Version: "1.0.0",
			Content: map[string]any{"body": "be concise", "always_apply": true, "catalog_kind": "rule"},
		},
		repository.Artifact{
			ID: "22222222-2222-2222-2222-222222222222", Name: "fetch", Type: repository.TypeTool,
			Status: repository.StatusPublished, Version: "0.2.0",
			Content: map[string]any{"backend": "mcp", "mcp_source": "https://mcp.example", "mcp_tool": "fetch", "catalog_kind": "tool"},
		},
		repository.Artifact{
			ID: "33333333-3333-3333-3333-333333333333", Name: "draft-skill", Type: repository.TypeSkill,
			Status: repository.StatusDraft, Version: "0.1.0",
			Content: map[string]any{"body": "nope", "catalog_kind": "skill"},
		},
	)
	pkg := repository.Artifact{
		ID: "44444444-4444-4444-4444-444444444444", Name: "demo-pkg", Type: repository.TypePackage,
		Status: repository.StatusPublished, Version: "1.0.0",
		Content: map[string]any{
			"catalog_kind": "package",
			"pins": []any{
				map[string]any{"kind": "rule", "id": "style", "version": "1.0.0"},
				map[string]any{"kind": "tool", "id": "fetch", "version": "0.2.0"},
			},
		},
	}
	atoms, err := catalog.ResolvePackage(context.Background(), store, pkg)
	if err != nil {
		t.Fatal(err)
	}
	if len(atoms) != 2 {
		t.Fatalf("atoms = %d, want 2", len(atoms))
	}

	pkg.Content = map[string]any{
		"catalog_kind": "package",
		"pins": []any{
			map[string]any{"kind": "skill", "id": "draft-skill", "version": "0.1.0"},
		},
	}
	if _, err := catalog.ResolvePackage(context.Background(), store, pkg); err == nil {
		t.Fatal("expected error for draft skill pin")
	}
}

func TestResolvePackageExpandsOpenSpec(t *testing.T) {
	store := newMem(
		repository.Artifact{
			ID: "aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa", Name: "catalog-collections-export",
			Type: repository.TypeOpenSpecChange, Status: repository.StatusPublished, Version: "1.0.0",
			Content: map[string]any{
				"catalog_kind": "openspec_change",
				"change_id":    "catalog-collections-export",
				"artifacts": []any{
					map[string]any{"role": "proposal", "artifact_id": "proposal-doc"},
					map[string]any{"role": "design", "artifact_id": "design-doc"},
				},
			},
		},
		repository.Artifact{
			ID: "bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbbbbb", Name: "proposal-doc",
			Type: repository.TypePrompt, Status: repository.StatusPublished, Version: "1.0.0",
			Content: map[string]any{
				"catalog_kind": "openspec_document", "role": "proposal", "body": "# Proposal\n",
			},
		},
		repository.Artifact{
			ID: "cccccccc-cccc-cccc-cccc-cccccccccccc", Name: "design-doc",
			Type: repository.TypePrompt, Status: repository.StatusPublished, Version: "1.0.0",
			Content: map[string]any{
				"catalog_kind": "openspec_document", "role": "design", "body": "# Design\n",
			},
		},
	)
	pkg := repository.Artifact{
		Name: "pkg", Type: repository.TypePackage, Status: repository.StatusPublished,
		Content: map[string]any{
			"catalog_kind": "package",
			"pins": []any{
				map[string]any{"kind": "openspec_change", "id": "catalog-collections-export"},
			},
		},
	}
	atoms, err := catalog.ResolvePackage(context.Background(), store, pkg)
	if err != nil {
		t.Fatal(err)
	}
	if len(atoms) != 2 {
		t.Fatalf("atoms = %d, want 2", len(atoms))
	}
	for _, a := range atoms {
		if !a.IsOpenSpecDocument() || a.ChangeID != "catalog-collections-export" {
			t.Fatalf("atom = %+v", a)
		}
	}
}

func TestParsePackageContent(t *testing.T) {
	pc, err := catalog.ParsePackageContent(map[string]any{
		"changelog": "v1",
		"pins": []any{
			map[string]any{"kind": "rule", "id": "r1", "version": "1.0.0"},
		},
		"catalog_kind": "package",
	})
	if err != nil {
		t.Fatal(err)
	}
	if pc.Changelog != "v1" || len(pc.Pins) != 1 || pc.Pins[0].ID != "r1" {
		t.Fatalf("parsed = %+v", pc)
	}
}

func TestParsePin(t *testing.T) {
	p, err := catalog.ParsePin("rule:style@1.0.0")
	if err != nil {
		t.Fatal(err)
	}
	if p.Kind != "rule" || p.ID != "style" || p.Version != "1.0.0" {
		t.Fatalf("pin = %+v", p)
	}
	if _, err := catalog.ParsePin("bad"); err == nil {
		t.Fatal("expected error")
	}
	_ = errors.New("ok")
}

func TestResolveDraftsPreview(t *testing.T) {
	store := newMem(
		repository.Artifact{ID: "11111111-1111-1111-1111-111111111111", Name: "new-rule", Type: repository.TypeRule, Status: repository.StatusDraft, Version: "0.1.0",
			ContentHash: "abc", Content: map[string]any{"catalog_kind": "rule", "body": "x"}},
	)
	pkg := repository.Artifact{Name: "p", Type: repository.TypePackage, Content: map[string]any{
		"catalog_kind": "package", "pins": []any{map[string]any{"kind": "rule", "id": "new-rule"}},
	}}
	if _, err := catalog.ResolvePackage(context.Background(), store, pkg); !errors.Is(err, catalog.ErrNotDeliverable) {
		t.Fatalf("release resolution err = %v, want not deliverable", err)
	}
	atoms, err := catalog.ResolvePackage(context.Background(), store, pkg, catalog.ResolveOptions{Drafts: true})
	if err != nil || len(atoms) != 1 {
		t.Fatalf("preview: %v %v", atoms, err)
	}
}
