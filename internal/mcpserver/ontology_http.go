package mcpserver

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// OntologyClient calls the ontology service REST API (grpc-gateway).
type OntologyClient struct {
	Base string
	HTTP *http.Client
}

// NewOntologyClient returns a client for baseURL (for example http://ontology:8081).
func NewOntologyClient(baseURL string) *OntologyClient {
	return &OntologyClient{
		Base: strings.TrimRight(baseURL, "/"),
		HTTP: &http.Client{Timeout: 30 * time.Second},
	}
}

func (c *OntologyClient) ListDomains(ctx context.Context) ([]Domain, error) {
	var out struct {
		Domains []wireDomain `json:"domains"`
	}
	if err := c.do(ctx, http.MethodGet, "/api/v1/ontology/taxonomy-domains", nil, &out); err != nil {
		return nil, err
	}
	return domainsFromWire(out.Domains), nil
}

func (c *OntologyClient) UpsertDomain(ctx context.Context, d Domain) (Domain, error) {
	var out struct {
		Domain wireDomain `json:"domain"`
	}
	body := map[string]string{"name": d.Name, "label": d.Description, "parentId": d.Parent}
	if err := c.do(ctx, http.MethodPost, "/api/v1/ontology/taxonomy-domains", body, &out); err != nil {
		return Domain{}, err
	}
	return out.Domain.domain(), nil
}

func (c *OntologyClient) DeleteDomain(ctx context.Context, name string) error {
	return c.do(ctx, http.MethodDelete, "/api/v1/ontology/taxonomy-domains/"+url.PathEscape(name), nil, nil)
}

func (c *OntologyClient) ListEntities(ctx context.Context, kind string) ([]Entity, error) {
	wireKind, err := entityKindWire(kind)
	if err != nil {
		return nil, err
	}
	var all []Entity
	token := ""
	for {
		q := url.Values{"pageSize": {"200"}}
		if wireKind != "" {
			q.Set("kind", wireKind)
		}
		if token != "" {
			q.Set("pageToken", token)
		}
		var out struct {
			EntityTypes   []wireEntity `json:"entityTypes"`
			NextPageToken string       `json:"nextPageToken"`
		}
		if err := c.do(ctx, http.MethodGet, "/api/v1/ontology/entity-types?"+q.Encode(), nil, &out); err != nil {
			return nil, err
		}
		for _, e := range out.EntityTypes {
			all = append(all, e.entity())
		}
		token = out.NextPageToken
		if token == "" {
			break
		}
	}
	return all, nil
}

func (c *OntologyClient) GetEntity(ctx context.Context, ref string) (Entity, error) {
	ref = strings.TrimSpace(ref)
	if ref == "" {
		return Entity{}, fmt.Errorf("entity reference is required")
	}
	var byID struct {
		EntityType wireEntity `json:"entityType"`
	}
	err := c.do(ctx, http.MethodGet, "/api/v1/ontology/entity-types/"+url.PathEscape(ref), nil, &byID)
	if err == nil && byID.EntityType.ID != "" {
		return byID.EntityType.entity(), nil
	}
	list, lerr := c.ListEntities(ctx, "")
	if lerr != nil {
		if err != nil {
			return Entity{}, err
		}
		return Entity{}, lerr
	}
	for _, e := range list {
		if e.Name == ref || e.ID == ref {
			return e, nil
		}
	}
	return Entity{}, fmt.Errorf("entity %q not found", ref)
}

func (c *OntologyClient) CreateEntity(ctx context.Context, name, kind string, schema map[string]any) (Entity, error) {
	wireKind, err := entityKindWire(kind)
	if err != nil {
		return Entity{}, err
	}
	if wireKind == "" {
		wireKind = "ENTITY_KIND_SKILL"
	}
	if schema == nil {
		schema = map[string]any{"type": "object", "title": name}
	}
	var out struct {
		EntityType wireEntity `json:"entityType"`
	}
	body := map[string]any{"name": name, "kind": wireKind, "schema": schema}
	if err := c.do(ctx, http.MethodPost, "/api/v1/ontology/entity-types", body, &out); err != nil {
		return Entity{}, err
	}
	return out.EntityType.entity(), nil
}

func (c *OntologyClient) UpdateEntity(ctx context.Context, ref string, schema map[string]any) (Entity, error) {
	cur, err := c.GetEntity(ctx, ref)
	if err != nil {
		return Entity{}, err
	}
	var out struct {
		EntityType wireEntity `json:"entityType"`
	}
	body := map[string]any{"id": cur.ID, "schema": schema}
	path := "/api/v1/ontology/entity-types/" + url.PathEscape(cur.ID)
	if err := c.do(ctx, http.MethodPut, path, body, &out); err != nil {
		return Entity{}, err
	}
	return out.EntityType.entity(), nil
}

func (c *OntologyClient) DeleteEntity(ctx context.Context, ref string) error {
	cur, err := c.GetEntity(ctx, ref)
	if err != nil {
		return err
	}
	return c.do(ctx, http.MethodDelete, "/api/v1/ontology/entity-types/"+url.PathEscape(cur.ID), nil, nil)
}

func (c *OntologyClient) ListRelations(ctx context.Context, entityRef string) ([]Relation, error) {
	ent, err := c.GetEntity(ctx, entityRef)
	if err != nil {
		return nil, err
	}
	var out struct {
		Relations []wireRelation `json:"relations"`
	}
	path := "/api/v1/ontology/entity-types/" + url.PathEscape(ent.ID) + "/relations"
	if err := c.do(ctx, http.MethodGet, path, nil, &out); err != nil {
		return nil, err
	}
	names, err := c.names(ctx)
	if err != nil {
		return nil, err
	}
	rels := make([]Relation, 0, len(out.Relations))
	for _, r := range out.Relations {
		rels = append(rels, r.relation(names))
	}
	return rels, nil
}

