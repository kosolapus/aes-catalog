package catalog_test

import (
	"context"
	"errors"
	"testing"

	"github.com/aes-platform/aes/internal/catalog"
	"github.com/aes-platform/aes/internal/repository"
)

func approvedRule(id, name, version string) repository.Artifact {
	return repository.Artifact{
		ID: id, Name: name, Type: repository.TypeRule,
		Status: repository.StatusApproved, Version: version,
		Content: map[string]any{"body": "b", "catalog_kind": "rule"},
	}
}

func packageWith(pins ...any) repository.Artifact {
	return repository.Artifact{
		ID: "99999999-9999-9999-9999-999999999999", Name: "pkg",
		Type: repository.TypePackage, Status: repository.StatusApproved, Version: "1.0.0",
		Content: map[string]any{"catalog_kind": "package", "pins": pins},
	}
}

func TestResolvePackageRejectsNonPackage(t *testing.T) {
	art := approvedRule("r1", "style", "1.0.0")
	_, err := catalog.ResolvePackage(context.Background(), newMem(art), art)
	if !errors.Is(err, catalog.ErrNotPackage) {
		t.Fatalf("err = %v, want ErrNotPackage", err)
	}
}

func TestResolvePackageWithoutPins(t *testing.T) {
	atoms, err := catalog.ResolvePackage(context.Background(), newMem(), packageWith())
	if err != nil {
		t.Fatal(err)
	}
	if len(atoms) != 0 {
		t.Fatalf("atoms = %d, want 0", len(atoms))
	}
}

func TestResolvePackagePinShorthand(t *testing.T) {
	store := newMem(approvedRule("r1", "style", "1.0.0"))
	atoms, err := catalog.ResolvePackage(context.Background(), store, packageWith("rule:style@1.0.0"))
	if err != nil {
		t.Fatal(err)
	}
	if len(atoms) != 1 || atoms[0].Artifact.Name != "style" {
		t.Fatalf("atoms = %+v", atoms)
	}
}

func TestResolvePackageResolvesByID(t *testing.T) {
	id := "11111111-2222-3333-4444-555555555555"
	store := newMem(approvedRule(id, "style", "1.0.0"))
	delete(store.byName, "style") // only the id lookup can succeed
	atoms, err := catalog.ResolvePackage(context.Background(), store, packageWith("rule:"+id))
	if err != nil {
		t.Fatal(err)
	}
	if len(atoms) != 1 || atoms[0].Artifact.ID != id {
		t.Fatalf("atoms = %+v", atoms)
	}
}

func TestResolvePackageRejects(t *testing.T) {
	store := newMem(
		approvedRule("r1", "style", "1.0.0"),
		repository.Artifact{
			ID: "p1", Name: "inner", Type: repository.TypePackage,
			Status: repository.StatusApproved, Version: "1.0.0",
			Content: map[string]any{"catalog_kind": "package"},
		},
	)
	cases := []struct {
		name string
		pin  any
	}{
		{"version mismatch", "rule:style@2.0.0"},
		{"kind mismatch", "prompt:style@1.0.0"},
		{"nested package", "package:inner@1.0.0"},
		{"unknown kind", "widget:style@1.0.0"},
		{"missing artifact", "rule:absent@1.0.0"},
		{"missing kind", map[string]any{"id": "style"}},
		{"missing id", map[string]any{"kind": "rule"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := catalog.ResolvePackage(context.Background(), store, packageWith(tc.pin)); err == nil {
				t.Fatalf("pin %v accepted", tc.pin)
			}
		})
	}
}

func TestResolvePackageAllowsExperimentalTools(t *testing.T) {
	store := newMem(repository.Artifact{
		ID: "t1", Name: "fetch", Type: repository.TypeTool,
		Status: repository.StatusExperimental, Version: "0.2.0",
		Content: map[string]any{"backend": "mcp", "mcp_source": "fixture", "catalog_kind": "tool"},
	})
	pkg := packageWith("tool:fetch@0.2.0")

	atoms, err := catalog.ResolvePackage(context.Background(), store, pkg)
	if err != nil {
		t.Fatal(err)
	}
	if len(atoms) != 1 {
		t.Fatalf("atoms = %d, want 1", len(atoms))
	}
	if _, err := catalog.ResolvePackage(context.Background(), store, pkg,
		catalog.ResolveOptions{ApprovedOnly: true}); err == nil {
		t.Fatal("experimental tool accepted under ApprovedOnly")
	}
}

func TestResolvePackageApprovedOnlyKeepsApprovedTools(t *testing.T) {
	store := newMem(repository.Artifact{
		ID: "t1", Name: "fetch", Type: repository.TypeTool,
		Status: repository.StatusApproved, Version: "1.0.0",
		Content: map[string]any{"backend": "mcp", "mcp_source": "fixture", "catalog_kind": "tool"},
	})
	atoms, err := catalog.ResolvePackage(context.Background(), store, packageWith("tool:fetch@1.0.0"),
		catalog.ResolveOptions{ApprovedOnly: true})
	if err != nil {
		t.Fatal(err)
	}
	if len(atoms) != 1 {
		t.Fatalf("atoms = %d, want 1", len(atoms))
	}
}

func TestResolvePackageOpenSpecRequiresDocuments(t *testing.T) {
	store := newMem(repository.Artifact{
		ID: "c1", Name: "change", Type: repository.TypeOpenSpecChange,
		Status: repository.StatusApproved, Version: "1.0.0",
		Content: map[string]any{"catalog_kind": "openspec_change", "change_id": "change"},
	})
	if _, err := catalog.ResolvePackage(context.Background(), store, packageWith("openspec_change:change@1.0.0")); err == nil {
		t.Fatal("empty change accepted")
	}
}

func TestSnapshotDigestStableAcrossPinOrder(t *testing.T) {
	store := newMem(
		approvedRule("r1", "style", "1.0.0"),
		approvedRule("r2", "naming", "1.0.0"),
	)
	ctx := context.Background()
	forward := packageWith("rule:style@1.0.0", "rule:naming@1.0.0")
	reverse := packageWith("rule:naming@1.0.0", "rule:style@1.0.0")

	a, err := catalog.ResolvePackage(ctx, store, forward)
	if err != nil {
		t.Fatal(err)
	}
	b, err := catalog.ResolvePackage(ctx, store, reverse)
	if err != nil {
		t.Fatal(err)
	}
	first := catalog.NewSnapshot(forward, a)
	second := catalog.NewSnapshot(reverse, b)
	if first.Digest != second.Digest {
		t.Fatalf("digest depends on pin order: %s vs %s", first.Digest, second.Digest)
	}
	if got := first.ByType(repository.TypeRule); len(got) != 2 {
		t.Fatalf("ByType(rule) = %d, want 2", len(got))
	}
}

func TestSlug(t *testing.T) {
	cases := map[string]string{
		"Style Guide":   "style-guide",
		"demo__search":  "demo__search",
		"a/b":           "a-b",
		"--":            "unnamed",
		"MiXeD.Case-01": "mixed.case-01",
	}
	for in, want := range cases {
		if got := catalog.Slug(in); got != want {
			t.Errorf("Slug(%q) = %q, want %q", in, got, want)
		}
	}
}
