// Package registryhttp serves the registry surface a project consumes:
// package releases, atom revisions, capability providers, stateless project
// checks and proposals. Local adapts the server's stores to the
// project.Registry interface so MCP and the HTTP API share one code path.
package registryhttp

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"

	"github.com/aes-platform/aes/internal/catalog"
	"github.com/aes-platform/aes/internal/project"
	"github.com/aes-platform/aes/internal/repository"
)

// Store is the artifact access the registry needs. *repository.Store
// satisfies it.
type Store interface {
	catalog.Store
	catalog.RevisionStore
	List(ctx context.Context, f repository.ListFilter) ([]repository.Artifact, error)
	Upsert(ctx context.Context, a repository.Artifact, opts ...repository.UpsertOptions) (repository.Artifact, error)
	UpdateStatus(ctx context.Context, id string, to repository.Status, meta ...repository.TransitionMeta) error
	VersionHistory(ctx context.Context, artifactID string) ([]repository.ArtifactVersion, error)
}

// Releases is the release access the registry needs. *catalog.ReleaseStore
// satisfies it.
type Releases interface {
	catalog.ReleaseReader
	List(ctx context.Context, pkg string) ([]catalog.Release, error)
	Get(ctx context.Context, pkg, version string) (catalog.Release, error)
	Plan(ctx context.Context, store catalog.Store, pkg repository.Artifact, req catalog.PublishRequest) (catalog.PublishPlan, error)
	Publish(ctx context.Context, store catalog.Store, pkg repository.Artifact, req catalog.PublishRequest) (catalog.PublishPlan, error)
}

// Local implements project.Registry and project.Proposer over the stores.
type Local struct {
	Store    Store
	Releases Releases
}

var _ project.Registry = (*Local)(nil)
var _ project.Proposer = (*Local)(nil)

// typeOfKind maps a catalog kind onto the artifact type it must have; ""
// skips the check (OpenSpec documents).
func typeOfKind(kind string) (repository.Type, error) {
	switch kind {
	case catalog.KindRule:
		return repository.TypeRule, nil
	case catalog.KindSkill:
		return repository.TypeSkill, nil
	case catalog.KindPrompt:
		return repository.TypePrompt, nil
	case catalog.KindTool:
		return repository.TypeTool, nil
	case catalog.KindOpenSpecChange:
		return repository.TypeOpenSpecChange, nil
	case catalog.KindPackage:
		return repository.TypePackage, nil
	case catalog.KindOpenSpecDocument:
		return "", nil
	}
	return "", fmt.Errorf("unknown kind %q", kind)
}

func notFound(err error) error {
	if errors.Is(err, repository.ErrNotFound) || errors.Is(err, catalog.ErrReleaseNotFound) || errors.Is(err, repository.ErrNotPublished) {
		return fmt.Errorf("%w: %v", project.ErrNotFound, err)
	}
	return err
}

// Versions implements project.Registry.
func (l *Local) Versions(ctx context.Context, pkg string) ([]string, error) {
	art, err := l.Store.GetByName(ctx, pkg)
	if err != nil {
		return nil, notFound(err)
	}
	if art.Type != repository.TypePackage {
		return nil, fmt.Errorf("%w: %s is a %s, not a package", project.ErrNotFound, pkg, art.Type)
	}
	rels, err := l.Releases.List(ctx, pkg)
	if err != nil {
		return nil, err
	}
	out := make([]string, 0, len(rels))
	for _, r := range rels {
		out = append(out, r.Version)
	}
	return out, nil
}

// Release implements project.Registry. version may also be a range.
func (l *Local) Release(ctx context.Context, pkg, version string) (project.Release, error) {
	rel, err := l.Releases.Get(ctx, pkg, version)
	if errors.Is(err, catalog.ErrReleaseNotFound) {
		rel, err = l.Releases.Match(ctx, pkg, version)
	}
	if err != nil {
		return project.Release{}, notFound(err)
	}
	return l.wireRelease(ctx, rel)
}

func (l *Local) wireRelease(ctx context.Context, rel catalog.Release) (project.Release, error) {
	out := project.Release{
		Package: rel.Package, Version: rel.Version, Digest: rel.Digest, Notes: rel.Notes,
		CreatedAt: rel.CreatedAt, Includes: rel.Includes, Atoms: make([]project.Atom, 0, len(rel.Atoms)),
	}
	for _, ra := range rel.Atoms {
		art, err := l.Store.Get(ctx, ra.ArtifactID)
		if err != nil {
			return project.Release{}, fmt.Errorf("%s: %w", ra.Ref(), notFound(err))
		}
		rev, err := l.Store.Revision(ctx, art.ID, ra.Revision)
		if err != nil {
			return project.Release{}, fmt.Errorf("%s: %w", ra.Ref(), notFound(err))
		}
		out.Atoms = append(out.Atoms, wireAtom(ra, art, rev))
	}
	return out, nil
}

