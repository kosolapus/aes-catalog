package mcpserver

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/aes-platform/aes/internal/catalog"
	"github.com/aes-platform/aes/internal/repository"
)

// BrowseInput walks the catalog from a role, domain, package or entity name.
type BrowseInput struct {
	Ref   string `json:"ref,omitempty" jsonschema:"empty = index (domains and packages); otherwise a tag, entity name or package name"`
	Limit int    `json:"limit,omitempty" jsonschema:"max artifacts, default 50"`
}

// BrowseOutput is one step of a catalog walk.
type BrowseOutput struct {
	Ref       string     `json:"ref,omitempty"`
	Domains   []Domain   `json:"domains"`
	Entity    *Entity    `json:"entity,omitempty"`
	Relations []Relation `json:"relations"`
	Artifacts []AtomCard `json:"artifacts"`
	Pins      []AtomCard `json:"pins"`
	Note      string     `json:"note,omitempty"`
}

// EntityListInput filters ontology nodes.
type EntityListInput struct {
	Kind  string `json:"kind,omitempty" jsonschema:"skill | tool | routine | reflex; empty = all"`
	Query string `json:"query,omitempty" jsonschema:"substring of the entity name"`
}

// EntityListOutput is a page of ontology nodes.
type EntityListOutput struct {
	Entities []Entity `json:"entities"`
}

// EntityRefInput names one ontology node.
type EntityRefInput struct {
	Ref string `json:"ref" jsonschema:"entity id or name"`
}

// EntityGetOutput is a node plus its edges.
type EntityGetOutput struct {
	Entity    Entity     `json:"entity"`
	Relations []Relation `json:"relations"`
}

// EntityCreateInput creates an ontology node.
type EntityCreateInput struct {
	Name   string         `json:"name" jsonschema:"for example role.testing or package.testing.guard"`
	Kind   string         `json:"kind,omitempty" jsonschema:"skill (default) | tool | routine | reflex"`
	Schema map[string]any `json:"schema,omitempty"`
}

// EntityUpdateInput replaces an entity schema.
type EntityUpdateInput struct {
	Ref    string         `json:"ref" jsonschema:"entity id or name"`
	Schema map[string]any `json:"schema"`
}

// RelationCreateInput links two entities.
type RelationCreateInput struct {
	From string `json:"from" jsonschema:"entity id or name"`
	To   string `json:"to" jsonschema:"entity id or name"`
	Type string `json:"type" jsonschema:"requires | composed_of | evolves_to"`
}

// RelationDeleteInput removes an edge by id.
type RelationDeleteInput struct {
	ID string `json:"id"`
}

// DomainListInput filters taxonomy labels.
type DomainListInput struct {
	Parent string `json:"parent,omitempty" jsonschema:"only domains with this parent"`
	Query  string `json:"query,omitempty" jsonschema:"substring of the domain name"`
}

// DomainListOutput is taxonomy labels.
type DomainListOutput struct {
	Domains []Domain `json:"domains"`
}

// DomainWriteInput creates or updates a task-domain label.
type DomainWriteInput struct {
	Name        string `json:"name" jsonschema:"testing or domain.testing; the API stores it as domain.*"`
	Parent      string `json:"parent,omitempty"`
	Description string `json:"description,omitempty"`
}

// StatusInput moves an artifact along the lifecycle.
type StatusInput struct {
	Ref    string `json:"ref" jsonschema:"artifact id or name"`
	Status string `json:"status" jsonschema:"deprecated (agents may retire an atom; publishing is an operator action)"`
	Reason string `json:"reason,omitempty"`
	Actor  string `json:"actor,omitempty"`
}

