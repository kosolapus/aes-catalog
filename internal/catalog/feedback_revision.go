package catalog

import (
	"context"
	"fmt"
	"strings"

	"github.com/aes-platform/aes/internal/repository"
)

// FeedbackTarget is what a rating or comment is about.
type FeedbackTarget struct {
	// Revision is the full content hash of an atom revision, or the release
	// version of a package.
	Revision string
	// Label is the human version label of that revision (atoms) or the
	// release version (packages).
	Label string
}

// ResolveFeedbackTarget picks what feedback on art refers to. requested is
// what the caller used: a revision hash or prefix from .aes/lock.json for an
// atom, a release version for a package. Empty means what projects get
// today: the published revision, or the newest release of a package.
// releases may be nil; packages then fall back to the artifact's revision.
func ResolveFeedbackTarget(ctx context.Context, revs RevisionStore, releases interface {
	List(ctx context.Context, pkg string) ([]Release, error)
}, art repository.Artifact, requested string) (FeedbackTarget, error) {
	requested = strings.TrimPrefix(strings.TrimSpace(requested), "@")
	if art.Type == repository.TypePackage && releases != nil {
		rels, err := releases.List(ctx, art.Name)
		if err != nil {
			return FeedbackTarget{}, err
		}
		for _, r := range rels {
			if requested == "" || r.Version == requested {
				return FeedbackTarget{Revision: r.Version, Label: r.Version}, nil
			}
		}
		if requested != "" {
			return FeedbackTarget{}, fmt.Errorf("%s has no release %s", art.Name, requested)
		}
	}
	if requested != "" {
		rev, err := revs.Revision(ctx, art.ID, requested)
		if err != nil {
			return FeedbackTarget{}, fmt.Errorf("%s has no revision %s: %w", art.Name, requested, err)
		}
		return FeedbackTarget{Revision: rev.ContentHash, Label: rev.Version}, nil
	}
	if art.PublishedHash != "" {
		if rev, err := revs.PublishedOf(ctx, art); err == nil {
			return FeedbackTarget{Revision: rev.ContentHash, Label: rev.Version}, nil
		}
	}
	return FeedbackTarget{Revision: art.ContentHash, Label: art.Version}, nil
}
