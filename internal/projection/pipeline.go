// Package projection implements the Projection Operator (E04): the
// three-stage retrieval pipeline (ontology filter → vector ranking →
// business rules), context budgeting, Redis caching and feedback events.
package projection

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"log/slog"
	"math"
	"sort"

	"github.com/aes-platform/aes/internal/repository"
)

// Tool is the projected tool descriptor returned to the gateway.
type Tool struct {
	ID              string
	Name            string
	Description     string
	InputSchema     map[string]any
	Status          string
	EstimatedTokens int
}

// Budget caps the projection result (E04-F03).
type Budget struct {
	MaxTools  int
	MaxTokens int
}

// Request is one projection query.
type Request struct {
	AgentID      string
	SessionID    string
	Context      string
	OntologyRefs []string
	History      []string
	Budget       Budget
}

// ArtifactSource is the store surface the pipeline needs;
// *repository.Store implements it.
type ArtifactSource interface {
	List(ctx context.Context, f repository.ListFilter) ([]repository.Artifact, error)
	SearchByEmbedding(ctx context.Context, embedding []float32, topK int, minSimilarity float64) ([]repository.SearchResult, error)
}

// Embedder converts context text into an embedding vector.
type Embedder interface {
	Embed(ctx context.Context, text string) ([]float32, error)
}

// StaticEmbedder is a deterministic hash-based embedder for dev/test use
// (no external model). Replaced by a real embedding service in Phase 4.
type StaticEmbedder struct{}

// EmbeddingDim matches the vector(384) column from migration 000003.
const EmbeddingDim = 384

// Embed implements Embedder deterministically from the text hash.
func (StaticEmbedder) Embed(_ context.Context, text string) ([]float32, error) {
	sum := sha256.Sum256([]byte(text))
	v := make([]float32, EmbeddingDim)
	var norm float64
	for i := range v {
		// Cycle through hash bytes to fill the vector deterministically.
		b := sum[(i*4)%len(sum):]
		bits := binary.LittleEndian.Uint32(b[:4])
		// Map uint32 to [-1, 1); the wraparound conversion is intentional.
		v[i] = float32(int32(bits))/math.MaxInt32 + float32(i%7)*0.01 // #nosec G115
		norm += float64(v[i]) * float64(v[i])
	}
	norm = math.Sqrt(norm)
	for i := range v {
		v[i] = float32(float64(v[i]) / norm)
	}
	return v, nil
}

// statusPriority implements E04-AC-4; lower is better. Excluded statuses
// are absent from the map.
var statusPriority = map[repository.Status]int{
	repository.StatusApproved:     0,
	repository.StatusVerified:     1,
	repository.StatusExperimental: 2,
}

// RankByBusinessRules sorts by status priority and drops artifacts that
// must never be projected (DRAFT, DEPRECATED, REJECTED). Order within a
// status tier is preserved (stable sort keeps upstream ranking).
func RankByBusinessRules(arts []repository.Artifact) []repository.Artifact {
	var eligible []repository.Artifact
	for _, a := range arts {
		if _, ok := statusPriority[a.Status]; ok {
			eligible = append(eligible, a)
		}
	}
	sort.SliceStable(eligible, func(i, j int) bool {
		return statusPriority[eligible[i].Status] < statusPriority[eligible[j].Status]
	})
	return eligible
}

// estimateTokens approximates the LLM token footprint of a descriptor
// (~4 chars per token).
func estimateTokens(a repository.Artifact) int {
	size := len(a.Name) + len(a.Description)
	for k := range a.ParametersSchema {
		size += len(k) + 16
	}
	return size/4 + 8
}

// Budget defaults per ADR-012.
const (
	defaultMaxTools  = 20
	defaultMaxTokens = 4000
)

// ApplyBudget returns the prefix of arts fitting the budget; oversized
// entries are skipped so smaller tools further down still fit (E04-F03).
func ApplyBudget(arts []repository.Artifact, b Budget) []repository.Artifact {
	if b.MaxTools <= 0 {
		b.MaxTools = defaultMaxTools
	}
	if b.MaxTokens <= 0 {
		b.MaxTokens = defaultMaxTokens
	}
	var out []repository.Artifact
	tokens := 0
	for _, a := range arts {
		if len(out) >= b.MaxTools {
			break
		}
		t := estimateTokens(a)
		if tokens+t > b.MaxTokens {
			continue
		}
		tokens += t
		out = append(out, a)
	}
	return out
}

// Pipeline is the three-stage retrieval orchestrator (E04-F02-T04).
type Pipeline struct {
	store    ArtifactSource
	embedder Embedder
	log      *slog.Logger
}

// NewPipeline wires the stages; log may be nil.
func NewPipeline(store ArtifactSource, embedder Embedder, log *slog.Logger) *Pipeline {
	if log == nil {
		log = slog.Default()
	}
	return &Pipeline{store: store, embedder: embedder, log: log}
}

