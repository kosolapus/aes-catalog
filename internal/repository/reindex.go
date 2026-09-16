package repository

import (
	"context"
	"fmt"
)

// ReindexEmbeddings recomputes vectors for all artifacts using name+description text.
func (s *Store) ReindexEmbeddings(ctx context.Context, embed func(context.Context, string) ([]float32, error), batchSize int) (int, error) {
	if embed == nil {
		return 0, fmt.Errorf("embedder not configured")
	}
	if batchSize <= 0 {
		batchSize = 100
	}
	offset := 0
	reindexed := 0
	for {
		list, err := s.List(ctx, ListFilter{Limit: batchSize, Offset: offset})
		if err != nil {
			return reindexed, err
		}
		if len(list) == 0 {
			break
		}
		for _, a := range list {
			text := a.Name + " " + a.Description
			emb, err := embed(ctx, text)
			if err != nil {
				return reindexed, fmt.Errorf("embed %s: %w", a.Name, err)
			}
			if err := s.StoreEmbedding(ctx, a.ID, emb); err != nil {
				return reindexed, fmt.Errorf("store embedding %s: %w", a.Name, err)
			}
			reindexed++
		}
		if len(list) < batchSize {
			break
		}
		offset += batchSize
	}
	return reindexed, nil
}
