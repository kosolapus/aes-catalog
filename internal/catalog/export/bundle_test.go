package export_test

import (
	"archive/zip"
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/aes-platform/aes/internal/catalog"
	"github.com/aes-platform/aes/internal/catalog/export"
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

func approvedRule() repository.Artifact {
	return repository.Artifact{
		ID: "11111111-1111-1111-1111-111111111111", Name: "style",
		Type: repository.TypeRule, Status: repository.StatusPublished, Version: "1.0.0",
		ContentHash: "hash-rule", Description: "House style",
		Content: map[string]any{"body": "Be concise.", "always_apply": true, "catalog_kind": "rule"},
	}
}

func emptyPkg() repository.Artifact {
	return repository.Artifact{
		ID: "pkg-empty", Name: "pkg-empty", Type: repository.TypePackage,
		Status: repository.StatusPublished, Version: "0.1.0",
		Content: map[string]any{"catalog_kind": "package", "pins": []any{}},
	}
}

func TestResolveAndRender_ZeroPins_WritesLockOnly(t *testing.T) {
	pkg := emptyPkg()
	store := newMem(pkg)
	bundle, snap, err := export.ResolveAndRender(context.Background(), store, pkg, export.TargetCursor, catalog.ResolveOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if snap.Name != "pkg-empty" {
		t.Fatalf("snap.Name = %s", snap.Name)
	}
	if _, ok := bundle[export.LockFile]; !ok {
		t.Fatal("expected harness.lock")
	}
	if len(bundle) != 1 {
		t.Fatalf("files = %d, want lock only", len(bundle))
	}
}

func TestResolveAndRender_OneRule_IncludesRuleBody(t *testing.T) {
	rule := approvedRule()
	pkg := repository.Artifact{
		ID: "pkg-one", Name: "pkg-one", Type: repository.TypePackage,
		Status: repository.StatusPublished, Version: "1.0.0",
		Content: map[string]any{
			"catalog_kind": "package",
			"pins":         []any{"rule:style@1.0.0"},
		},
	}
	store := newMem(rule, pkg)
	bundle, _, err := export.ResolveAndRender(context.Background(), store, pkg, export.TargetCursor, catalog.ResolveOptions{})
	if err != nil {
		t.Fatal(err)
	}
	found := ""
	for path, raw := range bundle {
		if strings.HasPrefix(path, ".cursor/rules/") && strings.Contains(string(raw), "Be concise.") {
			found = path
		}
	}
	if found == "" {
		t.Fatalf("rule body missing in bundle keys %v", export.SortedPaths(bundle))
	}
	man := export.NewManifest(catalog.NewSnapshot(pkg, nil), export.TargetCursor, bundle)
	if man.Files[found] == "" {
		t.Fatal("manifest dropped rule file")
	}
}

func TestResolveAndRender_UnsupportedTarget(t *testing.T) {
	pkg := emptyPkg()
	_, _, err := export.ResolveAndRender(context.Background(), newMem(pkg), pkg, "claude", catalog.ResolveOptions{})
	if err == nil {
		t.Fatal("expected unsupported target")
	}
}

func TestResolveAndRender_RejectsNonPackage(t *testing.T) {
	art := approvedRule()
	_, _, err := export.ResolveAndRender(context.Background(), newMem(art), art, export.TargetCursor, catalog.ResolveOptions{})
	if err == nil {
		t.Fatal("expected non-package error")
	}
}

func TestWriteZip_ContainsRenderedPaths(t *testing.T) {
	bundle := export.Bundle{
		".cursor/rules/style.mdc": []byte("Be concise."),
		export.LockFile:           []byte(`{"package":"pkg-one"}`),
	}
	var buf bytes.Buffer
	if err := export.WriteZip(&buf, bundle); err != nil {
		t.Fatal(err)
	}
	zr, err := zip.NewReader(bytes.NewReader(buf.Bytes()), int64(buf.Len()))
	if err != nil {
		t.Fatal(err)
	}
	if len(zr.File) != 2 {
		t.Fatalf("zip entries = %d", len(zr.File))
	}
}
