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
}

// IsOpenSpecDocument reports whether the atom came from expanding a change.
func (a ResolvedAtom) IsOpenSpecDocument() bool { return a.ChangeID != "" && a.Role != "" }

// ResolveOptions tunes which artifacts a package may carry.
type ResolveOptions struct {
	// ApprovedOnly drops the experimental-tool allowance. By default
	// experimental tools resolve, because that is the status federation
	// mirrors produce before an operator approves them.
	ApprovedOnly bool
}

var uuidRe = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

// ResolvePackage expands the pins of a package artifact into a flat list of
// approved atoms, recursing into openspec_change pins so their proposal,
// design, tasks and spec documents become atoms of their own. Pin order is
// preserved and duplicate artifacts are kept once.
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

	for _, pin := range content.Pins {
		want, err := pinType(pin.Kind)
		if err != nil {
			return nil, fmt.Errorf("package %s pin %s: %w", pkg.Name, pin, err)
		}
		art, err := resolvePin(ctx, store, pin, want)
		if err != nil {
			return nil, fmt.Errorf("package %s pin %s: %w", pkg.Name, pin, err)
		}
		if err := checkStatus(art, opt); err != nil {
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
		docPin := PackagePin{Kind: KindOpenSpecDocument, ID: ref.ArtifactID, Version: ref.Version}
		art, err := resolvePin(ctx, store, docPin, "")
		if err != nil {
			return nil, fmt.Errorf("openspec change %s: %w", changeID, err)
		}
		if err := checkStatus(art, opt); err != nil {
			return nil, fmt.Errorf("openspec change %s document %s: %w", changeID, ref.ArtifactID, err)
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

// resolvePin looks an artifact up by name, then by id, and verifies the
// declared kind and version. An empty want skips the type check.
func resolvePin(ctx context.Context, store Store, pin PackagePin, want repository.Type) (repository.Artifact, error) {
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
	if !pin.MatchesVersion(art.Version) {
		return repository.Artifact{}, fmt.Errorf("resolved %s is at version %s, pinned %s", art.Name, art.Version, pin.Version)
	}
	return art, nil
}

// checkStatus enforces the delivery gate: approved atoms, plus experimental
// tools unless the caller asked for approved-only.
func checkStatus(art repository.Artifact, opt ResolveOptions) error {
	if art.Status == repository.StatusApproved {
		return nil
	}
	if !opt.ApprovedOnly && art.Type == repository.TypeTool && art.Status == repository.StatusExperimental {
		return nil
	}
	return fmt.Errorf("resolved %s is %s, want approved", art.Name, art.Status)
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
