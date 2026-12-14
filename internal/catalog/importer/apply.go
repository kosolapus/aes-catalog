package importer

import (
	"archive/zip"
	"context"
	"errors"
	"fmt"
	"io"
	"path"
	"strings"

	"github.com/aes-platform/aes/internal/catalog"
	"github.com/aes-platform/aes/internal/repository"
)

// Writer is the store surface the importer needs; *repository.Store
// satisfies it.
type Writer interface {
	GetByName(ctx context.Context, name string) (repository.Artifact, error)
	Upsert(ctx context.Context, a repository.Artifact, opts ...repository.UpsertOptions) (repository.Artifact, error)
}

// Actions reported per artifact.
const (
	ActionCreate    = "create"
	ActionUpdate    = "update"
	ActionUnchanged = "unchanged"
)

// Result is one written (or planned) artifact.
type Result struct {
	Name       string `json:"name"`
	Kind       string `json:"kind"`
	Action     string `json:"action"`
	ID         string `json:"id,omitempty"`
	Version    string `json:"version,omitempty"`
	SourcePath string `json:"source_path,omitempty"`
}

// PackageResult is the package written for one plugin.
type PackageResult struct {
	Name    string   `json:"name"`
	Action  string   `json:"action"`
	ID      string   `json:"id,omitempty"`
	Version string   `json:"version,omitempty"`
	Pins    []string `json:"pins"`
	Items   []Result `json:"items"`
}

// Report summarises an import run.
type Report struct {
	Format   string          `json:"format"`
	DryRun   bool            `json:"dry_run"`
	Packages []PackageResult `json:"packages"`
	Warnings []string        `json:"warnings,omitempty"`
}

// MaxZipBytes bounds the uncompressed size accepted from an archive.
const MaxZipBytes = 64 << 20

// FromZip reads every regular file of a zip archive into memory.
func FromZip(r io.ReaderAt, size int64) (map[string][]byte, error) {
	zr, err := zip.NewReader(r, size)
	if err != nil {
		return nil, fmt.Errorf("read zip: %w", err)
	}
	files := map[string][]byte{}
	var total int64
	for _, f := range zr.File {
		if f.FileInfo().IsDir() {
			continue
		}
		name := path.Clean(strings.ReplaceAll(f.Name, "\\", "/"))
		if strings.HasPrefix(name, "../") || strings.HasPrefix(name, "/") || name == "." {
			return nil, fmt.Errorf("zip entry %q escapes the archive root", f.Name)
		}
		if strings.HasPrefix(name, "__MACOSX/") || path.Base(name) == ".DS_Store" {
			continue
		}
		total += int64(f.UncompressedSize64)
		if total > MaxZipBytes {
			return nil, fmt.Errorf("zip exceeds %d bytes uncompressed", MaxZipBytes)
		}
		rc, err := f.Open()
		if err != nil {
			return nil, fmt.Errorf("open %s: %w", f.Name, err)
		}
		raw, err := io.ReadAll(io.LimitReader(rc, MaxZipBytes))
		_ = rc.Close()
		if err != nil {
			return nil, fmt.Errorf("read %s: %w", f.Name, err)
		}
		files[name] = raw
	}
	if len(files) == 0 {
		return nil, errors.New("zip archive is empty")
	}
	return files, nil
}

// Apply writes the plan: every atom is upserted (drafts for new content,
// unchanged rows are left alone) and each plugin becomes a package pinning
// the exact resulting versions. With dryRun nothing is written and the
// report shows what would happen.
func Apply(ctx context.Context, w Writer, plan Plan, opts Options, dryRun bool) (Report, error) {
	rep := Report{Format: plan.Format, DryRun: dryRun, Warnings: plan.Warnings}
	for _, plug := range plan.Plugins {
		pr, err := applyPlugin(ctx, w, plug, opts, dryRun)
		if err != nil {
			return Report{}, err
		}
		rep.Packages = append(rep.Packages, pr)
	}
	return rep, nil
}

