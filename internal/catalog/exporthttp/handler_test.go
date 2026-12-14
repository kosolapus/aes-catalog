package exporthttp

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/aes-platform/aes/internal/catalog/export"
	"github.com/aes-platform/aes/internal/repository"
)

type mem struct {
	byID   map[string]repository.Artifact
	byName map[string]repository.Artifact
}

func (m *mem) Get(_ context.Context, id string) (repository.Artifact, error) {
	a, ok := m.byID[id]
	if !ok {
		return repository.Artifact{}, repository.ErrNotFound
	}
	return a, nil
}

func (m *mem) GetByName(_ context.Context, name string) (repository.Artifact, error) {
	a, ok := m.byName[name]
	if !ok {
		return repository.Artifact{}, repository.ErrNotFound
	}
	return a, nil
}

func (m *mem) List(_ context.Context, f repository.ListFilter) ([]repository.Artifact, error) {
	var out []repository.Artifact
	for _, a := range m.byID {
		if f.Type != "" && a.Type != f.Type {
			continue
		}
		if f.Status != "" && a.Status != f.Status {
			continue
		}
		if f.OntologyRef != "" {
			hit := false
			for _, r := range a.OntologyRefs {
				hit = hit || r == f.OntologyRef
			}
			if !hit {
				continue
			}
		}
		out = append(out, a)
	}
	return out, nil
}

func newMem(arts ...repository.Artifact) *mem {
	m := &mem{byID: map[string]repository.Artifact{}, byName: map[string]repository.Artifact{}}
	for _, a := range arts {
		m.byID[a.ID] = a
		m.byName[a.Name] = a
	}
	return m
}

func seed() *mem {
	rule := repository.Artifact{
		ID: "11111111-1111-1111-1111-111111111111", Name: "style",
		Type: repository.TypeRule, Status: repository.StatusPublished, Version: "1.0.0",
		ContentHash: "hash-rule", Description: "House style",
		Content: map[string]any{"body": "Be concise.", "always_apply": true, "catalog_kind": "rule"},
	}
	pkg := repository.Artifact{
		ID: "44444444-4444-4444-4444-444444444401", Name: "pkg-demo",
		Type: repository.TypePackage, Status: repository.StatusPublished, Version: "0.1.0",
		OntologyRefs: []string{"role.demo"},
		Content: map[string]any{
			"catalog_kind": "package",
			"pins":         []any{"rule:style@1.0.0"},
		},
	}
	return newMem(rule, pkg)
}

func TestExportHTTP_JSONContainsResolvedFiles(t *testing.T) {
	h := Handler(seed())
	req := httptest.NewRequest(http.MethodGet, "/api/v1/artifacts/pkg-demo/export?target=cursor", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d body %s", rec.Code, rec.Body.String())
	}
	var man export.Manifest
	if err := json.Unmarshal(rec.Body.Bytes(), &man); err != nil {
		t.Fatal(err)
	}
	if man.Package != "pkg-demo" || man.Target != "cursor" {
		t.Fatalf("manifest = %+v", man)
	}
	found := false
	for path, body := range man.Files {
		if strings.HasPrefix(path, ".cursor/rules/") && strings.Contains(body, "Be concise.") {
			found = true
		}
	}
	if !found {
		t.Fatalf("resolved rule missing")
	}
	if _, ok := man.Files[export.LockFile]; !ok {
		t.Fatal("harness.lock missing")
	}
}

func TestExportHTTP_ZipDownload(t *testing.T) {
	h := Handler(seed())
	req := httptest.NewRequest(http.MethodGet, "/api/v1/artifacts/44444444-4444-4444-4444-444444444401/export?format=zip", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d body %s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Header().Get("Content-Type"), "zip") {
		t.Fatalf("content-type %s", rec.Header().Get("Content-Type"))
	}
	raw := rec.Body.Bytes()
	zr, err := zip.NewReader(bytes.NewReader(raw), int64(len(raw)))
	if err != nil {
		t.Fatal(err)
	}
	if len(zr.File) < 2 {
		t.Fatalf("zip files = %d", len(zr.File))
	}
}