func (s *Server) registerGraphTools(srv *mcp.Server) {
	ro := &mcp.ToolAnnotations{ReadOnlyHint: true}
	f := false
	mcp.AddTool(srv, &mcp.Tool{
		Name: "catalog_browse",
		Description: "Walk the catalog. Without ref, returns taxonomy labels and packages. " +
			"With a ref (role, domain, package or entity name), returns matching artifacts, the ontology node, its requires/composed_of edges, and the package pins when the ref is a package.",
		Annotations: ro,
	}, s.browse)
	mcp.AddTool(srv, &mcp.Tool{
		Name:        "entity_list",
		Description: "List ontology entities (graph nodes such as role.* and package.*).",
		Annotations: ro,
	}, s.entityList)
	mcp.AddTool(srv, &mcp.Tool{
		Name:        "entity_get",
		Description: "Read one ontology entity and the relations where it is an endpoint.",
		Annotations: ro,
	}, s.entityGet)
	mcp.AddTool(srv, &mcp.Tool{
		Name:        "entity_create",
		Description: "Create an ontology entity. Kind defaults to skill. This is the graph node, not a catalog atom.",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: &f},
	}, s.entityCreate)
	mcp.AddTool(srv, &mcp.Tool{
		Name:        "entity_update",
		Description: "Replace an ontology entity schema.",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: &f, IdempotentHint: true},
	}, s.entityUpdate)
	mcp.AddTool(srv, &mcp.Tool{
		Name:        "entity_delete",
		Description: "Delete an ontology entity by id or name.",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: boolPtr(true)},
	}, s.entityDelete)
	mcp.AddTool(srv, &mcp.Tool{
		Name:        "relation_create",
		Description: "Link two ontology entities: requires, composed_of or evolves_to. Endpoints are ids or names.",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: &f},
	}, s.relationCreate)
	mcp.AddTool(srv, &mcp.Tool{
		Name:        "relation_delete",
		Description: "Delete an ontology relation by id.",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: boolPtr(true), IdempotentHint: true},
	}, s.relationDelete)
	mcp.AddTool(srv, &mcp.Tool{
		Name:        "domain_list",
		Description: "List task-domain taxonomy labels.",
		Annotations: ro,
	}, s.domainList)
	mcp.AddTool(srv, &mcp.Tool{
		Name:        "domain_upsert",
		Description: "Create or update a task-domain label. The ontology API prefixes the name with domain. unless it already has that prefix. Role and package nodes are entities, not domains.",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: &f, IdempotentHint: true},
	}, s.domainUpsert)
	mcp.AddTool(srv, &mcp.Tool{
		Name:        "domain_delete",
		Description: "Delete a task-domain label. Fails when the domain still has children.",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: boolPtr(true)},
	}, s.domainDelete)
	mcp.AddTool(srv, &mcp.Tool{
		Name:        "artifact_set_status",
		Description: "Retire an artifact (status deprecated). The lifecycle is draft → published → deprecated; publishing is an operator action in Admin, so agents cannot publish.",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: &f, IdempotentHint: true},
	}, s.setStatus)
}

func boolPtr(v bool) *bool { return &v }

func (s *Server) browse(ctx context.Context, _ *mcp.CallToolRequest, in BrowseInput) (*mcp.CallToolResult, BrowseOutput, error) {
	limit := in.Limit
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	ref := strings.TrimSpace(in.Ref)
	out := BrowseOutput{Ref: ref, Domains: []Domain{}, Relations: []Relation{}, Artifacts: []AtomCard{}, Pins: []AtomCard{}}

	f := repository.ListFilter{Limit: limit}
	if ref == "" {
		f.CatalogKind = catalog.KindPackage
	} else {
		f.OntologyRef = ref
	}
	arts, err := s.store.List(ctx, f)
	if err != nil {
		return nil, BrowseOutput{}, err
	}
	for _, a := range arts {
		if len(out.Artifacts) >= limit {
			break
		}
		if a.Status == repository.StatusDeprecated {
			continue
		}
		out.Artifacts = append(out.Artifacts, card(a))
	}
	s.attachRatings(ctx, out.Artifacts)

	if ref != "" {
		if pkg, perr := s.store.GetByName(ctx, ref); perr == nil && pkg.Type == repository.TypePackage {
			content, cerr := catalog.ParsePackageContent(pkg.Content)
			if cerr == nil {
				for _, pin := range content.Pins {
					art, rerr := s.resolve(ctx, pin.ID)
					if rerr != nil {
						out.Pins = append(out.Pins, AtomCard{Name: pin.ID, Kind: pin.Kind, Tags: []string{}})
						continue
					}
					out.Pins = append(out.Pins, card(art))
				}
			}
		}
	}

	if s.ontology == nil {
		out.Note = "Ontology API is not configured (AES_REPOSITORY_ONTOLOGY_URL). Artifact list is from the catalog only."
		return nil, out, nil
	}
	domains, derr := s.ontology.ListDomains(ctx)
	if derr != nil {
		out.Note = derr.Error()
		return nil, out, nil
	}
	if ref == "" {
		out.Domains = indexDomains(domains)
		return nil, out, nil
	}
	out.Domains = childDomains(domains, ref)
	ent, eerr := s.ontology.GetEntity(ctx, ref)
	if eerr == nil {
		out.Entity = &ent
		rels, rerr := s.ontology.ListRelations(ctx, ent.ID)
		if rerr != nil {
			out.Note = rerr.Error()
		} else {
			out.Relations = rels
		}
	}
	return nil, out, nil
}