func wireAtom(ra catalog.ReleaseAtom, current, rev repository.Artifact) project.Atom {
	ct := catalog.ContractOf(rev)
	a := project.Atom{
		ReleaseAtom: ra,
		Status:      string(current.Status),
		Published:   current.PublishedHash,
		Artifact: project.Artifact{
			ID: rev.ID, Type: string(rev.Type), Name: rev.Name, Description: rev.Description,
			Label: rev.Version, Revision: rev.ContentHash, Content: rev.Content,
		},
	}
	if !ct.IsZero() {
		a.Contract = &ct
	}
	return a
}

// Atom implements project.Registry. Without a revision it returns the
// published revision and refuses deprecated or never-published atoms.
func (l *Local) Atom(ctx context.Context, ref project.Ref, revision string) (project.Atom, error) {
	want, err := typeOfKind(ref.Kind)
	if err != nil {
		return project.Atom{}, err
	}
	art, err := l.Store.GetByName(ctx, ref.Name)
	if err != nil {
		return project.Atom{}, notFound(err)
	}
	if want != "" && art.Type != want {
		return project.Atom{}, fmt.Errorf("%w: %s is a %s, not a %s", project.ErrNotFound, ref.Name, art.Type, ref.Kind)
	}
	var rev repository.Artifact
	if revision != "" {
		rev, err = l.Store.Revision(ctx, art.ID, revision)
	} else {
		if art.Status == repository.StatusDeprecated {
			return project.Atom{}, fmt.Errorf("%w: %s is deprecated", project.ErrNotFound, ref)
		}
		rev, err = l.Store.PublishedOf(ctx, art)
	}
	if err != nil {
		return project.Atom{}, notFound(err)
	}
	ra := catalog.ReleaseAtom{Kind: ref.Kind, Name: art.Name, ArtifactID: art.ID, Revision: rev.ContentHash, Label: rev.Version}
	return wireAtom(ra, art, rev), nil
}

// Providers implements project.Registry.
func (l *Local) Providers(ctx context.Context, capability string) ([]string, error) {
	capability = catalog.NormalizeCapability(capability)
	arts, err := l.Store.List(ctx, repository.ListFilter{Limit: 2000})
	if err != nil {
		return nil, err
	}
	var out []string
	for _, a := range arts {
		if a.Type == repository.TypePackage || a.Status == repository.StatusDeprecated || a.PublishedHash == "" {
			continue
		}
		for _, p := range catalog.ContractOf(a).Provides {
			if p == capability {
				out = append(out, kindOf(a)+":"+a.Name)
				break
			}
		}
	}
	sort.Strings(out)
	return out, nil
}

func kindOf(a repository.Artifact) string {
	if k, ok := a.Content["catalog_kind"].(string); ok && k != "" {
		return k
	}
	return string(a.Type)
}

// Propose implements project.Proposer: the content lands as a draft
// revision whose parent is the revision the project had locked.
func (l *Local) Propose(ctx context.Context, p project.Proposal) (project.ProposalResult, error) {
	ref, err := project.ParseRef(p.Ref)
	if err != nil {
		return project.ProposalResult{}, err
	}
	want, err := typeOfKind(ref.Kind)
	if err != nil {
		return project.ProposalResult{}, err
	}
	existing, err := l.Store.GetByName(ctx, ref.Name)
	if err != nil {
		return project.ProposalResult{}, notFound(err)
	}
	if want != "" && existing.Type != want {
		return project.ProposalResult{}, fmt.Errorf("%s is a %s, not a %s", ref.Name, existing.Type, ref.Kind)
	}
	if len(p.Content) == 0 {
		return project.ProposalResult{}, errors.New("proposal has no content")
	}
	if p.Parent != "" {
		if _, err := l.Store.Revision(ctx, existing.ID, p.Parent); err != nil {
			return project.ProposalResult{}, fmt.Errorf("parent %s: %w", catalog.ShortHash(p.Parent), notFound(err))
		}
	}
	actor := strings.TrimSpace(p.Actor)
	if actor == "" {
		actor = "aes-cli"
	}
	next := existing
	next.Content = p.Content
	next.ContentHash = ""
	next.Status = repository.StatusDraft
	saved, err := l.Store.Upsert(ctx, next, repository.UpsertOptions{Actor: actor, Parent: p.Parent})
	if err != nil {
		return project.ProposalResult{}, err
	}
	res := project.ProposalResult{
		Ref: ref.String(), Revision: saved.ContentHash, Parent: p.Parent, Status: string(saved.Status),
		Unchanged: saved.ContentHash == existing.ContentHash,
		Stale:     p.Parent != "" && existing.ContentHash != p.Parent && existing.PublishedHash != p.Parent,
	}
	return res, nil
}
