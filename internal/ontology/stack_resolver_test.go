package ontology

import (
	"context"
	"testing"
)

func TestStackResolverTokenAndGraph(t *testing.T) {
	ctx := context.Background()
	ont, _ := setupOntologyDB(t)

	react, err := ont.CreateEntityType(ctx, EntityType{
		Name: "react",
		Kind: KindDSLTool,
		Schema: map[string]any{"description": "React UI library"},
	})
	if err != nil {
		t.Fatal(err)
	}
	forms, err := ont.CreateEntityType(ctx, EntityType{
		Name: "react-hook-form",
		Kind: KindSkill,
		Schema: map[string]any{"description": "React Hook Form validation"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ont.CreateRelation(ctx, Relation{
		FromEntityID: react.ID,
		ToEntityID:   forms.ID,
		Type:         RelationComposedOf,
	}); err != nil {
		t.Fatal(err)
	}

	resolver := NewStackResolver(ont, HashStackEmbedder{})
	got, err := resolver.Resolve(ctx, []string{"react"})
	if err != nil {
		t.Fatal(err)
	}
	names := map[string]bool{}
	for _, ref := range got.ExpandedRefs {
		names[ref] = true
	}
	if !names["stack.react"] || !names["react"] {
		t.Fatalf("expanded = %v, want stack.react + react", got.ExpandedRefs)
	}
	if !names["react-hook-form"] {
		t.Fatalf("graph expansion missing react-hook-form, got %v", got.ExpandedRefs)
	}
}