func indexDomains(domains []Domain) []Domain {
	roots := map[string]bool{"": true, "domain": true, "role": true, "package": true, "kind": true, "source": true}
	var out []Domain
	for _, d := range domains {
		if roots[d.Parent] {
			out = append(out, d)
		}
	}
	return out
}

func childDomains(domains []Domain, ref string) []Domain {
	var out []Domain
	for _, d := range domains {
		if d.Name == ref || d.Parent == ref {
			out = append(out, d)
		}
	}
	return out
}

func (s *Server) entityList(ctx context.Context, _ *mcp.CallToolRequest, in EntityListInput) (*mcp.CallToolResult, EntityListOutput, error) {
	ont, err := s.needOntology()
	if err != nil {
		return nil, EntityListOutput{}, err
	}
	list, err := ont.ListEntities(ctx, in.Kind)
	if err != nil {
		return nil, EntityListOutput{}, err
	}
	q := strings.ToLower(strings.TrimSpace(in.Query))
	out := EntityListOutput{Entities: []Entity{}}
	for _, e := range list {
		if q != "" && !strings.Contains(strings.ToLower(e.Name), q) {
			continue
		}
		out.Entities = append(out.Entities, e)
	}
	return nil, out, nil
}

func (s *Server) entityGet(ctx context.Context, _ *mcp.CallToolRequest, in EntityRefInput) (*mcp.CallToolResult, EntityGetOutput, error) {
	ont, err := s.needOntology()
	if err != nil {
		return nil, EntityGetOutput{}, err
	}
	ent, err := ont.GetEntity(ctx, in.Ref)
	if err != nil {
		return nil, EntityGetOutput{}, err
	}
	rels, err := ont.ListRelations(ctx, ent.ID)
	if err != nil {
		return nil, EntityGetOutput{}, err
	}
	if rels == nil {
		rels = []Relation{}
	}
	return nil, EntityGetOutput{Entity: ent, Relations: rels}, nil
}

func (s *Server) entityCreate(ctx context.Context, _ *mcp.CallToolRequest, in EntityCreateInput) (*mcp.CallToolResult, Entity, error) {
	ont, err := s.needOntology()
	if err != nil {
		return nil, Entity{}, err
	}
	if strings.TrimSpace(in.Name) == "" {
		return nil, Entity{}, errors.New("name is required")
	}
	ent, err := ont.CreateEntity(ctx, in.Name, in.Kind, in.Schema)
	return nil, ent, err
}

func (s *Server) entityUpdate(ctx context.Context, _ *mcp.CallToolRequest, in EntityUpdateInput) (*mcp.CallToolResult, Entity, error) {
	ont, err := s.needOntology()
	if err != nil {
		return nil, Entity{}, err
	}
	ent, err := ont.UpdateEntity(ctx, in.Ref, in.Schema)
	return nil, ent, err
}

func (s *Server) entityDelete(ctx context.Context, _ *mcp.CallToolRequest, in EntityRefInput) (*mcp.CallToolResult, map[string]string, error) {
	ont, err := s.needOntology()
	if err != nil {
		return nil, nil, err
	}
	if err := ont.DeleteEntity(ctx, in.Ref); err != nil {
		return nil, nil, err
	}
	return nil, map[string]string{"deleted": in.Ref}, nil
}

