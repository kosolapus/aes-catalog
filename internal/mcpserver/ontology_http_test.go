package mcpserver

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestOntologyClientCRUD(t *testing.T) {
	entities := map[string]wireEntity{
		"e1": {ID: "e1", Name: "role.testing", Kind: "ENTITY_KIND_SKILL", Version: "1"},
	}
	var relations []wireRelation
	domains := []wireDomain{{ID: "domain.testing", Name: "domain.testing", Label: "QA", ParentID: "domain"}}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/ontology/taxonomy-domains":
			_ = json.NewEncoder(w).Encode(map[string]any{"domains": domains})
		case r.Method == http.MethodPost && r.URL.Path == "/api/v1/ontology/taxonomy-domains":
			var body struct {
				Name, Label, ParentID string
			}
			_ = json.NewDecoder(r.Body).Decode(&body)
			name := body.Name
			if !strings.HasPrefix(name, "domain.") {
				name = "domain." + name
			}
			d := wireDomain{ID: name, Name: name, Label: body.Label, ParentID: body.ParentID}
			domains = append(domains, d)
			_ = json.NewEncoder(w).Encode(map[string]any{"domain": d})
		case r.Method == http.MethodGet && strings.HasPrefix(r.URL.Path, "/api/v1/ontology/entity-types"):
			if strings.HasSuffix(r.URL.Path, "/relations") {
				id := strings.TrimSuffix(strings.TrimPrefix(r.URL.Path, "/api/v1/ontology/entity-types/"), "/relations")
				var hit []wireRelation
				for _, rel := range relations {
					if rel.FromEntityID == id || rel.ToEntityID == id {
						hit = append(hit, rel)
					}
				}
				_ = json.NewEncoder(w).Encode(map[string]any{"relations": hit})
				return
			}
			if r.URL.Path == "/api/v1/ontology/entity-types" {
				list := make([]wireEntity, 0, len(entities))
				for _, e := range entities {
					list = append(list, e)
				}
				_ = json.NewEncoder(w).Encode(map[string]any{"entityTypes": list})
				return
			}
			id := strings.TrimPrefix(r.URL.Path, "/api/v1/ontology/entity-types/")
			e, ok := entities[id]
			if !ok {
				http.Error(w, `{"message":"not found"}`, http.StatusNotFound)
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"entityType": e})
		case r.Method == http.MethodPost && r.URL.Path == "/api/v1/ontology/entity-types":
			var body struct {
				Name, Kind string
				Schema     map[string]any
			}
			_ = json.NewDecoder(r.Body).Decode(&body)
			e := wireEntity{ID: "e2", Name: body.Name, Kind: body.Kind, Schema: body.Schema}
			entities[e.ID] = e
			_ = json.NewEncoder(w).Encode(map[string]any{"entityType": e})
		case r.Method == http.MethodPost && r.URL.Path == "/api/v1/ontology/relations":
			var body struct {
				FromEntityID, ToEntityID, Type string
			}
			_ = json.NewDecoder(r.Body).Decode(&body)
			rel := wireRelation{ID: "rel1", FromEntityID: body.FromEntityID, ToEntityID: body.ToEntityID, Type: body.Type}
			relations = append(relations, rel)
			_ = json.NewEncoder(w).Encode(map[string]any{"relation": rel})
		case r.Method == http.MethodDelete && strings.HasPrefix(r.URL.Path, "/api/v1/ontology/relations/"):
			id := strings.TrimPrefix(r.URL.Path, "/api/v1/ontology/relations/")
			next := relations[:0]
			for _, rel := range relations {
				if rel.ID != id {
					next = append(next, rel)
				}
			}
			relations = next
			w.WriteHeader(http.StatusOK)
			_, _ = io.WriteString(w, "{}")
		default:
			t.Errorf("unexpected %s %s", r.Method, r.URL.Path)
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	c := NewOntologyClient(srv.URL)
	ctx := context.Background()

	got, err := c.ListDomains(ctx)
	if err != nil || len(got) != 1 || got[0].Name != "domain.testing" || got[0].Description != "QA" {
		t.Fatalf("domains = %+v, %v", got, err)
	}
	createdDomain, err := c.UpsertDomain(ctx, Domain{Name: "billing", Description: "sales", Parent: "domain"})
	if err != nil || createdDomain.Name != "domain.billing" {
		t.Fatalf("upsert domain = %+v, %v", createdDomain, err)
	}

	role, err := c.GetEntity(ctx, "role.testing")
	if err != nil || role.ID != "e1" || role.Kind != "skill" {
		t.Fatalf("get entity = %+v, %v", role, err)
	}
	pkg, err := c.CreateEntity(ctx, "package.testing.guard", "skill", nil)
	if err != nil || pkg.Name != "package.testing.guard" {
		t.Fatalf("create = %+v, %v", pkg, err)
	}
	rel, err := c.CreateRelation(ctx, "role.testing", "package.testing.guard", "composed_of")
	if err != nil || rel.Type != "composed_of" || rel.FromName != "role.testing" || rel.ToName != "package.testing.guard" {
		t.Fatalf("relation = %+v, %v", rel, err)
	}
	listed, err := c.ListRelations(ctx, "role.testing")
	if err != nil || len(listed) != 1 {
		t.Fatalf("relations = %+v, %v", listed, err)
	}
	if err := c.DeleteRelation(ctx, rel.ID); err != nil {
		t.Fatal(err)
	}
	listed, err = c.ListRelations(ctx, "e1")
	if err != nil || len(listed) != 0 {
		t.Fatalf("after delete = %+v, %v", listed, err)
	}
}