func TestExportHTTP_DefaultTargetIsPlugin(t *testing.T) {
	h := Handler(seed())
	req := httptest.NewRequest(http.MethodGet, "/api/v1/artifacts/pkg-demo/export", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d body %s", rec.Code, rec.Body.String())
	}
	var man export.Manifest
	if err := json.Unmarshal(rec.Body.Bytes(), &man); err != nil {
		t.Fatal(err)
	}
	if man.Target != export.TargetCursorPlugin {
		t.Fatalf("target = %s", man.Target)
	}
	if _, ok := man.Files[export.PluginManifest]; !ok {
		t.Fatalf("plugin manifest missing: %v", keysOf(man.Files))
	}
	if _, ok := man.Files["rules/style.mdc"]; !ok {
		t.Fatalf("rule not at plugin path: %v", keysOf(man.Files))
	}
}

func TestExportHTTP_RefMarketplaceZip(t *testing.T) {
	h := Handler(seed())
	req := httptest.NewRequest(http.MethodGet, "/api/v1/export?ref=role.demo&format=zip", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d body %s", rec.Code, rec.Body.String())
	}
	if cd := rec.Header().Get("Content-Disposition"); !strings.Contains(cd, `filename="role.demo-cursor-plugin.zip"`) {
		t.Fatalf("content-disposition %q", cd)
	}
	raw := rec.Body.Bytes()
	zr, err := zip.NewReader(bytes.NewReader(raw), int64(len(raw)))
	if err != nil {
		t.Fatal(err)
	}
	names := map[string]bool{}
	for _, f := range zr.File {
		names[f.Name] = true
	}
	for _, want := range []string{export.MarketplaceManifest, "pkg-demo/.cursor-plugin/plugin.json", "pkg-demo/rules/style.mdc"} {
		if !names[want] {
			t.Fatalf("zip lacks %s: %v", want, names)
		}
	}
}

func TestExportHTTP_RefJSONAndErrors(t *testing.T) {
	h := Handler(seed())
	req := httptest.NewRequest(http.MethodGet, "/api/v1/export?ref=role.demo", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	var man RefManifest
	if err := json.Unmarshal(rec.Body.Bytes(), &man); err != nil {
		t.Fatalf("status %d body %s: %v", rec.Code, rec.Body.String(), err)
	}
	if len(man.Packages) != 1 || man.Packages[0].Name != "pkg-demo" {
		t.Fatalf("manifest = %+v", man)
	}

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/export", nil))
	if rec.Code != http.StatusBadRequest || rec.Header().Get("Content-Type") != "application/problem+json" {
		t.Fatalf("missing ref: status %d ct %s", rec.Code, rec.Header().Get("Content-Type"))
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/export?ref=role.none", nil))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("unknown ref: status %d", rec.Code)
	}
}

func TestExportHTTP_NotFoundIsProblemJSON(t *testing.T) {
	h := Handler(newMem())
	req := httptest.NewRequest(http.MethodGet, "/api/v1/artifacts/missing/export", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("status %d", rec.Code)
	}
	var doc map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &doc); err != nil || doc["status"] != float64(404) || doc["title"] != "Not Found" {
		t.Fatalf("problem body = %s (%v)", rec.Body.String(), err)
	}
}

func keysOf(m map[string]string) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	return out
}

func TestExportHTTP_UnsupportedTarget(t *testing.T) {
	h := Handler(seed())
	req := httptest.NewRequest(http.MethodGet, "/api/v1/artifacts/pkg-demo/export?target=claude", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("status %d body %s", rec.Code, rec.Body.String())
	}
}

func TestExportHTTP_RejectsNonPackage(t *testing.T) {
	rule := repository.Artifact{
		ID: "r1", Name: "style", Type: repository.TypeRule, Status: repository.StatusPublished, Version: "1.0.0",
		Content: map[string]any{"body": "x", "catalog_kind": "rule"},
	}
	h := Handler(newMem(rule))
	req := httptest.NewRequest(http.MethodGet, "/api/v1/artifacts/style/export", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status %d body %s", rec.Code, rec.Body.String())
	}
}

func TestExportHTTP_MethodNotAllowed(t *testing.T) {
	h := Handler(newMem())
	req := httptest.NewRequest(http.MethodPost, "/api/v1/artifacts/pkg-demo/export", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("status %d", rec.Code)
	}
}

func TestExportHTTP_UnknownPath(t *testing.T) {
	h := Handler(newMem())
	req := httptest.NewRequest(http.MethodGet, "/api/v1/artifacts/pkg-demo", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("status %d", rec.Code)
	}
	_, _ = io.Copy(io.Discard, rec.Result().Body)
}