// vectorTopK caps candidate retrieval on the vector-first path so latency
// stays flat as the repository grows (E08-AC-1: p99 < 50ms at 10K+).
const vectorTopK = 200

// Project runs filter → vector ranking → business rules → budget.
func (p *Pipeline) Project(ctx context.Context, req Request) ([]Tool, error) {
	// Fast path: no ontology filter but semantic context — retrieve
	// straight from the vector index instead of scanning every artifact.
	if len(req.OntologyRefs) == 0 && req.Context != "" {
		if ranked, ok := p.vectorFirst(ctx, req); ok {
			return p.finalize(ranked, req), nil
		}
	}

	// Stage 1: ontology filter (SQL pushdown via ListFilter).
	candidates, err := p.stageOntologyFilter(ctx, req)
	if err != nil {
		return nil, err
	}
	if len(candidates) == 0 {
		return []Tool{}, nil
	}

	// Stage 2: semantic ranking. When vector search fails or yields
	// nothing (e.g. no embeddings stored yet), fall back to the filtered
	// candidate order.
	ranked := p.stageVectorRanking(ctx, req, candidates)

	// Stage 3: business rules + budget.
	return p.finalize(ranked, req), nil
}

// vectorFirst retrieves top-K candidates directly from the vector index;
// ok is false when the index is empty or unavailable (caller falls back
// to the scan path).
func (p *Pipeline) vectorFirst(ctx context.Context, req Request) ([]repository.Artifact, bool) {
	emb, err := p.embedder.Embed(ctx, req.Context)
	if err != nil {
		p.log.WarnContext(ctx, "embedding failed, using scan path", "err", err)
		return nil, false
	}
	results, err := p.store.SearchByEmbedding(ctx, emb, vectorTopK, 0)
	if err != nil || len(results) == 0 {
		if err != nil {
			p.log.WarnContext(ctx, "vector search failed, using scan path", "err", err)
		}
		return nil, false
	}
	arts := make([]repository.Artifact, 0, len(results))
	for _, r := range results {
		arts = append(arts, r.Artifact)
	}
	return arts, true
}

func (p *Pipeline) finalize(ranked []repository.Artifact, req Request) []Tool {
	ranked = RankByBusinessRules(ranked)
	ranked = ApplyBudget(ranked, req.Budget)

	tools := make([]Tool, 0, len(ranked))
	for _, a := range ranked {
		tools = append(tools, Tool{
			ID:              a.ID,
			Name:            a.Name,
			Description:     a.Description,
			InputSchema:     a.ParametersSchema,
			Status:          string(a.Status),
			EstimatedTokens: estimateTokens(a),
		})
	}
	return tools
}

func (p *Pipeline) stageOntologyFilter(ctx context.Context, req Request) ([]repository.Artifact, error) {
	if len(req.OntologyRefs) == 0 {
		arts, err := p.store.List(ctx, repository.ListFilter{})
		if err != nil {
			return nil, fmt.Errorf("list artifacts: %w", err)
		}
		return arts, nil
	}

	seen := map[string]bool{}
	var out []repository.Artifact
	for _, ref := range req.OntologyRefs {
		arts, err := p.store.List(ctx, repository.ListFilter{OntologyRef: ref})
		if err != nil {
			return nil, fmt.Errorf("list artifacts by ref %s: %w", ref, err)
		}
		for _, a := range arts {
			if !seen[a.ID] {
				seen[a.ID] = true
				out = append(out, a)
			}
		}
	}
	return out, nil
}

func (p *Pipeline) stageVectorRanking(ctx context.Context, req Request, candidates []repository.Artifact) []repository.Artifact {
	if req.Context == "" {
		return candidates
	}
	emb, err := p.embedder.Embed(ctx, req.Context)
	if err != nil {
		p.log.WarnContext(ctx, "embedding failed, skipping vector stage", "err", err)
		return candidates
	}
	results, err := p.store.SearchByEmbedding(ctx, emb, len(candidates)*2, 0)
	if err != nil || len(results) == 0 {
		if err != nil {
			p.log.WarnContext(ctx, "vector search failed, skipping vector stage", "err", err)
		}
		return candidates
	}

	inCandidates := map[string]bool{}
	for _, a := range candidates {
		inCandidates[a.ID] = true
	}
	rankedSeen := map[string]bool{}
	var ranked []repository.Artifact
	for _, r := range results {
		if inCandidates[r.Artifact.ID] && !rankedSeen[r.Artifact.ID] {
			rankedSeen[r.Artifact.ID] = true
			ranked = append(ranked, r.Artifact)
		}
	}
	// Candidates missing an embedding keep their original relative order
	// after the semantically ranked ones.
	for _, a := range candidates {
		if !rankedSeen[a.ID] {
			ranked = append(ranked, a)
		}
	}
	return ranked
}
