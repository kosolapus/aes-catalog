package export

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"path"
	"sort"
	"strings"

	"github.com/aes-platform/aes/internal/catalog"
	"github.com/aes-platform/aes/internal/repository"
)

// ErrBundleConflict is returned when two packages render the same path
// with different bytes inside one merged bundle.
var ErrBundleConflict = errors.New("bundle conflict")

// Manifest is the JSON form of a rendered package: the operator-facing set,
// not the pin list stored on the package artifact.
type Manifest struct {
	Package string            `json:"package"`
	Version string            `json:"version"`
	Digest  string            `json:"digest"`
	Target  string            `json:"target"`
	Files   map[string]string `json:"files"`
}

// ResolveAndRender expands a package into atoms and renders a harness bundle.
func ResolveAndRender(ctx context.Context, store catalog.Store, pkg repository.Artifact, target string, opts catalog.ResolveOptions) (Bundle, catalog.Snapshot, error) {
	target = NormalizeTarget(target)
	compat := Compat(target)
	if !compat.Supported {
		return nil, catalog.Snapshot{}, fmt.Errorf("%w: target %q: %s", ErrUnsupportedTarget, compat.Target, compat.Reason)
	}
	atoms, err := catalog.ResolvePackage(ctx, store, pkg, opts)
	if err != nil {
		return nil, catalog.Snapshot{}, err
	}
	snap := catalog.NewSnapshot(pkg, atoms)
	bundle, err := Render(target, snap)
	if err != nil {
		return nil, catalog.Snapshot{}, err
	}
	return bundle, snap, nil
}

// RenderRelease renders a published release: every atom at its frozen
// revision.
func RenderRelease(ctx context.Context, store catalog.Store, rel catalog.Release, target string) (Bundle, catalog.Snapshot, error) {
	target = NormalizeTarget(target)
	if compat := Compat(target); !compat.Supported {
		return nil, catalog.Snapshot{}, fmt.Errorf("%w: target %q: %s", ErrUnsupportedTarget, compat.Target, compat.Reason)
	}
	atoms, err := catalog.LoadRelease(ctx, store, rel)
	if err != nil {
		return nil, catalog.Snapshot{}, err
	}
	snap := catalog.ReleaseSnapshot(rel, atoms)
	bundle, err := Render(target, snap)
	if err != nil {
		return nil, catalog.Snapshot{}, err
	}
	return bundle, snap, nil
}

// PackageLister finds packages by ontology reference; *repository.Store
// satisfies it through List.
type PackageLister interface {
	catalog.Store
	List(ctx context.Context, f repository.ListFilter) ([]repository.Artifact, error)
}

// RefExport is a bundle assembled from every approved package tagged with
// one ontology reference (a role, a domain, a project).
type RefExport struct {
	Ref      string
	Target   string
	Packages []catalog.Snapshot
	Bundle   Bundle
}

