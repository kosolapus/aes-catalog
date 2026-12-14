package integration

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	"github.com/golang-migrate/migrate/v4/source/iofs"
	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	_ "github.com/lib/pq"

	ontologyv1 "github.com/aes-platform/aes/gen/ontology/v1"
	repositoryv1 "github.com/aes-platform/aes/gen/repository/v1"
	"github.com/aes-platform/aes/internal/ontology"
	"github.com/aes-platform/aes/internal/repository"
	"github.com/aes-platform/aes/migrations"
	"github.com/aes-platform/aes/pkg/testutil"
)

func migratedDB(t *testing.T) *sql.DB {
	t.Helper()
	dsn := testutil.StartPostgres(t)
	src, _ := iofs.New(migrations.FS, ".")
	m, err := migrate.NewWithSourceInstance("iofs", src, dsn)
	if err != nil {
		t.Fatal(err)
	}
	if err := m.Up(); err != nil {
		t.Fatal(err)
	}
	m.Close()
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	return db
}

func restJSON(t *testing.T, srv *httptest.Server, method, path string, body any) (int, map[string]any) {
	t.Helper()
	var buf bytes.Buffer
	if body != nil {
		if err := json.NewEncoder(&buf).Encode(body); err != nil {
			t.Fatal(err)
		}
	}
	req, err := http.NewRequest(method, srv.URL+path, &buf)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := srv.Client().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var out map[string]any
	_ = json.NewDecoder(resp.Body).Decode(&out)
	return resp.StatusCode, out
}

// TestIntegrationRESTAdminAPI covers C1 / TRS §4.1: full CRUD on entity
// types over HTTP/JSON via grpc-gateway.
func TestIntegrationRESTAdminAPI(t *testing.T) {
	db := migratedDB(t)

	mux := runtime.NewServeMux()
	if err := ontologyv1.RegisterOntologyServiceHandlerServer(context.Background(), mux,
		ontology.NewGRPCServer(ontology.NewStore(db))); err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(mux)
	defer srv.Close()

	// Create
	code, created := restJSON(t, srv, http.MethodPost, "/api/v1/ontology/entity-types", map[string]any{
		"name":   "web_search",
		"kind":   "ENTITY_KIND_DSL_TOOL",
		"schema": map[string]any{"type": "object", "required": []string{"query"}},
	})
	if code != http.StatusOK {
		t.Fatalf("create status = %d: %v", code, created)
	}
	entity, _ := created["entityType"].(map[string]any)
	id, _ := entity["id"].(string)
	if id == "" {
		t.Fatalf("no id in create response: %v", created)
	}

	// Get
	code, got := restJSON(t, srv, http.MethodGet, "/api/v1/ontology/entity-types/"+id, nil)
	if code != http.StatusOK {
		t.Fatalf("get status = %d: %v", code, got)
	}
	if name := got["entityType"].(map[string]any)["name"]; name != "web_search" {
		t.Errorf("name = %v", name)
	}

	// List
	code, list := restJSON(t, srv, http.MethodGet, "/api/v1/ontology/entity-types", nil)
	if code != http.StatusOK {
		t.Fatalf("list status = %d", code)
	}
	if items, _ := list["entityTypes"].([]any); len(items) != 1 {
		t.Errorf("list size = %d, want 1", len(items))
	}

	// Update
	code, upd := restJSON(t, srv, http.MethodPut, "/api/v1/ontology/entity-types/"+id, map[string]any{
		"schema": map[string]any{"type": "object", "required": []string{"query", "lang"}},
	})
	if code != http.StatusOK {
		t.Fatalf("update status = %d: %v", code, upd)
	}

	// Validate metadata endpoint
	code, val := restJSON(t, srv, http.MethodPost, "/api/v1/ontology/validate", map[string]any{
		"entityTypeId": id,
		"metadata":     map[string]any{"query": "hello", "lang": "en"},
	})
	if code != http.StatusOK {
		t.Fatalf("validate status = %d: %v", code, val)
	}
	if val["valid"] != true {
		t.Errorf("valid = %v, want true (%v)", val["valid"], val)
	}

	// Delete
	code, _ = restJSON(t, srv, http.MethodDelete, "/api/v1/ontology/entity-types/"+id, nil)
	if code != http.StatusOK {
		t.Fatalf("delete status = %d", code)
	}
	code, _ = restJSON(t, srv, http.MethodGet, "/api/v1/ontology/entity-types/"+id, nil)
	if code != http.StatusNotFound {
		t.Errorf("get after delete status = %d, want 404", code)
	}
}

// TestIntegrationRESTGetArtifact covers C1 / TRS §4.2: read-only artifact
// API over HTTP/JSON.
func TestIntegrationRESTGetArtifact(t *testing.T) {
	db := migratedDB(t)
	store := repository.NewStore(db)
	ctx := context.Background()

	art, err := store.Upsert(ctx, repository.Artifact{
		Name: "rest-visible", Type: repository.TypeSkill, Status: repository.StatusPublished,
		Description: "artifact visible over REST",
		Content:     map[string]any{"steps": []any{"a", "b"}},
	})
	if err != nil {
		t.Fatal(err)
	}

	mux := runtime.NewServeMux()
	if err := repositoryv1.RegisterRepositoryServiceHandlerServer(ctx, mux,
		repository.NewGRPCServer(store)); err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(mux)
	defer srv.Close()

	code, got := restJSON(t, srv, http.MethodGet, "/api/v1/artifacts/"+art.ID, nil)
	if code != http.StatusOK {
		t.Fatalf("get status = %d: %v", code, got)
	}
	a, _ := got["artifact"].(map[string]any)
	if a["name"] != "rest-visible" {
		t.Errorf("name = %v", a["name"])
	}

	code, list := restJSON(t, srv, http.MethodGet, "/api/v1/artifacts?status=ARTIFACT_STATUS_APPROVED", nil)
	if code != http.StatusOK {
		t.Fatalf("list status = %d", code)
	}
	if items, _ := list["artifacts"].([]any); len(items) != 1 {
		t.Errorf("list size = %d, want 1", len(items))
	}

	code, versions := restJSON(t, srv, http.MethodGet, fmt.Sprintf("/api/v1/artifacts/%s/versions", art.ID), nil)
	if code != http.StatusOK {
		t.Fatalf("versions status = %d: %v", code, versions)
	}
	if items, _ := versions["versions"].([]any); len(items) == 0 {
		t.Error("no versions returned")
	}

	// Unknown artifact maps to HTTP 404.
	code, _ = restJSON(t, srv, http.MethodGet, "/api/v1/artifacts/00000000-0000-0000-0000-000000000000", nil)
	if code != http.StatusNotFound {
		t.Errorf("missing artifact status = %d, want 404", code)
	}
}
