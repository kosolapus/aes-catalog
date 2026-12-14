package project

import (
	"context"
	"fmt"

	"github.com/aes-platform/aes/internal/catalog"
)

// Resolved is one atom chosen for the project.
type Resolved struct {
	Atom
	// Source is the manifest source label that brought it in.
	Source string
}

// Resolution is the outcome of resolving a manifest.
type Resolution struct {
	Packages map[string]string
	Atoms    []Resolved
	// Findings raised while resolving (duplicate atoms at different
	// revisions); they join the check report.
	Findings []Finding
}

// Resolve picks, for every source, the newest published release or
// revision that satisfies it, then applies exclude and alias.
func Resolve(ctx context.Context, m Manifest, reg Registry) (Resolution, error) {
	res := Resolution{Packages: map[string]string{}}
	for _, src := range m.Sources {
		switch {
		case src.Package != "":
			versions, err := reg.Versions(ctx, src.Package)
			if err != nil {
				return Resolution{}, fmt.Errorf("source %s: %w", src.Label(), err)
			}
			rng, err := catalog.ParseRange(src.Version)
			if err != nil {
				return Resolution{}, fmt.Errorf("source %s: %w", src.Label(), err)
			}
			best, ok := rng.Best(versions)
			if !ok {
				return Resolution{}, fmt.Errorf("source %s: %w: no release matches (have %v)", src.Label(), ErrNotFound, versions)
			}
			rel, err := reg.Release(ctx, src.Package, best)
			if err != nil {
				return Resolution{}, fmt.Errorf("source %s: %w", src.Label(), err)
			}
			res.Packages[rel.Package] = rel.Version
			for _, a := range rel.Atoms {
				if a.Via == "" {
					a.Via = rel.Package + "@" + rel.Version
				}
				res.add(Resolved{Atom: a, Source: rel.Package + "@" + rel.Version})
			}
		default:
			ref, err := ParseRef(src.Atom)
			if err != nil {
				return Resolution{}, err
			}
			atoms, err := atomSource(ctx, reg, ref, src.Revision)
			if err != nil {
				return Resolution{}, fmt.Errorf("source %s: %w", src.Label(), err)
			}
			for _, a := range atoms {
				res.add(Resolved{Atom: a, Source: src.Label()})
			}
		}
	}
	res.apply(m)
	return res, nil
}

// atomSource fetches a single-atom source. An openspec_change expands into
// its documents at their published revisions.
func atomSource(ctx context.Context, reg Registry, ref Ref, revision string) ([]Atom, error) {
	a, err := reg.Atom(ctx, ref, revision)
	if err != nil {
		return nil, err
	}
	if ref.Kind != catalog.KindOpenSpecChange {
		a.Kind = ref.Kind
		return []Atom{a}, nil
	}
	change, err := catalog.ParseOpenSpecChangeContent(a.Artifact.Content)
	if err != nil {
		return nil, err
	}
	changeID := change.ChangeID
	if changeID == "" {
		changeID = a.Artifact.Name
	}
	var out []Atom
	for _, doc := range change.Artifacts {
		rev := ""
		if catalog.IsRevision(doc.Version) {
			rev = doc.Version
		}
		d, err := reg.Atom(ctx, Ref{Kind: catalog.KindOpenSpecDocument, Name: doc.ArtifactID}, rev)
		if err != nil {
			return nil, fmt.Errorf("openspec change %s: %w", changeID, err)
		}
		body, err := catalog.Decode[catalog.OpenSpecDocumentContent](d.Artifact.Content)
		if err != nil {
			return nil, err
		}
		d.Kind = catalog.KindOpenSpecDocument
		d.ChangeID, d.DocRole, d.Capability = changeID, doc.Role, body.Capability
		out = append(out, d)
	}
	return out, nil
}

// ResolveFrozen rebuilds the resolution recorded in a lock: every atom at
// its locked revision, no range resolution.
func ResolveFrozen(ctx context.Context, m Manifest, lock Lock, reg Registry) (Resolution, error) {
	res := Resolution{Packages: map[string]string{}}
	for k, v := range lock.Packages {
		res.Packages[k] = v
	}
	for _, la := range lock.Atoms {
		kind := la.Kind
		a, err := reg.Atom(ctx, Ref{Kind: kind, Name: la.Name}, la.Revision)
		if err != nil {
			return Resolution{}, fmt.Errorf("locked %s@%s: %w", la.Ref(), catalog.ShortHash(la.Revision), err)
		}
		a.ReleaseAtom = la.ReleaseAtom
		res.Atoms = append(res.Atoms, Resolved{Atom: a, Source: la.Source})
	}
	res.apply(m)
	return res, nil
}

func atomKey(a Atom) string {
	if a.ArtifactID != "" {
		return a.ArtifactID + "|" + a.DocRole + "|" + a.Capability
	}
	return a.Ref() + "|" + a.DocRole + "|" + a.Capability
}

// add keeps the first occurrence of an atom; a second occurrence at a
// different revision is a finding.
func (r *Resolution) add(x Resolved) {
	for _, have := range r.Atoms {
		if atomKey(have.Atom) != atomKey(x.Atom) {
			continue
		}
		if have.Revision != x.Revision {
			r.Findings = append(r.Findings, Finding{
				ID: "conflict.revision", Severity: SevWarning, Atom: x.Ref(),
				Message: fmt.Sprintf("%s comes from %s at %s and from %s at %s; keeping %s",
					x.Ref(), have.Source, catalog.ShortHash(have.Revision), x.Source, catalog.ShortHash(x.Revision), catalog.ShortHash(have.Revision)),
				Hint: "Drop one source, or pin the atom explicitly in sources.",
			})
		}
		return
	}
	r.Atoms = append(r.Atoms, x)
}

// apply removes excluded atoms and sets aliases.
func (r *Resolution) apply(m Manifest) {
	excluded := map[string]bool{}
	for _, e := range m.Exclude {
		excluded[e] = true
	}
	out := r.Atoms[:0]
	for _, a := range r.Atoms {
		if excluded[a.Ref()] || (a.ChangeID != "" && excluded[catalog.KindOpenSpecChange+":"+a.ChangeID]) {
			continue
		}
		if alias, ok := m.Alias[a.Ref()]; ok {
			a.Alias = alias
		}
		out = append(out, a)
	}
	r.Atoms = out
}

// Snapshot builds the renderer input for the resolution.
func (r Resolution) Snapshot(name, description string) catalog.Snapshot {
	atoms := make([]catalog.ResolvedAtom, 0, len(r.Atoms))
	for _, a := range r.Atoms {
		atoms = append(atoms, catalog.ResolvedAtom{
			Pin:        catalog.PackagePin{Kind: a.Kind, ID: a.Name, Revision: a.Revision, Alias: a.Alias, Role: a.PinRole},
			Artifact:   a.Repository(),
			ChangeID:   a.ChangeID,
			Role:       a.DocRole,
			Capability: a.Capability,
			Via:        a.Via,
		})
	}
	frozen := make([]catalog.ReleaseAtom, 0, len(r.Atoms))
	for _, a := range r.Atoms {
		frozen = append(frozen, a.ReleaseAtom)
	}
	return catalog.Snapshot{
		Name:        name,
		Version:     "1.0.0",
		Description: description,
		Digest:      catalog.ReleaseDigest(name, "project", frozen),
		Atoms:       atoms,
	}
}
