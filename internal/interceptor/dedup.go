package interceptor

import (
	"context"
	"fmt"

	eventsv1 "github.com/aes-platform/aes/gen/events/v1"
	"github.com/aes-platform/aes/internal/projection"
	"github.com/aes-platform/aes/internal/repository"
)

// similarityThreshold triggers dedup per E05-F05 (similarity > 0.9).
const similarityThreshold = 0.9

// VectorSearcher is the repository surface needed for dedup.
type VectorSearcher interface {
	SearchByEmbedding(ctx context.Context, embedding []float32, topK int, minSimilarity float64) ([]repository.SearchResult, error)
	GetByName(ctx context.Context, name string) (repository.Artifact, error)
}

// RepoDedup checks candidates against the repository by name and by
// embedding similarity.
type RepoDedup struct {
	store    VectorSearcher
	embedder projection.Embedder
}

// NewRepoDedup wires the checker.
func NewRepoDedup(store VectorSearcher, embedder projection.Embedder) *RepoDedup {
	return &RepoDedup{store: store, embedder: embedder}
}

// Check implements DedupChecker.
func (d *RepoDedup) Check(ctx context.Context, c *eventsv1.ArtifactCandidate) (Decision, error) {
	// Exact name match: the repository upsert path treats same-name as a
	// version update, so publishing is still fine — but same name AND same
	// content hash is a pure duplicate.
	if existing, err := d.store.GetByName(ctx, c.GetName()); err == nil {
		if existing.ContentHash == c.GetContentHash() {
			return Decision{Duplicate: true}, nil
		}
		return Decision{}, nil // same name, new content → version bump, publish
	}

	emb, err := d.embedder.Embed(ctx, c.GetName()+" "+c.GetDescription())
	if err != nil {
		return Decision{}, fmt.Errorf("embed candidate: %w", err)
	}
	results, err := d.store.SearchByEmbedding(ctx, emb, 1, similarityThreshold)
	if err != nil {
		return Decision{}, fmt.Errorf("similarity search: %w", err)
	}
	if len(results) == 0 {
		return Decision{}, nil
	}
	// Semantically similar artifact under a different name: merge the
	// candidate into it as a version update (E05-F05) instead of
	// discarding the observation.
	match := results[0].Artifact
	if match.ContentHash == c.GetContentHash() {
		return Decision{Duplicate: true}, nil
	}
	return Decision{MergeIntoID: match.ID, MergeIntoName: match.Name}, nil
}
