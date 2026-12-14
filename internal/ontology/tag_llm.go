package ontology

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/aes-platform/aes/internal/repository"
)

// LLMTagger suggests ontology_refs via an OpenAI-compatible endpoint (Ollama).
type LLMTagger struct {
	baseURL string
	model   string
	apiKey  string
	client  *http.Client
}

// NewLLMTaggerFromEnv builds a tagger from AES_ONTOLOGY_TAGGER_* env vars.
func NewLLMTaggerFromEnv() *LLMTagger {
	base := os.Getenv("AES_ONTOLOGY_TAGGER_URL")
	if base == "" {
		base = os.Getenv("AES_EXPERIMENT_LLM_BASE_URL")
	}
	if base == "" {
		return nil
	}
	model := os.Getenv("AES_ONTOLOGY_TAGGER_MODEL")
	if model == "" {
		model = "gemma4:12b-mlx"
	}
	return &LLMTagger{
		baseURL: strings.TrimSuffix(base, "/"),
		model:   model,
		apiKey:  os.Getenv("AES_ONTOLOGY_TAGGER_API_KEY"),
		client:  &http.Client{Timeout: 60 * time.Second},
	}
}

// Tag calls the LLM to propose ontology_refs for an artifact.
func (t *LLMTagger) Tag(ctx context.Context, a repository.Artifact) ([]string, error) {
	if t == nil || t.baseURL == "" {
		return nil, fmt.Errorf("llm tagger not configured")
	}
	prompt := fmt.Sprintf(`Return JSON only: {"ontology_refs":["domain.*","tool.*","action.*"]}
Artifact name: %s
Type: %s
Description: %s`, a.Name, a.Type, a.Description)

	body, _ := json.Marshal(map[string]any{
		"model": t.model,
		"messages": []map[string]string{
			{"role": "system", "content": "You classify tools into ontology_refs tokens."},
			{"role": "user", "content": prompt},
		},
		"temperature": 0,
	})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, t.baseURL+"/chat/completions", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	if t.apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+t.apiKey)
	}
	resp, err := t.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 300 {
		return nil, fmt.Errorf("llm tagger: HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(raw)))
	}
	var parsed struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return nil, err
	}
	if len(parsed.Choices) == 0 {
		return nil, fmt.Errorf("llm tagger: empty response")
	}
	content := strings.TrimSpace(parsed.Choices[0].Message.Content)
	start := strings.Index(content, "{")
	end := strings.LastIndex(content, "}")
	if start >= 0 && end > start {
		content = content[start : end+1]
	}
	var out struct {
		OntologyRefs []string `json:"ontology_refs"`
	}
	if err := json.Unmarshal([]byte(content), &out); err != nil {
		return nil, fmt.Errorf("parse llm refs: %w", err)
	}
	return out.OntologyRefs, nil
}

// ApplyTagging runs heuristic tagging and optionally LLM fallback.
func ApplyTagging(ctx context.Context, a *repository.Artifact, llm *LLMTagger) error {
	if a == nil {
		return nil
	}
	result := HeuristicTag(*a)
	if result.Confidence >= LLMTagThreshold || llm == nil {
		a.OntologyRefs = result.Refs
		return nil
	}
	refs, err := llm.Tag(ctx, *a)
	if err != nil {
		a.OntologyRefs = result.Refs
		return nil
	}
	if len(refs) > 0 {
		a.OntologyRefs = refs
	} else {
		a.OntologyRefs = result.Refs
	}
	return nil
}
