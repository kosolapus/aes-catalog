package importer

import (
	"path"
	"sort"
	"strings"

	"github.com/aes-platform/aes/internal/catalog"
	"github.com/aes-platform/aes/internal/repository"
)

// openSpecChanges imports `openspec/changes/<id>/` folders (archive
// excluded): every proposal, design, tasks and delta spec becomes a
// document atom, and the change becomes an openspec_change atom that
// references them. Documents precede their change so it resolves.
func (p *parser) openSpecChanges() []Item {
	const root = "openspec/changes/"
	byChange := map[string][]string{}
	for f := range p.files {
		if !strings.HasPrefix(f, root) || !strings.HasSuffix(f, ".md") {
			continue
		}
		rest := strings.TrimPrefix(f, root)
		id, _, ok := strings.Cut(rest, "/")
		if !ok || id == "archive" {
			continue
		}
		byChange[id] = append(byChange[id], f)
	}
	ids := make([]string, 0, len(byChange))
	for id := range byChange {
		ids = append(ids, id)
	}
	sort.Strings(ids)

	var out []Item
	for _, id := range ids {
		files := byChange[id]
		sort.Strings(files)
		var refs []catalog.OpenSpecArtifactRef
		for _, f := range files {
			role, capability, ok := openSpecRole(strings.TrimPrefix(f, root+id+"/"))
			if !ok {
				continue
			}
			body := string(p.files[f])
			name := id + "-" + role
			if capability != "" {
				name += "-" + capability
			}
			doc := p.item(f, catalog.KindOpenSpecDocument, repository.TypePrompt, name, headline(body), mustEncode(catalog.OpenSpecDocumentContent{
				Role: role, ChangeID: id, Capability: capability, Body: body, CatalogKind: catalog.KindOpenSpecDocument,
			}))
			doc.Alias, doc.Unpinned = "", true
			out = append(out, doc)
			refs = append(refs, catalog.OpenSpecArtifactRef{Role: role, ArtifactID: doc.Artifact.Name})
		}
		if len(refs) == 0 {
			continue
		}
		desc := id
		for _, f := range files {
			if strings.HasSuffix(f, "/proposal.md") {
				desc = headline(string(p.files[f]))
			}
		}
		change := p.item(root+id, catalog.KindOpenSpecChange, repository.TypeOpenSpecChange, id, desc, mustEncode(catalog.OpenSpecChangeContent{
			ChangeID: id, Artifacts: refs, CatalogKind: catalog.KindOpenSpecChange,
		}))
		change.Alias = ""
		out = append(out, change)
	}
	return out
}

// openSpecRole maps a path inside a change folder onto a document role.
func openSpecRole(rel string) (role, capability string, ok bool) {
	switch rel {
	case "proposal.md":
		return catalog.RoleProposal, "", true
	case "design.md":
		return catalog.RoleDesign, "", true
	case "tasks.md":
		return catalog.RoleTasks, "", true
	}
	if strings.HasPrefix(rel, "specs/") && path.Base(rel) == "spec.md" {
		capability = strings.TrimPrefix(path.Dir(rel), "specs/")
		if capability != "" && !strings.Contains(capability, "/") {
			return catalog.RoleSpec, capability, true
		}
	}
	return "", "", false
}