func applyPlugin(ctx context.Context, w Writer, plug PluginPlan, opts Options, dryRun bool) (PackageResult, error) {
	pkgName := firstNonEmpty(plug.Name, opts.PackageName)
	if pkgName == "" {
		return PackageResult{}, errors.New("package name is required: pass one or include a plugin manifest")
	}
	pkgName = catalog.PluginName(pkgName)
	out := PackageResult{Name: pkgName}
	pins := make([]catalog.PackagePin, 0, len(plug.Items))

	for _, it := range plug.Items {
		it.Artifact.OntologyRefs = union(it.Artifact.OntologyRefs, opts.OntologyRefs)
		if opts.Actor != "" {
			it.Artifact.Provenance.CreatedBy = opts.Actor
		}
		res, pin, err := applyItem(ctx, w, it, dryRun)
		if err != nil {
			return PackageResult{}, fmt.Errorf("%s: %w", it.SourcePath, err)
		}
		out.Items = append(out.Items, res)
		if it.Unpinned {
			continue
		}
		pins = append(pins, pin)
		out.Pins = append(out.Pins, pin.String())
	}

	content, err := catalog.Encode(catalog.PackageContent{
		Pins:        pins,
		Changelog:   "Imported from " + firstNonEmpty(plug.Root, "archive root") + " (" + firstNonEmpty(plug.Version, "unversioned") + ")",
		CatalogKind: catalog.KindPackage,
	})
	if err != nil {
		return PackageResult{}, err
	}
	pkg := repository.Artifact{
		Name:         pkgName,
		Type:         repository.TypePackage,
		Status:       repository.StatusDraft,
		RiskLevel:    repository.RiskLow,
		Version:      plug.Version,
		Description:  truncate(firstNonEmpty(plug.Description, "Imported set "+pkgName), 400),
		OntologyRefs: append([]string{"kind.package"}, opts.OntologyRefs...),
		Content:      content,
	}
	pkg.Provenance.CreatedBy = firstNonEmpty(opts.Actor, "import")

	existing, err := w.GetByName(ctx, pkgName)
	switch {
	case errors.Is(err, repository.ErrNotFound):
		out.Action = ActionCreate
	case err != nil:
		return PackageResult{}, err
	default:
		out.ID, out.Version = existing.ID, existing.Version
		if existing.ContentHash == repository.ContentHash(content) {
			out.Action = ActionUnchanged
			return out, nil
		}
		out.Action = ActionUpdate
		// A re-import must never bump onto an unrelated version line.
		pkg.Version = ""
	}
	if dryRun {
		return out, nil
	}
	saved, err := w.Upsert(ctx, pkg)
	if err != nil {
		return PackageResult{}, fmt.Errorf("package %s: %w", pkgName, err)
	}
	out.ID, out.Version = saved.ID, saved.Version
	return out, nil
}

func applyItem(ctx context.Context, w Writer, it Item, dryRun bool) (Result, catalog.PackagePin, error) {
	res := Result{Name: it.Artifact.Name, Kind: it.Kind, SourcePath: it.SourcePath}
	pin := catalog.PackagePin{Kind: it.Kind, ID: it.Artifact.Name, Alias: it.Alias, Role: it.PinRole}
	existing, err := w.GetByName(ctx, it.Artifact.Name)
	switch {
	case errors.Is(err, repository.ErrNotFound):
		res.Action = ActionCreate
		res.Version = "0.1.0"
	case err != nil:
		return Result{}, pin, err
	case existing.ContentHash == repository.ContentHash(it.Artifact.Content):
		res.Action, res.ID, res.Version = ActionUnchanged, existing.ID, existing.Version
		pin.Version = existing.Version
		return res, pin, nil
	default:
		res.Action, res.ID = ActionUpdate, existing.ID
		next, err := repository.NextVersion(existing.Version, repository.BumpMinor)
		if err != nil {
			return Result{}, pin, err
		}
		res.Version = next
		if existing.Type != it.Artifact.Type {
			return Result{}, pin, fmt.Errorf("existing artifact %s is a %s, file is a %s", it.Artifact.Name, existing.Type, it.Artifact.Type)
		}
		// Re-imports keep operator tagging and risk; only content, description
		// and status (back to draft for re-review) change.
		it.Artifact.OntologyRefs = union(existing.OntologyRefs, it.Artifact.OntologyRefs)
		it.Artifact.RiskLevel = existing.RiskLevel
	}
	pin.Version = res.Version
	if dryRun {
		return res, pin, nil
	}
	saved, err := w.Upsert(ctx, it.Artifact)
	if err != nil {
		return Result{}, pin, err
	}
	res.ID, res.Version = saved.ID, saved.Version
	pin.Version = saved.Version
	return res, pin, nil
}

func union(a, b []string) []string {
	seen := map[string]bool{}
	out := make([]string, 0, len(a)+len(b))
	for _, s := range append(append([]string{}, a...), b...) {
		if !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	return out
}