func (s *Server) relationCreate(ctx context.Context, _ *mcp.CallToolRequest, in RelationCreateInput) (*mcp.CallToolResult, Relation, error) {
	ont, err := s.needOntology()
	if err != nil {
		return nil, Relation{}, err
	}
	rel, err := ont.CreateRelation(ctx, in.From, in.To, in.Type)
	return nil, rel, err
}

func (s *Server) relationDelete(ctx context.Context, _ *mcp.CallToolRequest, in RelationDeleteInput) (*mcp.CallToolResult, map[string]string, error) {
	ont, err := s.needOntology()
	if err != nil {
		return nil, nil, err
	}
	if strings.TrimSpace(in.ID) == "" {
		return nil, nil, errors.New("id is required")
	}
	if err := ont.DeleteRelation(ctx, in.ID); err != nil {
		return nil, nil, err
	}
	return nil, map[string]string{"deleted": in.ID}, nil
}

func (s *Server) domainList(ctx context.Context, _ *mcp.CallToolRequest, in DomainListInput) (*mcp.CallToolResult, DomainListOutput, error) {
	ont, err := s.needOntology()
	if err != nil {
		return nil, DomainListOutput{}, err
	}
	list, err := ont.ListDomains(ctx)
	if err != nil {
		return nil, DomainListOutput{}, err
	}
	parent := strings.TrimSpace(in.Parent)
	q := strings.ToLower(strings.TrimSpace(in.Query))
	out := DomainListOutput{Domains: []Domain{}}
	for _, d := range list {
		if parent != "" && d.Parent != parent {
			continue
		}
		if q != "" && !strings.Contains(strings.ToLower(d.Name), q) {
			continue
		}
		out.Domains = append(out.Domains, d)
	}
	return nil, out, nil
}

func (s *Server) domainUpsert(ctx context.Context, _ *mcp.CallToolRequest, in DomainWriteInput) (*mcp.CallToolResult, Domain, error) {
	ont, err := s.needOntology()
	if err != nil {
		return nil, Domain{}, err
	}
	if strings.TrimSpace(in.Name) == "" {
		return nil, Domain{}, errors.New("name is required")
	}
	d, err := ont.UpsertDomain(ctx, Domain{Name: in.Name, Parent: in.Parent, Description: in.Description})
	return nil, d, err
}

func (s *Server) domainDelete(ctx context.Context, _ *mcp.CallToolRequest, in EntityRefInput) (*mcp.CallToolResult, map[string]string, error) {
	ont, err := s.needOntology()
	if err != nil {
		return nil, nil, err
	}
	if err := ont.DeleteDomain(ctx, in.Ref); err != nil {
		return nil, nil, err
	}
	return nil, map[string]string{"deleted": in.Ref}, nil
}

func (s *Server) setStatus(ctx context.Context, req *mcp.CallToolRequest, in StatusInput) (*mcp.CallToolResult, ArtifactOutput, error) {
	art, err := s.resolve(ctx, in.Ref)
	if err != nil {
		return nil, ArtifactOutput{}, err
	}
	to, ok := repository.ParseStatus(in.Status)
	if !ok {
		return nil, ArtifactOutput{}, fmt.Errorf("unknown status %q", in.Status)
	}
	if to != repository.StatusDeprecated {
		return nil, ArtifactOutput{}, fmt.Errorf("agents may only deprecate; %s is an operator action in Admin", to)
	}
	if err := s.store.UpdateStatus(ctx, art.ID, to, repository.TransitionMeta{
		Actor: actor(req, in.Actor), Reason: in.Reason, Trigger: "mcp",
	}); err != nil {
		return nil, ArtifactOutput{}, err
	}
	art, err = s.store.Get(ctx, art.ID)
	if err != nil {
		return nil, ArtifactOutput{}, err
	}
	return nil, ArtifactOutput{AtomCard: card(art), ContentHash: art.ContentHash, Note: fmt.Sprintf("status is %s", art.Status)}, nil
}

func (s *Server) needOntology() (Ontology, error) {
	if s.ontology == nil {
		return nil, errors.New("ontology API is not configured (AES_REPOSITORY_ONTOLOGY_URL)")
	}
	return s.ontology, nil
}
