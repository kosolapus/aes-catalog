package ontology

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
	"math"
)

// StackEmbeddingDim matches repository artifact embeddings for dev/test.
const StackEmbeddingDim = 384

// StackEmbedder converts text to a normalized vector for stack→ontology matching.
type StackEmbedder interface {
	Embed(ctx context.Context, text string) ([]float32, error)
}

// HashStackEmbedder is a deterministic embedder (no external model).
type HashStackEmbedder struct{}

// Embed implements StackEmbedder.
func (HashStackEmbedder) Embed(_ context.Context, text string) ([]float32, error) {
	sum := sha256.Sum256([]byte(text))
	v := make([]float32, StackEmbeddingDim)
	var norm float64
	for i := range v {
		bits := binary.LittleEndian.Uint32(sum[(i*4)%len(sum):])
		v[i] = float32(int32(bits))/math.MaxInt32 + float32(i%7)*0.01 // #nosec G115
		norm += float64(v[i]) * float64(v[i])
	}
	norm = math.Sqrt(norm)
	if norm > 0 {
		for i := range v {
			v[i] = float32(float64(v[i]) / norm)
		}
	}
	return v, nil
}

func cosineSimilarity(a, b []float32) float64 {
	if len(a) == 0 || len(a) != len(b) {
		return 0
	}
	var dot, na, nb float64
	for i := range a {
		dot += float64(a[i]) * float64(b[i])
		na += float64(a[i]) * float64(a[i])
		nb += float64(b[i]) * float64(b[i])
	}
	if na == 0 || nb == 0 {
		return 0
	}
	return dot / (math.Sqrt(na) * math.Sqrt(nb))
}