func (c *OntologyClient) CreateRelation(ctx context.Context, from, to, relType string) (Relation, error) {
	wire, err := relationTypeWire(relType)
	if err != nil {
		return Relation{}, err
	}
	src, err := c.GetEntity(ctx, from)
	if err != nil {
		return Relation{}, err
	}
	dst, err := c.GetEntity(ctx, to)
	if err != nil {
		return Relation{}, err
	}
	var out struct {
		Relation wireRelation `json:"relation"`
	}
	body := map[string]string{"fromEntityId": src.ID, "toEntityId": dst.ID, "type": wire}
	if err := c.do(ctx, http.MethodPost, "/api/v1/ontology/relations", body, &out); err != nil {
		return Relation{}, err
	}
	names := map[string]string{src.ID: src.Name, dst.ID: dst.Name}
	return out.Relation.relation(names), nil
}

func (c *OntologyClient) DeleteRelation(ctx context.Context, id string) error {
	return c.do(ctx, http.MethodDelete, "/api/v1/ontology/relations/"+url.PathEscape(id), nil, nil)
}

func (c *OntologyClient) names(ctx context.Context) (map[string]string, error) {
	list, err := c.ListEntities(ctx, "")
	if err != nil {
		return nil, err
	}
	out := make(map[string]string, len(list))
	for _, e := range list {
		out[e.ID] = e.Name
	}
	return out, nil
}

type wireDomain struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Label    string `json:"label"`
	ParentID string `json:"parentId"`
}

func (d wireDomain) domain() Domain {
	name := d.Name
	if name == "" {
		name = d.ID
	}
	return Domain{Name: name, Parent: d.ParentID, Description: d.Label}
}

func domainsFromWire(in []wireDomain) []Domain {
	out := make([]Domain, 0, len(in))
	for _, d := range in {
		out = append(out, d.domain())
	}
	return out
}

type wireEntity struct {
	ID      string         `json:"id"`
	Name    string         `json:"name"`
	Kind    string         `json:"kind"`
	Version string         `json:"version"`
	Schema  map[string]any `json:"schema"`
}

func (e wireEntity) entity() Entity {
	return Entity{ID: e.ID, Name: e.Name, Kind: shortKind(e.Kind), Version: e.Version, Schema: e.Schema}
}

type wireRelation struct {
	ID           string `json:"id"`
	FromEntityID string `json:"fromEntityId"`
	ToEntityID   string `json:"toEntityId"`
	Type         string `json:"type"`
}

func (r wireRelation) relation(names map[string]string) Relation {
	return Relation{
		ID: r.ID, FromID: r.FromEntityID, ToID: r.ToEntityID,
		FromName: names[r.FromEntityID], ToName: names[r.ToEntityID],
		Type: shortRelation(r.Type),
	}
}

func (c *OntologyClient) do(ctx context.Context, method, path string, body any, out any) error {
	var rdr io.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			return err
		}
		rdr = bytes.NewReader(raw)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.Base+path, rdr)
	if err != nil {
		return err
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	req.Header.Set("Accept", "application/json")
	res, err := c.HTTP.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(res.Body, 1<<20))
	if err != nil {
		return err
	}
	if res.StatusCode >= 300 {
		return fmt.Errorf("%s %s -> %d: %s", method, path, res.StatusCode, strings.TrimSpace(string(raw)))
	}
	if out == nil || len(bytes.TrimSpace(raw)) == 0 {
		return nil
	}
	if err := json.Unmarshal(raw, out); err != nil {
		return fmt.Errorf("%s %s: %w", method, path, err)
	}
	return nil
}

func entityKindWire(kind string) (string, error) {
	switch strings.ToLower(strings.TrimSpace(kind)) {
	case "":
		return "", nil
	case "skill", "entity_kind_skill":
		return "ENTITY_KIND_SKILL", nil
	case "tool", "dsl_tool", "entity_kind_dsl_tool":
		return "ENTITY_KIND_DSL_TOOL", nil
	case "routine", "entity_kind_routine":
		return "ENTITY_KIND_ROUTINE", nil
	case "reflex", "entity_kind_reflex":
		return "ENTITY_KIND_REFLEX", nil
	default:
		upper := strings.ToUpper(kind)
		if strings.HasPrefix(upper, "ENTITY_KIND_") {
			return upper, nil
		}
		return "", fmt.Errorf("unknown entity kind %q (skill, tool, routine, reflex)", kind)
	}
}

func relationTypeWire(rel string) (string, error) {
	switch strings.ToLower(strings.TrimSpace(rel)) {
	case "requires", "relation_type_requires":
		return "RELATION_TYPE_REQUIRES", nil
	case "composed_of", "composed-of", "relation_type_composed_of":
		return "RELATION_TYPE_COMPOSED_OF", nil
	case "evolves_to", "evolves-to", "relation_type_evolves_to":
		return "RELATION_TYPE_EVOLVES_TO", nil
	default:
		upper := strings.ToUpper(rel)
		if strings.HasPrefix(upper, "RELATION_TYPE_") {
			return upper, nil
		}
		return "", fmt.Errorf("unknown relation type %q (requires, composed_of, evolves_to)", rel)
	}
}

func shortKind(kind string) string {
	kind = strings.TrimPrefix(strings.ToUpper(kind), "ENTITY_KIND_")
	return strings.ToLower(kind)
}

func shortRelation(rel string) string {
	rel = strings.TrimPrefix(strings.ToUpper(rel), "RELATION_TYPE_")
	return strings.ToLower(rel)
}
