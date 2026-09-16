package repository

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"math"
	"net/http"
	"strings"
	"time"

	"github.com/aes-platform/aes/pkg/config"
)

// Embedder converts text into an embedding vector.
type Embedder interface {
	Embed(ctx context.Context, text string) ([]float32, error)
}

// EmbeddingDim matches the vector(384) column from migration 000003.
const EmbeddingDim = 384

const (
	embedderStatic = "static"
	embedderHTTP   = "http"
)

// StaticEmbedder is a deterministic hash-based embedder for dev/test use.
type StaticEmbedder struct{}

// Embed implements Embedder deterministically from the text hash.
func (StaticEmbedder) Embed(_ context.Context, text string) ([]float32, error) {
	sum := sha256.Sum256([]byte(text))
	v := make([]float32, EmbeddingDim)
	var norm float64
	for i := range v {
		b := sum[(i*4)%len(sum):]
		bits := binary.LittleEndian.Uint32(b[:4])
		v[i] = float32(int32(bits))/math.MaxInt32 + float32(i%7)*0.01 // #nosec G115
		norm += float64(v[i]) * float64(v[i])
	}
	norm = math.Sqrt(norm)
	for i := range v {
		v[i] = float32(float64(v[i]) / norm)
	}
	return v, nil
}

// HTTPEmbedder calls an OpenAI-compatible POST /embeddings API.
type HTTPEmbedder struct {
	client  *http.Client
	baseURL string
	model   string
	apiKey  string
	log     *slog.Logger
}

type embedRequest struct {
	Model string `json:"model"`
	Input string `json:"input"`
}

type embedResponse struct {
	Data []struct {
		Embedding []float32 `json:"embedding"`
	} `json:"data"`
}

// NewHTTPEmbedder wires an OpenAI-compatible embeddings client.
func NewHTTPEmbedder(baseURL, model, apiKey string, client *http.Client, log *slog.Logger) *HTTPEmbedder {
	if client == nil {
		client = &http.Client{Timeout: 30 * time.Second}
	}
	if log == nil {
		log = slog.Default()
	}
	return &HTTPEmbedder{
		client:  client,
		baseURL: strings.TrimRight(baseURL, "/"),
		model:   model,
		apiKey:  apiKey,
		log:     log,
	}
}

// Embed implements Embedder via the remote model API.
func (h *HTTPEmbedder) Embed(ctx context.Context, text string) ([]float32, error) {
	body, err := json.Marshal(embedRequest{Model: h.model, Input: text})
	if err != nil {
		return nil, fmt.Errorf("encode embed request: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, h.baseURL+"/embeddings", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	if h.apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+h.apiKey)
	}

	resp, err := h.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("embeddings request: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read embeddings response: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		msg := string(respBody)
		if len(msg) > 256 {
			msg = msg[:256] + "..."
		}
		return nil, fmt.Errorf("embeddings API status %d: %s", resp.StatusCode, msg)
	}

	var out embedResponse
	if err := json.Unmarshal(respBody, &out); err != nil {
		return nil, fmt.Errorf("decode embeddings response: %w", err)
	}
	if len(out.Data) == 0 || len(out.Data[0].Embedding) == 0 {
		return nil, fmt.Errorf("embeddings API returned no vectors")
	}
	return normalizeEmbedding(out.Data[0].Embedding), nil
}

func normalizeEmbedding(v []float32) []float32 {
	if len(v) == EmbeddingDim {
		return v
	}
	out := make([]float32, EmbeddingDim)
	copy(out, v)
	return out
}

// NewEmbedderFromConfig selects StaticEmbedder or HTTPEmbedder.
func NewEmbedderFromConfig(cfg *config.Config, log *slog.Logger) Embedder {
	if log == nil {
		log = slog.Default()
	}
	kind := strings.ToLower(cfg.String("embedder", embedderStatic))
	switch kind {
	case embedderHTTP, "api":
		url := cfg.String("embedder_api_url", "http://localhost:8080/v1")
		model := cfg.String("embedder_model", "text-embedding-3-small")
		key := cfg.String("embedder_api_key", "")
		log.Info("using HTTP embedder", "url", url, "model", model)
		return NewHTTPEmbedder(url, model, key, nil, log)
	default:
		return StaticEmbedder{}
	}
}
