// Package exporthttp serves package export over REST:
//
//	GET /api/v1/artifacts/{id}/export?target=cursor-plugin|cursor&format=json|zip
//	GET /api/v1/export?ref=<ontology ref>&target=...&format=json|zip
//
// Responses are the resolved harness (files + bodies), not the pin JSON
// stored on the package artifact. Errors are RFC 9457 problem documents.
package exporthttp

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/aes-platform/aes/internal/catalog"
	"github.com/aes-platform/aes/internal/catalog/export"
	"github.com/aes-platform/aes/internal/catalog/problem"
	"github.com/aes-platform/aes/internal/repository"
)

const (
	artifactsPrefix = "/api/v1/artifacts/"
	exportSuffix    = "/export"
	refExportPath   = "/api/v1/export"
)

// RefManifest is the JSON form of a multi-package export.
type RefManifest struct {
	Ref      string            `json:"ref"`
	Target   string            `json:"target"`
	Packages []RefPackage      `json:"packages"`
	Files    map[string]string `json:"files"`
}

// RefPackage identifies one package inside a ref export.
type RefPackage struct {
	Name    string `json:"name"`
	Version string `json:"version"`
	Digest  string `json:"digest"`
}

// Handler serves package export. store must list packages for ref export;
// a plain catalog.Store is accepted and disables the ref route.
//
// releases, when given, resolves package includes and serves
// `?version=<release or range>` from a published release.
func Handler(store catalog.Store, releases ...catalog.ReleaseReader) http.Handler {
	lister, _ := store.(export.PackageLister)
	var rel catalog.ReleaseReader
	if len(releases) > 0 {
		rel = releases[0]
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			problem.Write(w, r, http.StatusMethodNotAllowed, "export is read-only: use GET")
			return
		}
		if r.URL.Path == refExportPath {
			if lister == nil {
				problem.Write(w, r, http.StatusNotImplemented, "ref export needs a listing store")
				return
			}
			serveRef(w, r, lister, rel)
			return
		}
		id, ok := artifactID(r.URL.Path)
		if !ok {
			problem.Write(w, r, http.StatusNotFound, "no export route at "+r.URL.Path)
			return
		}
		servePackage(w, r, store, rel, id)
	})
}

func servePackage(w http.ResponseWriter, r *http.Request, store catalog.Store, releases catalog.ReleaseReader, id string) {
	ctx := r.Context()
	pkg, err := lookup(ctx, store, id)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			problem.Write(w, r, http.StatusNotFound, "package "+id+" not found")
			return
		}
		problem.Write(w, r, http.StatusInternalServerError, err.Error())
		return
	}
	target := export.NormalizeTarget(r.URL.Query().Get("target"))
	var (
		bundle export.Bundle
		snap   catalog.Snapshot
	)
	if version := strings.TrimSpace(r.URL.Query().Get("version")); version != "" && releases != nil {
		var rel catalog.Release
		rel, err = releases.Match(ctx, pkg.Name, version)
		if err != nil {
			problem.Write(w, r, http.StatusNotFound, err.Error())
			return
		}
		bundle, snap, err = export.RenderRelease(ctx, store, rel, target)
	} else {
		// ?drafts=1 previews a set that has never been released; a
		// download (zip) always ships published revisions only.
		drafts := r.URL.Query().Get("drafts") == "1" && !wantZip(r)
		bundle, snap, err = export.ResolveAndRender(ctx, store, pkg, target, catalog.ResolveOptions{Releases: releases, Drafts: drafts})
	}
	if err != nil {
		problem.Write(w, r, renderStatus(err), err.Error())
		return
	}
	if wantZip(r) {
		writeZip(w, r, catalog.PluginName(snap.Name)+"-"+snap.Version+"-"+target+".zip", bundle)
		return
	}
	writeJSON(w, r, export.NewManifest(snap, target, bundle))
}

func serveRef(w http.ResponseWriter, r *http.Request, store export.PackageLister, releases catalog.ReleaseReader) {
	ref := strings.TrimSpace(r.URL.Query().Get("ref"))
	if ref == "" {
		problem.Write(w, r, http.StatusBadRequest, "query parameter `ref` is required")
		return
	}
	target := export.NormalizeTarget(r.URL.Query().Get("target"))
	out, err := export.ResolveAndRenderRef(r.Context(), store, ref, target, catalog.ResolveOptions{Releases: releases})
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			problem.Write(w, r, http.StatusNotFound, err.Error())
			return
		}
		problem.Write(w, r, renderStatus(err), err.Error())
		return
	}
	if wantZip(r) {
		writeZip(w, r, catalog.PluginName(ref)+"-"+target+".zip", out.Bundle)
		return
	}
	man := RefManifest{Ref: out.Ref, Target: out.Target, Files: make(map[string]string, len(out.Bundle))}
	for _, snap := range out.Packages {
		man.Packages = append(man.Packages, RefPackage{Name: snap.Name, Version: snap.Version, Digest: snap.Digest})
	}
	for p, raw := range out.Bundle {
		man.Files[p] = string(raw)
	}
	writeJSON(w, r, man)
}

func renderStatus(err error) int {
	switch {
	case errors.Is(err, export.ErrUnsupportedTarget), errors.Is(err, export.ErrInvalidBundle), errors.Is(err, export.ErrBundleConflict):
		return http.StatusUnprocessableEntity
	default:
		return http.StatusBadRequest
	}
}

func wantZip(r *http.Request) bool {
	if strings.EqualFold(r.URL.Query().Get("format"), "zip") {
		return true
	}
	return strings.Contains(r.Header.Get("Accept"), "application/zip")
}

func writeZip(w http.ResponseWriter, r *http.Request, filename string, bundle export.Bundle) {
	w.Header().Set("Content-Type", "application/zip")
	w.Header().Set("Content-Disposition", `attachment; filename="`+filename+`"`)
	if err := export.WriteZip(w, bundle); err != nil {
		problem.Write(w, r, http.StatusInternalServerError, err.Error())
	}
}

func writeJSON(w http.ResponseWriter, r *http.Request, v any) {
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(v); err != nil {
		problem.Write(w, r, http.StatusInternalServerError, err.Error())
	}
}

// Wrap serves export routes in front of the grpc-gateway mux.
func Wrap(next http.Handler, store catalog.Store, releases ...catalog.ReleaseReader) http.Handler {
	exportH := Handler(store, releases...)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == refExportPath {
			exportH.ServeHTTP(w, r)
			return
		}
		if _, ok := artifactID(r.URL.Path); ok {
			exportH.ServeHTTP(w, r)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func artifactID(path string) (string, bool) {
	if !strings.HasPrefix(path, artifactsPrefix) || !strings.HasSuffix(path, exportSuffix) {
		return "", false
	}
	id := strings.TrimSuffix(strings.TrimPrefix(path, artifactsPrefix), exportSuffix)
	if id == "" || strings.Contains(id, "/") {
		return "", false
	}
	return id, true
}

func lookup(ctx context.Context, store catalog.Store, id string) (repository.Artifact, error) {
	art, err := store.GetByName(ctx, id)
	if err == nil {
		return art, nil
	}
	if !errors.Is(err, repository.ErrNotFound) {
		return repository.Artifact{}, err
	}
	return store.Get(ctx, id)
}
