package importhttp_test

import (
	"bytes"
	"context"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/aes-platform/aes/internal/catalog/export"
	"github.com/aes-platform/aes/internal/catalog/importer"
	"github.com/aes-platform/aes/internal/catalog/importhttp"
	"github.com/aes-platform/aes/internal/repository"
)

type memWriter struct {
	byName map[string]repository.Artifact
}

func (w *memWriter) GetByName(_ context.Context, name string) (repository.Artifact, error) {
	a, ok := w.byName[name]
	if !ok {
		return repository.Artifact{}, repository.ErrNotFound
	}
	return a, nil
}

func (w *memWriter) Upsert(_ context.Context, a repository.Artifact, _ ...repository.UpsertOptions) (repository.Artifact, error) {
	a.ID, a.ContentHash = "id-"+a.Name, repository.ContentHash(a.Content)
	if a.Version == "" {
		a.Version = "0.1.0"
	}
	w.byName[a.Name] = a
	return a, nil
}

func pluginZip(t *testing.T) []byte {
	t.Helper()
	var buf bytes.Buffer
	if err := export.WriteZip(&buf, export.Bundle{
		".cursor-plugin/plugin.json": []byte(`{"name":"demo","version":"1.0.0"}`),
		"rules/style.mdc":            []byte("---\ndescription: Style\n---\nBe concise.\n"),
	}); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestImportHTTP_MultipartCreates(t *testing.T) {
	store := &memWriter{byName: map[string]repository.Artifact{}}
	h := importhttp.Handler(store)

	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	part, _ := mw.CreateFormFile("file", "demo.zip")
	_, _ = part.Write(pluginZip(t))
	_ = mw.Close()

	req := httptest.NewRequest(http.MethodPost, importhttp.Path+"?refs=role.demo&actor=op", &body)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("status %d body %s", rec.Code, rec.Body.String())
	}
	var rep importer.Report
	if err := json.Unmarshal(rec.Body.Bytes(), &rep); err != nil {
		t.Fatal(err)
	}
	if rep.Format != importer.FormatPlugin || rep.Packages[0].Name != "demo" || rep.Packages[0].Items[0].Action != importer.ActionCreate {
		t.Fatalf("report = %+v", rep)
	}
	if store.byName["demo"].OntologyRefs[1] != "role.demo" || store.byName["style"].Provenance.CreatedBy != "op" {
		t.Fatalf("stored = %+v", store.byName["demo"])
	}
}

func TestImportHTTP_RawZipDryRunWritesNothing(t *testing.T) {
	store := &memWriter{byName: map[string]repository.Artifact{}}
	req := httptest.NewRequest(http.MethodPost, importhttp.Path+"?dry_run=1", bytes.NewReader(pluginZip(t)))
	req.Header.Set("Content-Type", "application/zip")
	rec := httptest.NewRecorder()
	importhttp.Handler(store).ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || len(store.byName) != 0 {
		t.Fatalf("status %d stored %d body %s", rec.Code, len(store.byName), rec.Body.String())
	}
}

func TestImportHTTP_Errors(t *testing.T) {
	store := &memWriter{byName: map[string]repository.Artifact{}}
	h := importhttp.Handler(store)

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, importhttp.Path, nil))
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("GET status %d", rec.Code)
	}

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, importhttp.Path, bytes.NewReader([]byte("not a zip"))))
	if rec.Code != http.StatusBadRequest || rec.Header().Get("Content-Type") != "application/problem+json" {
		t.Fatalf("bad zip: status %d ct %s", rec.Code, rec.Header().Get("Content-Type"))
	}

	var buf bytes.Buffer
	_ = export.WriteZip(&buf, export.Bundle{"README.md": []byte("nothing")})
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, importhttp.Path, bytes.NewReader(buf.Bytes())))
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("empty layout: status %d body %s", rec.Code, rec.Body.String())
	}
}
