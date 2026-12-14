package seed

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/aes-platform/aes/internal/ontology"
	"github.com/aes-platform/aes/internal/repository"
)

// CatalogRefsReport summarises backfill of ontology tags from catalog artifacts.
type CatalogRefsReport struct {
	TaxonomyUpserted int
	EntitiesCreated  int
	RelationsCreated int
	PackagesAligned  int
	RefsSeen         int
}

// CatalogRefs ensures every distinct artifact ontology_ref exists in taxonomy
// (and package/kind tags as entity types for the graph), then aligns package
// artifact tags with member `package.*` refs used by atoms.
func CatalogRefs(ctx context.Context, ont *ontology.Store, repo *repository.Store) (CatalogRefsReport, error) {
	var report CatalogRefsReport

	arts, err := listAllArtifacts(ctx, repo)
	if err != nil {
		return report, err
	}

	refSet := map[string]struct{}{}
	for _, a := range arts {
		for _, ref := range a.OntologyRefs {
			ref = strings.TrimSpace(ref)
			if ref == "" {
				continue
			}
			refSet[ref] = struct{}{}
		}
	}
	report.RefsSeen = len(refSet)

	roots := map[string]string{
		"domain":  "Task domains",
		"package": "Catalog packages",
		"kind":    "Catalog kinds",
		"source":  "Import sources",
		"scope":   "Artifact scopes",
		"risk":    "Risk levels",
		"action":  "Action classes",
		"stack":   "Stack tags",
		"level":   "Skill levels",
		"tool":    "Tool tags",
		"role":    "Agent roles",
	}
	for name, desc := range roots {
		if err := ont.UpsertTaxonomyDomain(ctx, ontology.TaxonomyDomain{
			Name: name, Description: desc,
		}); err != nil {
			return report, fmt.Errorf("upsert root %s: %w", name, err)
		}
		report.TaxonomyUpserted++
	}

	for ref := range refSet {
		parent := taxonomyParent(ref)
		if err := ont.UpsertTaxonomyDomain(ctx, ontology.TaxonomyDomain{
			Name: ref, Parent: parent, Description: "Imported catalog ref",
		}); err != nil {
			return report, fmt.Errorf("upsert taxonomy %s: %w", ref, err)
		}
		report.TaxonomyUpserted++
	}

	entityIDs := map[string]string{}
	ensureEntity := func(ref string) (string, error) {
		if id, ok := entityIDs[ref]; ok {
			return id, nil
		}
		existing, err := ont.GetEntityTypeByName(ctx, ref)
		if err == nil {
			entityIDs[ref] = existing.ID
			return existing.ID, nil
		}
		if !errors.Is(err, ontology.ErrNotFound) {
			// GetEntityTypeByName may wrap — try create anyway
		}
		kind := ontology.KindSkill
		if ref == "kind.tool" || strings.HasPrefix(ref, "kind.tool.") {
			kind = ontology.KindDSLTool
		}
		created, err := ont.CreateEntityType(ctx, ontology.EntityType{
			Name:   ref,
			Kind:   kind,
			Schema: map[string]any{"type": "object", "title": ref},
		})
		if err != nil {
			existing, getErr := ont.GetEntityTypeByName(ctx, ref)
			if getErr != nil {
				return "", fmt.Errorf("create entity %s: %w", ref, err)
			}
			entityIDs[ref] = existing.ID
			return existing.ID, nil
		}
		entityIDs[ref] = created.ID
		report.EntitiesCreated++
		return created.ID, nil
	}

	for ref := range refSet {
		if !(strings.HasPrefix(ref, "package.") || strings.HasPrefix(ref, "kind.")) {
			continue
		}
		if _, err := ensureEntity(ref); err != nil {
			return report, err
		}
	}

	kindTargets := []string{"kind.skill", "kind.rule", "kind.tool"}
	for ref, fromID := range entityIDs {
		if !strings.HasPrefix(ref, "package.") {
			continue
		}
		for _, kt := range kindTargets {
			toID, ok := entityIDs[kt]
			if !ok {
				id, err := ensureEntity(kt)
				if err != nil {
					continue
				}
				toID = id
			}
			if _, err := ont.CreateRelation(ctx, ontology.Relation{
				FromEntityID: fromID,
				ToEntityID:   toID,
				Type:         ontology.RelationComposedOf,
			}); err != nil {
				continue
			}
			report.RelationsCreated++
		}
	}

	aligned, err := alignPackageRefs(ctx, repo, arts)
	if err != nil {
		return report, err
	}
	report.PackagesAligned = aligned

	// Re-upsert tags introduced during alignment (kind.package, package.cursor-instance).
	arts2, err := listAllArtifacts(ctx, repo)
	if err != nil {
		return report, err
	}
	for _, a := range arts2 {
		for _, ref := range a.OntologyRefs {
			ref = strings.TrimSpace(ref)
			if ref == "" {
				continue
			}
			parent := taxonomyParent(ref)
			if err := ont.UpsertTaxonomyDomain(ctx, ontology.TaxonomyDomain{
				Name: ref, Parent: parent, Description: "Imported catalog ref",
			}); err != nil {
				return report, err
			}
		}
	}
	if _, err := ensureEntity("kind.package"); err != nil {
		// non-fatal for graph cosmetics
		_ = err
	}

	return report, nil
}