// ResolveAndRenderRef renders all approved packages carrying ref into one
// bundle. For the plugin target that is a Cursor multi-plugin repository
// with `.cursor-plugin/marketplace.json`; for the workspace target the
// `.cursor/` trees are merged and conflicting paths are rejected.
func ResolveAndRenderRef(ctx context.Context, store PackageLister, ref, target string, opts catalog.ResolveOptions) (RefExport, error) {
	target = NormalizeTarget(target)
	if compat := Compat(target); !compat.Supported {
		return RefExport{}, fmt.Errorf("%w: target %q: %s", ErrUnsupportedTarget, compat.Target, compat.Reason)
	}
	ref = strings.TrimSpace(ref)
	if ref == "" {
		return RefExport{}, errors.New("ref is required")
	}
	all, err := store.List(ctx, repository.ListFilter{
		Type: repository.TypePackage, OntologyRef: ref, Limit: 500,
	})
	if err != nil {
		return RefExport{}, err
	}
	var pkgs []repository.Artifact
	for _, p := range all {
		if p.Status == repository.StatusPublished || (p.Status == repository.StatusDraft && p.PublishedHash != "") {
			pkgs = append(pkgs, p)
		}
	}
	if len(pkgs) == 0 {
		return RefExport{}, fmt.Errorf("%w: no published packages tagged %q", repository.ErrNotFound, ref)
	}
	sort.Slice(pkgs, func(i, j int) bool { return pkgs[i].Name < pkgs[j].Name })

	out := RefExport{Ref: ref, Target: target, Bundle: Bundle{}}
	var entries []map[string]any
	for _, pkg := range pkgs {
		bundle, snap, err := ResolveAndRender(ctx, store, pkg, target, opts)
		if err != nil {
			return RefExport{}, fmt.Errorf("package %s: %w", pkg.Name, err)
		}
		out.Packages = append(out.Packages, snap)
		switch target {
		case TargetCursorPlugin:
			dir := catalog.PluginName(snap.Name)
			for rel, raw := range bundle {
				out.Bundle[path.Join(dir, rel)] = raw
			}
			entry := map[string]any{"name": dir, "source": dir, "version": snap.Version}
			if snap.Description != "" {
				entry["description"] = snap.Description
			}
			entries = append(entries, entry)
		default:
			if err := mergeInto(out.Bundle, bundle, snap.Name); err != nil {
				return RefExport{}, err
			}
		}
	}

	switch target {
	case TargetCursorPlugin:
		raw, err := marshalJSON(map[string]any{
			"name":     catalog.PluginName(ref),
			"owner":    map[string]any{"name": "AES catalog"},
			"metadata": map[string]any{"description": "Packages tagged " + ref},
			"plugins":  entries,
		})
		if err != nil {
			return RefExport{}, err
		}
		out.Bundle[MarketplaceManifest] = raw
	default:
		locks := make([]json.RawMessage, 0, len(out.Packages))
		for _, snap := range out.Packages {
			b, _, err := ResolveAndRender(ctx, store, pkgByName(pkgs, snap.Name), target, opts)
			if err != nil {
				return RefExport{}, err
			}
			locks = append(locks, json.RawMessage(bytes.TrimRight(b[LockFile], "\n")))
		}
		raw, err := marshalJSON(map[string]any{"ref": ref, "target": target, "packages": locks})
		if err != nil {
			return RefExport{}, err
		}
		out.Bundle[LockFile] = raw
	}
	return out, nil
}

func pkgByName(pkgs []repository.Artifact, name string) repository.Artifact {
	for _, p := range pkgs {
		if p.Name == name {
			return p
		}
	}
	return repository.Artifact{}
}

// mergeInto copies src files into dst, skipping per-package locks and
// rejecting paths that already hold different bytes.
func mergeInto(dst, src Bundle, owner string) error {
	for rel, raw := range src {
		if rel == LockFile {
			continue
		}
		if existing, ok := dst[rel]; ok && !bytes.Equal(existing, raw) {
			return fmt.Errorf("%w: %s rendered differently by %s", ErrBundleConflict, rel, owner)
		}
		dst[rel] = raw
	}
	return nil
}

// NewManifest copies a rendered bundle into UTF-8 path→text files.
func NewManifest(snap catalog.Snapshot, target string, bundle Bundle) Manifest {
	files := make(map[string]string, len(bundle))
	for path, raw := range bundle {
		files[path] = string(raw)
	}
	return Manifest{
		Package: snap.Name,
		Version: snap.Version,
		Digest:  snap.Digest,
		Target:  NormalizeTarget(target),
		Files:   files,
	}
}

// WriteZip writes bundle paths into a zip archive.
func WriteZip(w io.Writer, bundle Bundle) error {
	zw := zip.NewWriter(w)
	for _, rel := range SortedPaths(bundle) {
		f, err := zw.Create(rel)
		if err != nil {
			return fmt.Errorf("zip create %s: %w", rel, err)
		}
		if _, err := f.Write(bundle[rel]); err != nil {
			return fmt.Errorf("zip write %s: %w", rel, err)
		}
	}
	return zw.Close()
}

// SortedPaths returns bundle keys in stable order.
func SortedPaths(bundle Bundle) []string {
	paths := make([]string, 0, len(bundle))
	for rel := range bundle {
		paths = append(paths, rel)
	}
	sort.Strings(paths)
	return paths
}

// MarshalManifest encodes a manifest as JSON.
func MarshalManifest(m Manifest) ([]byte, error) {
	return json.Marshal(m)
}
