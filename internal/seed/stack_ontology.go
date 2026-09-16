package seed

import (
	"context"
	"errors"
	"fmt"

	"github.com/aes-platform/aes/internal/ontology"
	"github.com/aes-platform/aes/internal/repository"
)

type stackEntity struct {
	Name        string
	Kind        ontology.Kind
	Description string
}

type stackEdge struct {
	From   string
	To     string
	Type   ontology.RelationType
}

// Demo technology stack graph for stack→ontology vector/graph resolution.
var demoStackEntities = []stackEntity{
	{Name: "go", Kind: ontology.KindDSLTool, Description: "Go programming language"},
	{Name: "postgres", Kind: ontology.KindDSLTool, Description: "PostgreSQL relational database"},
	{Name: "react", Kind: ontology.KindDSLTool, Description: "React UI library"},
	{Name: "react-hook-form", Kind: ontology.KindSkill, Description: "React Hook Form validation library"},
	{Name: "python", Kind: ontology.KindDSLTool, Description: "Python programming language"},
	{Name: "node", Kind: ontology.KindDSLTool, Description: "Node.js JavaScript runtime"},
}

var demoStackEdges = []stackEdge{
	{From: "react", To: "react-hook-form", Type: ontology.RelationComposedOf},
	{From: "go", To: "postgres", Type: ontology.RelationRequires},
}

var baselineStackTags = map[string][]string{
	"fetch":    {"stack.go"},
	"parse":    {"stack.python"},
	"echo":     {"stack.node"},
	"store":    {"stack.go"},
	"get_data": {"stack.postgres"},
}

// StackOntologyReport counts idempotent stack ontology seed outcomes.
type StackOntologyReport struct {
	EntitiesCreated int
	RelationsCreated int
	ArtifactsTagged  int
}

// StackOntology seeds demo technology entities, graph edges, and baseline stack tags.
func StackOntology(ctx context.Context, ont *ontology.Store, repo *repository.Store) (StackOntologyReport, error) {
	report := StackOntologyReport{}
	if ont == nil {
		return report, nil
	}

	ids := map[string]string{}
	for _, spec := range demoStackEntities {
		et, err := ont.GetEntityTypeByName(ctx, spec.Name)
		if err != nil {
			if !errors.Is(err, ontology.ErrNotFound) {
				return report, err
			}
			created, cerr := ont.CreateEntityType(ctx, ontology.EntityType{
				Name:   spec.Name,
				Kind:   spec.Kind,
				Schema: map[string]any{"type": "object", "description": spec.Description},
			})
			if cerr != nil {
				return report, fmt.Errorf("create entity %s: %w", spec.Name, cerr)
			}
			et = created
			report.EntitiesCreated++
		}
		ids[spec.Name] = et.ID
	}

	for _, edge := range demoStackEdges {
		fromID := ids[edge.From]
		toID := ids[edge.To]
		if fromID == "" || toID == "" {
			continue
		}
		rels, err := ont.ListOutgoingRelations(ctx, fromID, edge.Type)
		if err != nil {
			return report, err
		}
		exists := false
		for _, r := range rels {
			if r.ToEntityID == toID {
				exists = true
				break
			}
		}
		if exists {
			continue
		}
		if _, err := ont.CreateRelation(ctx, ontology.Relation{
			FromEntityID: fromID,
			ToEntityID:   toID,
			Type:         edge.Type,
		}); err != nil {
			return report, fmt.Errorf("create relation %s->%s: %w", edge.From, edge.To, err)
		}
		report.RelationsCreated++
	}

	if err := ont.UpsertTaxonomyDomain(ctx, ontology.TaxonomyDomain{
		Name:        "domain.data",
		Description: "Data processing and storage tasks",
	}); err != nil {
		return report, err
	}

	if repo == nil {
		return report, nil
	}
	for name, tags := range baselineStackTags {
		art, err := repo.GetByName(ctx, name)
		if err != nil {
			continue
		}
		if mergeOntologyRefs(&art.OntologyRefs, tags) {
			if _, err := repo.Upsert(ctx, art, repository.UpsertOptions{RefreshMetadata: true}); err != nil {
				return report, fmt.Errorf("tag baseline %s: %w", name, err)
			}
			report.ArtifactsTagged++
		}
	}
	return report, nil
}

func mergeOntologyRefs(refs *[]string, add []string) bool {
	seen := map[string]bool{}
	for _, r := range *refs {
		seen[r] = true
	}
	changed := false
	for _, r := range add {
		if seen[r] {
			continue
		}
		*refs = append(*refs, r)
		seen[r] = true
		changed = true
	}
	return changed
}