func taxonomyParent(ref string) string {
	prefix, _, ok := strings.Cut(ref, ".")
	if !ok || prefix == "" {
		return ""
	}
	return prefix
}

func listAllArtifacts(ctx context.Context, repo *repository.Store) ([]repository.Artifact, error) {
	var out []repository.Artifact
	offset := 0
	const page = 200
	for {
		batch, err := repo.List(ctx, repository.ListFilter{Limit: page, Offset: offset})
		if err != nil {
			return nil, err
		}
		out = append(out, batch...)
		if len(batch) < page {
			break
		}
		offset += page
		if offset > 20000 {
			break
		}
	}
	return out, nil
}

func alignPackageRefs(ctx context.Context, repo *repository.Store, arts []repository.Artifact) (int, error) {
	byPackageTag := map[string]struct{}{}
	for _, a := range arts {
		if a.Type == repository.TypePackage {
			continue
		}
		for _, ref := range a.OntologyRefs {
			if strings.HasPrefix(ref, "package.") {
				byPackageTag[ref] = struct{}{}
			}
		}
	}

	pkgs := map[string]repository.Artifact{}
	for _, a := range arts {
		if a.Type == repository.TypePackage {
			pkgs[a.Name] = a
		}
	}

	aligned := 0
	meta := repository.TransitionMeta{Actor: "seed-catalog-refs", Reason: "align package ontology tags", Trigger: "seed"}
	for tag := range byPackageTag {
		slug := strings.TrimPrefix(tag, "package.")
		pkgName := "pkg-" + strings.ReplaceAll(slug, ".", "-")
		pkg, ok := pkgs[pkgName]
		if !ok {
			pkg, ok = pkgs["pkg."+slug]
			if !ok {
				continue
			}
		}
		refs := uniqueStrings(append(append([]string{}, pkg.OntologyRefs...), tag, "source.cursor-instance", "kind.package"))
		if sameStringSet(refs, pkg.OntologyRefs) {
			continue
		}
		if err := repo.UpdateOntologyRefs(ctx, pkg.ID, refs, meta); err != nil {
			return aligned, fmt.Errorf("align package %s: %w", pkg.Name, err)
		}
		aligned++
	}

	if um, ok := pkgs["pkg.cursor-instance"]; ok {
		refs := uniqueStrings(append(append([]string{}, um.OntologyRefs...),
			"package.cursor-instance", "source.cursor-instance", "kind.package"))
		if !sameStringSet(refs, um.OntologyRefs) {
			if err := repo.UpdateOntologyRefs(ctx, um.ID, refs, meta); err != nil {
				return aligned, err
			}
			aligned++
		}
	}
	return aligned, nil
}

func uniqueStrings(in []string) []string {
	seen := map[string]struct{}{}
	out := make([]string, 0, len(in))
	for _, s := range in {
		s = strings.TrimSpace(s)
		if s == "" {
			continue
		}
		if _, ok := seen[s]; ok {
			continue
		}
		seen[s] = struct{}{}
		out = append(out, s)
	}
	return out
}

func sameStringSet(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	ma := map[string]struct{}{}
	for _, s := range a {
		ma[s] = struct{}{}
	}
	for _, s := range b {
		if _, ok := ma[s]; !ok {
			return false
		}
	}
	return true
}
