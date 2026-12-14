package project

import (
	"context"
	"errors"
	"time"

	"github.com/aes-platform/aes/internal/catalog"
	"github.com/aes-platform/aes/internal/repository"
)

// ErrNotFound is returned by registries for unknown packages, releases and atoms.
var ErrNotFound = errors.New("not found")

// Artifact is the wire form of one revision of an atom.
type Artifact struct {
	ID          string         `json:"id"`
	Type        string         `json:"type"`
	Name        string         `json:"name"`
	Description string         `json:"description,omitempty"`
	Label       string         `json:"label,omitempty"`
	Revision    string         `json:"revision"`
	Content     map[string]any `json:"content"`
}

// Atom is one atom as the registry delivers it: where it sits in a
// release, the revision body, and the atom's current registry state.
type Atom struct {
	catalog.ReleaseAtom
	// Status is the atom's current lifecycle status.
	Status string `json:"status"`
	// Published is the atom's current published revision, which may be
	// newer than the frozen Revision.
	Published string   `json:"published_revision,omitempty"`
	Artifact  Artifact `json:"artifact"`
	// Contract is the atom's contract at this revision (declared plus
	// inferred), when the registry computes it.
	Contract *catalog.Contract `json:"contract,omitempty"`
}

// Repository converts the wire artifact back into the domain artifact the
// renderer works with.
func (a Atom) Repository() repository.Artifact {
	return repository.Artifact{
		ID:          a.Artifact.ID,
		Type:        repository.Type(a.Artifact.Type),
		Status:      repository.Status(a.Status),
		Name:        a.Artifact.Name,
		Description: a.Artifact.Description,
		Version:     a.Artifact.Label,
		ContentHash: a.Artifact.Revision,
		Content:     a.Artifact.Content,
	}
}

// Release is a package release with its atom bodies.
type Release struct {
	Package   string                   `json:"package"`
	Version   string                   `json:"version"`
	Digest    string                   `json:"digest"`
	Notes     string                   `json:"notes,omitempty"`
	CreatedAt time.Time                `json:"created_at"`
	Includes  []catalog.ReleaseInclude `json:"includes,omitempty"`
	Atoms     []Atom                   `json:"atoms"`
}

// Registry is the read surface a project needs. The HTTP client in the
// CLI and the server-side adapter behind MCP both implement it.
type Registry interface {
	// Versions lists the release versions of a package.
	Versions(ctx context.Context, pkg string) ([]string, error)
	// Release returns one release (exact version) with atom bodies.
	Release(ctx context.Context, pkg, version string) (Release, error)
	// Atom returns an atom at a revision, or at its published revision
	// when revision is empty.
	Atom(ctx context.Context, ref Ref, revision string) (Atom, error)
	// Providers lists `kind:name` of published atoms that provide a
	// capability.
	Providers(ctx context.Context, capability string) ([]string, error)
}

// Proposer sends local edits back as draft revisions.
type Proposer interface {
	Propose(ctx context.Context, p Proposal) (ProposalResult, error)
}

// Proposal is one locally edited atom.
type Proposal struct {
	Ref     string         `json:"ref"`
	Parent  string         `json:"parent"`
	Content map[string]any `json:"content"`
	Actor   string         `json:"actor,omitempty"`
	Note    string         `json:"note,omitempty"`
}

// ProposalResult reports the stored draft.
type ProposalResult struct {
	Ref       string `json:"ref"`
	Revision  string `json:"revision"`
	Parent    string `json:"parent"`
	Status    string `json:"status"`
	Unchanged bool   `json:"unchanged,omitempty"`
	// Stale is set when the registry already had a revision newer than
	// Parent; the draft still records Parent so the operator can merge.
	Stale bool `json:"stale,omitempty"`
}
