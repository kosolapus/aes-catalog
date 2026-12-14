package mcpserver

import "context"

// Domain is a task-context taxonomy label (domain.*, and any other tag the
// taxonomy table already stores).
type Domain struct {
	Name        string `json:"name"`
	Parent      string `json:"parent,omitempty"`
	Description string `json:"description,omitempty"`
}

// Entity is an ontology graph node (role.*, package.*, kind.*).
type Entity struct {
	ID      string         `json:"id"`
	Name    string         `json:"name"`
	Kind    string         `json:"kind"`
	Version string         `json:"version,omitempty"`
	Schema  map[string]any `json:"schema,omitempty"`
}

// Relation is a typed edge between entity nodes.
type Relation struct {
	ID       string `json:"id"`
	FromID   string `json:"from_id"`
	ToID     string `json:"to_id"`
	FromName string `json:"from_name,omitempty"`
	ToName   string `json:"to_name,omitempty"`
	Type     string `json:"type" jsonschema:"requires | composed_of | evolves_to"`
}

// Ontology is the ontology REST API the graph tools wrap.
type Ontology interface {
	ListDomains(ctx context.Context) ([]Domain, error)
	UpsertDomain(ctx context.Context, d Domain) (Domain, error)
	DeleteDomain(ctx context.Context, name string) error
	ListEntities(ctx context.Context, kind string) ([]Entity, error)
	GetEntity(ctx context.Context, ref string) (Entity, error)
	CreateEntity(ctx context.Context, name, kind string, schema map[string]any) (Entity, error)
	UpdateEntity(ctx context.Context, ref string, schema map[string]any) (Entity, error)
	DeleteEntity(ctx context.Context, ref string) error
	ListRelations(ctx context.Context, entityRef string) ([]Relation, error)
	CreateRelation(ctx context.Context, from, to, relType string) (Relation, error)
	DeleteRelation(ctx context.Context, id string) error
}
