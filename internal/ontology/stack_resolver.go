package ontology

import (
	"context"
	"fmt"
	"sort"
	"strings"
)

const stackVectorMatchThreshold = 0.72

// StackResolveResult is the outcome of resolving technology stack tokens.
type StackResolveResult struct {
	// ExpandedRefs are ontology refs merged into session context (entity names, stack.*, domain.*).
	ExpandedRefs []string
	// Matched maps each stack token to matched ontology entity or taxonomy names.
	Matched map[string][]string
	// Unmatched stack tokens with no ontology hit (unknown domain/stack is OK).
	Unmatched []string
}

// EntityCatalog is the read surface StackResolver needs from ontology storage.
type EntityCatalog interface {
	ListEntityTypes(ctx context.Context, kind Kind) ([]EntityType, error)
	ListTaxonomyDomains(ctx context.Context) ([]TaxonomyDomain, error)
	ListOutgoingRelations(ctx context.Context, entityID string, relType RelationType) ([]Relation, error)
	GetEntityType(ctx context.Context, id string) (EntityType, error)
}

// StackResolver maps project technology stack items to ontology graph refs.
type StackResolver struct {
	catalog  EntityCatalog
	embedder StackEmbedder
}

// NewStackResolver wires vector + graph stack resolution.
func NewStackResolver(catalog EntityCatalog, embedder StackEmbedder) *StackResolver {
	if embedder == nil {
		embedder = HashStackEmbedder{}
	}
	return &StackResolver{catalog: catalog, embedder: embedder}
}

// Resolve expands each stack item via token + vector match, then one-hop graph traversal.
func (r *StackResolver) Resolve(ctx context.Context, stack []string) (StackResolveResult, error) {
	out := StackResolveResult{Matched: map[string][]string{}}
	if r == nil || r.catalog == nil || len(stack) == 0 {
		return out, nil
	}

	types, err := r.catalog.ListEntityTypes(ctx, "")
	if err != nil {
		return out, fmt.Errorf("list entity types: %w", err)
	}
	domains, err := r.catalog.ListTaxonomyDomains(ctx)
	if err != nil {
		return out, fmt.Errorf("list taxonomy domains: %w", err)
	}

	seen := map[string]bool{}
	add := func(ref string) {
		if ref == "" || seen[ref] {
			return
		}
		seen[ref] = true
		out.ExpandedRefs = append(out.ExpandedRefs, ref)
	}

	for _, raw := range stack {
		token := normalizeToken(raw)
		if token == "" {
			continue
		}
		add("stack." + token)

		matches := r.matchStackItem(ctx, token, types, domains)
		if len(matches) == 0 {
			out.Unmatched = append(out.Unmatched, token)
			continue
		}
		out.Matched[token] = append([]string{}, matches...)
		for _, name := range matches {
			add(name)
			if err := r.expandGraph(ctx, name, types, add); err != nil {
				return out, err
			}
		}
	}

	sort.Strings(out.ExpandedRefs)
	sort.Strings(out.Unmatched)
	return out, nil
}

func (r *StackResolver) matchStackItem(ctx context.Context, token string, types []EntityType, domains []TaxonomyDomain) []string {
	seen := map[string]bool{}
	var matches []string
	add := func(name string) {
		name = strings.TrimSpace(name)
		if name == "" || seen[name] {
			return
		}
		seen[name] = true
		matches = append(matches, name)
	}

	for _, et := range types {
		if tokenMatch(token, et.Name) {
			add(et.Name)
		}
	}
	for _, d := range domains {
		if tokenMatch(token, d.Name) || tokenMatch(token, strings.TrimPrefix(d.Name, "domain.")) {
			add(d.Name)
		}
	}

	queryVec, err := r.embedder.Embed(ctx, token)
	if err == nil {
		type scored struct {
			name  string
			score float64
		}
		var ranked []scored
		for _, et := range types {
			text := et.Name + " " + schemaDescription(et.Schema)
			vec, err := r.embedder.Embed(ctx, text)
			if err != nil {
				continue
			}
			if sim := cosineSimilarity(queryVec, vec); sim >= stackVectorMatchThreshold {
				ranked = append(ranked, scored{name: et.Name, score: sim})
			}
		}
		sort.Slice(ranked, func(i, j int) bool { return ranked[i].score > ranked[j].score })
		for _, s := range ranked {
			add(s.name)
		}
	}
	return matches
}

func (r *StackResolver) expandGraph(ctx context.Context, entityName string, types []EntityType, add func(string)) error {
	var etID string
	for _, et := range types {
		if et.Name == entityName {
			etID = et.ID
			break
		}
	}
	if etID == "" {
		return nil
	}
	for _, relType := range []RelationType{RelationComposedOf, RelationRequires} {
		rels, err := r.catalog.ListOutgoingRelations(ctx, etID, relType)
		if err != nil {
			return fmt.Errorf("list %s for %s: %w", relType, entityName, err)
		}
		for _, rel := range rels {
			child, err := r.catalog.GetEntityType(ctx, rel.ToEntityID)
			if err != nil {
				continue
			}
			add(child.Name)
		}
	}
	return nil
}

func tokenMatch(token, candidate string) bool {
	c := normalizeToken(candidate)
	if c == "" {
		return false
	}
	if c == token {
		return true
	}
	return strings.Contains(c, token) || strings.Contains(token, c)
}

func schemaDescription(schema map[string]any) string {
	if schema == nil {
		return ""
	}
	if d, ok := schema["description"].(string); ok {
		return d
	}
	return ""
}

// MergeTaskContextRefs combines base task context refs with stack graph expansion.
func MergeTaskContextRefs(base []string, stack StackResolveResult) []string {
	seen := map[string]bool{}
	var out []string
	add := func(ref string) {
		if ref == "" || seen[ref] {
			return
		}
		seen[ref] = true
		out = append(out, ref)
	}
	for _, r := range base {
		add(r)
	}
	for _, r := range stack.ExpandedRefs {
		add(r)
	}
	sort.Strings(out)
	return out
}
