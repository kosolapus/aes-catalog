// Package importhttp accepts a harness archive and writes it into the
// catalog:
//
//	POST /api/v1/import?dry_run=1&prefix=dsc-&package=name&refs=a,b
//	  multipart/form-data with field `file` (zip), or a raw application/zip body
//
// The response is the importer report (what was created, updated or left
// unchanged, plus the package pins). Errors are RFC 9457 problem documents.
package importhttp

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"strings"

	"github.com/aes-platform/aes/internal/catalog/importer"
	"github.com/aes-platform/aes/internal/catalog/problem"
)

// Path is the import route.
const Path = "/api/v1/import"

// maxUpload bounds the compressed request body.
const maxUpload = 32 << 20

// Handler serves POST /api/v1/import.
func Handler(store importer.Writer) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			w.Header().Set("Allow", http.MethodPost)
			problem.Write(w, r, http.StatusMethodNotAllowed, "import accepts POST only")
			return
		}
		raw, err := readArchive(r)
		if err != nil {
			problem.Write(w, r, http.StatusBadRequest, err.Error())
			return
		}
		files, err := importer.FromZip(bytes.NewReader(raw), int64(len(raw)))
		if err != nil {
			problem.Write(w, r, http.StatusBadRequest, err.Error())
			return
		}
		q := r.URL.Query()
		opts := importer.Options{
			Prefix:       strings.TrimSpace(q.Get("prefix")),
			PackageName:  strings.TrimSpace(q.Get("package")),
			OntologyRefs: splitRefs(q.Get("refs")),
			Actor:        strings.TrimSpace(q.Get("actor")),
		}
		plan, err := importer.Parse(files, opts)
		if err != nil {
			problem.Write(w, r, http.StatusUnprocessableEntity, err.Error())
			return
		}
		dryRun := isTrue(q.Get("dry_run"))
		report, err := importer.Apply(r.Context(), store, plan, opts, dryRun)
		if err != nil {
			problem.Write(w, r, http.StatusUnprocessableEntity, err.Error())
			return
		}
		w.Header().Set("Content-Type", "application/json")
		if !dryRun && anyCreated(report) {
			w.WriteHeader(http.StatusCreated)
		}
		_ = json.NewEncoder(w).Encode(report)
	})
}

// Wrap serves the import route in front of next.
func Wrap(next http.Handler, store importer.Writer) http.Handler {
	h := Handler(store)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == Path {
			h.ServeHTTP(w, r)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// readArchive extracts the zip bytes from a multipart field `file` or a raw
// body.
func readArchive(r *http.Request) ([]byte, error) {
	r.Body = http.MaxBytesReader(nil, r.Body, maxUpload)
	ct, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if ct == "multipart/form-data" {
		if err := r.ParseMultipartForm(maxUpload); err != nil {
			return nil, errors.New("multipart body: " + err.Error())
		}
		f, _, err := r.FormFile("file")
		if err != nil {
			return nil, errors.New("multipart field `file` is required")
		}
		defer func() { _ = f.Close() }()
		return io.ReadAll(f)
	}
	raw, err := io.ReadAll(r.Body)
	if err != nil {
		return nil, errors.New("request body: " + err.Error())
	}
	if len(raw) == 0 {
		return nil, errors.New("request body is empty: upload a zip archive")
	}
	return raw, nil
}

func splitRefs(raw string) []string {
	var out []string
	for _, part := range strings.Split(raw, ",") {
		if s := strings.TrimSpace(part); s != "" {
			out = append(out, s)
		}
	}
	return out
}

func isTrue(v string) bool {
	switch strings.ToLower(strings.TrimSpace(v)) {
	case "1", "true", "yes":
		return true
	}
	return false
}

func anyCreated(rep importer.Report) bool {
	for _, p := range rep.Packages {
		if p.Action == importer.ActionCreate {
			return true
		}
		for _, it := range p.Items {
			if it.Action == importer.ActionCreate {
				return true
			}
		}
	}
	return false
}
