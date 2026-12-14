package catalog

import (
	"context"
	"errors"
	"fmt"
	"regexp"

	"github.com/aes-platform/aes/internal/repository"
)

// ErrNotPackage is returned when resolution is asked for a non-package artifact.
var ErrNotPackage = errors.New("artifact is not a package")

// Store is the artifact read surface needed to resolve a package.
// *repository.Store satisfies it.
type Store interface {
	Get(ctx context.Context, id string) (repository.Artifact, error)
	GetByName(ctx context.Context, name string) (repository.Artifact, error)
}

// RevisionStore reads stored revisions. *repository.Store satisfies it.
// A Store without it can only deliver the current row, which is how unit
// fakes behave: the current row is treated as the published revision.
type RevisionStore interface {
	PublishedOf(ctx context.Context, a repository.Artifact) (repository.Artifact, error)
	Revision(ctx context.Context, artifactID, hash string) (repository.Artifact, error)
}

// ResolvedAtom is one member of a resolved package.
type ResolvedAtom struct {
	// Pin is the package pin that produced this atom. For OpenSpec
	// documents it is the pin of the enclosing change.
	Pin      PackagePin
	Artifact repository.Artifact
	// ChangeID is the OpenSpec change this atom belongs to, set only for
	// documents expanded out of an openspec_change pin.
	ChangeID string
	// Role is the OpenSpec document role (proposal, design, tasks, spec).
	Role string
	// Capability names the delta spec folder when Role is `spec`.
	Capability string
	// Via names the release this atom came from (`pkg@1.2.0`), empty for
	// the package's own pins.
	Via string
}

// IsOpenSpecDocument reports whether the atom came from expanding a change.
func (a ResolvedAtom) IsOpenSpecDocument() bool { return a.ChangeID != "" && a.Role != "" }

// ResolveOptions tunes resolution.
type ResolveOptions struct {
	// Releases resolves package includes. Nil makes a package with
	// includes fail to resolve.
	Releases ReleaseReader
	// Drafts previews an unreleased set: an atom that was never published
	// resolves to its current draft instead of failing. Releases and
	// project resolution never set it.
	Drafts bool
}

var uuidRe = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

// ResolvePackage expands a package draft into a flat list of atoms: the
// atoms of every included release first (in include order), then its own
// pins, recursing into openspec_change pins so their proposal, design,
// tasks and spec documents become atoms of their own. A pin without a
// revision resolves to the latest published revision; a pin with one
// resolves to exactly that revision. Duplicate artifacts are kept once.
func ResolvePackage(ctx context.Context, store Store, pkg repository.Artifact, opts ...ResolveOptions) ([]ResolvedAtom, error) {
	var opt ResolveOptions
	if len(opts) > 0 {
		opt = opts[0]
	}
	if pkg.Type != repository.TypePackage {
		return nil, fmt.Errorf("%w: %s is %q", ErrNotPackage, pkg.Name, pkg.Type)
	}
	content, err := ParsePackageContent(pkg.Content)
	if err != nil {
		return nil, fmt.Errorf("package %s: %w", pkg.Name, err)
	}

	var out []ResolvedAtom
	seen := map[string]bool{}
	appendAtom := func(atom ResolvedAtom) {
		key := atom.Artifact.ID + "|" + atom.Role
		if seen[key] {
			return
		}
		seen[key] = true
		out = append(out, atom)
	}

	if len(content.Includes) > 0 {
		if opt.Releases == nil {
			return nil, fmt.Errorf("package %s: includes need a release reader", pkg.Name)
		}
		for _, inc := range content.Includes {
			if inc.Package == pkg.Name {
				return nil, fmt.Errorf("package %s: includes itself", pkg.Name)
			}
			rel, err := opt.Releases.Match(ctx, inc.Package, inc.Version)
			if err != nil {
				return nil, fmt.Errorf("package %s include %s@%s: %w", pkg.Name, inc.Package, rangeLabel(inc.Version), err)
			}
			if path := rel.includesPackage(pkg.Name); path != "" {
				return nil, fmt.Errorf("%w: %s → %s", ErrIncludeCycle, pkg.Name, path)
			}
			atoms, err := LoadRelease(ctx, store, rel)
			if err != nil {
				return nil, fmt.Errorf("package %s include %s@%s: %w", pkg.Name, inc.Package, rel.Version, err)
			}
			for _, atom := range atoms {
				appendAtom(atom)
			}
		}
	}

	for _, pin := range content.Pins {
		want, err := pinType(pin.Kind)
		if err != nil {
			return nil, fmt.Errorf("package %s pin %s: %w", pkg.Name, pin, err)
		}
		art, err := resolvePin(ctx, store, pin, want, opt.Drafts)
		if err != nil {
			return nil, fmt.Errorf("package %s pin %s: %w", pkg.Name, pin, err)
		}
		if want != repository.TypeOpenSpecChange {
			appendAtom(ResolvedAtom{Pin: pin, Artifact: art})
			continue
		}
		docs, err := resolveChange(ctx, store, pin, art, opt)
		if err != nil {
			return nil, fmt.Errorf("package %s pin %s: %w", pkg.Name, pin, err)
		}
		for _, doc := range docs {
			appendAtom(doc)
		}
	}
	return out, nil
}

// resolveChange expands one openspec_change artifact into its documents.
func resolveChange(ctx context.Context, store Store, pin PackagePin, change repository.Artifact, opt ResolveOptions) ([]ResolvedAtom, error) {
	content, err := Decode[OpenSpecChangeContent](change.Content)
	if err != nil {
		return nil, err
	}
	changeID := content.ChangeID
	if changeID == "" {
		changeID = change.Name
	}
	if len(content.Artifacts) == 0 {
		return nil, fmt.Errorf("openspec change %s has no documents", changeID)
	}

	out := make([]ResolvedAtom, 0, len(content.Artifacts))
	for _, ref := range content.Artifacts {
		if ref.Role == "" {
			return nil, fmt.Errorf("openspec change %s: document %q has no role", changeID, ref.ArtifactID)
		}
		docPin := PackagePin{Kind: KindOpenSpecDocument, ID: ref.ArtifactID}
		if IsRevision(ref.Version) {
			docPin.Revision = ref.Version
		}
		art, err := resolvePin(ctx, store, docPin, "", opt.Drafts)
		if err != nil {
			return nil, fmt.Errorf("openspec change %s: %w", changeID, err)
		}
		doc, err := Decode[OpenSpecDocumentContent](art.Content)
		if err != nil {
			return nil, fmt.Errorf("openspec change %s document %s: %w", changeID, ref.ArtifactID, err)
		}
		if doc.Body == "" {
			return nil, fmt.Errorf("openspec change %s document %s has empty body", changeID, ref.ArtifactID)
		}
		out = append(out, ResolvedAtom{
			Pin:        pin,
			Artifact:   art,
			ChangeID:   changeID,
			Role:       ref.Role,
			Capability: doc.Capability,
		})
	}
	return out, nil
}

// resolvePin looks an artifact up by name, then by id, verifies the
// declared kind, and returns the revision the pin asks for: the frozen
// revision when set, otherwise the latest published one.
func resolvePin(ctx context.Context, store Store, pin PackagePin, want repository.Type, drafts bool) (repository.Artifact, error) {
	art, err := store.GetByName(ctx, pin.ID)
	if errors.Is(err, repository.ErrNotFound) && uuidRe.MatchString(pin.ID) {
		art, err = store.Get(ctx, pin.ID)
	}
	if err != nil {
		return repository.Artifact{}, err
	}
	if want != "" && art.Type != want {
		return repository.Artifact{}, fmt.Errorf("resolved %s has type %q, want %q", art.Name, art.Type, want)
	}
	if pin.Revision != "" {
		return revisionOf(ctx, store, art, pin.Revision)
	}
	if drafts && art.Status == repository.StatusDraft && art.PublishedHash == "" {
		return art, nil
	}
	return publishedOf(ctx, store, art)
}

// ErrNotDeliverable is returned when resolve-by-name finds nothing it may
// deliver: the atom was never published, or it is deprecated.
var ErrNotDeliverable = errors.New("not deliverable")

// publishedOf returns the published revision of art for resolve-by-name.
func publishedOf(ctx context.Context, store Store, art repository.Artifact) (repository.Artifact, error) {
	if art.Status == repository.StatusDeprecated {
		return repository.Artifact{}, fmt.Errorf("%w: %s is deprecated", ErrNotDeliverable, art.Name)
	}
	revs, ok := store.(RevisionStore)
	if !ok {
		if art.Status != repository.StatusPublished && art.PublishedHash == "" {
			return repository.Artifact{}, fmt.Errorf("%w: %s is %s and was never published", ErrNotDeliverable, art.Name, art.Status)
		}
		return art, nil
	}
	if art.PublishedHash == "" {
		return repository.Artifact{}, fmt.Errorf("%w: %s is %s and was never published", ErrNotDeliverable, art.Name, art.Status)
	}
	return revs.PublishedOf(ctx, art)
}

// revisionOf returns one frozen revision of art, whatever its status.
func revisionOf(ctx context.Context, store Store, art repository.Artifact, hash string) (repository.Artifact, error) {
	revs, ok := store.(RevisionStore)
	if !ok {
		if len(hash) >= 7 && len(art.ContentHash) >= len(hash) && art.ContentHash[:len(hash)] == hash {
			return art, nil
		}
		return repository.Artifact{}, fmt.Errorf("%w: %s@%s", repository.ErrNotFound, art.Name, hash)
	}
	return revs.Revision(ctx, art.ID, hash)
}

// pinType maps a pin kind onto the artifact type it must resolve to.
func pinType(kind string) (repository.Type, error) {
	switch kind {
	case KindRule:
		return repository.TypeRule, nil
	case KindSkill:
		return repository.TypeSkill, nil
	case KindPrompt:
		return repository.TypePrompt, nil
	case KindTool:
		return repository.TypeTool, nil
	case KindOpenSpecChange:
		return repository.TypeOpenSpecChange, nil
	case KindPackage:
		return "", errors.New("nested packages are not supported")
	case "":
		return "", errors.New("pin kind is required")
	default:
		return "", fmt.Errorf("unknown pin kind %q", kind)
	}
}
