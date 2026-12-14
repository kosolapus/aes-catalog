// Package repository implements the Execution Repository domain (E02):
// artifact storage with status lifecycle (ADR-008), content-addressed
// versioning, provenance, vector search and TTL policies.
package repository

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
)

// Type classifies an artifact per TRS §5.1.
type Type string

const (
	TypeTool    Type = "tool"
	TypeSkill   Type = "skill"
	TypeRoutine Type = "routine"
	TypeReflex  Type = "reflex"
	// Slim catalog kinds (slice B).
	TypeRule           Type = "rule"
	TypePrompt         Type = "prompt"
	TypePackage        Type = "package"
	TypeOpenSpecChange Type = "openspec_change"
)

// Valid reports whether the type is defined.
func (t Type) Valid() bool {
	switch t {
	case TypeTool, TypeSkill, TypeRoutine, TypeReflex,
		TypeRule, TypePrompt, TypePackage, TypeOpenSpecChange:
		return true
	}
	return false
}

// Status is the registry lifecycle state: an atom is a draft until an
// operator publishes it, stays deliverable while published, and leaves
// resolve-by-name once deprecated. Releases keep resolving the revisions
// they froze regardless of status.
type Status string

const (
	// StatusDraft: the atom has an unpublished revision. It may still have
	// an older published revision (PublishedHash) that resolve delivers.
	StatusDraft Status = "draft"
	// StatusPublished: the current revision is the published one.
	StatusPublished Status = "published"
	// StatusDeprecated: no longer offered to new resolves.
	StatusDeprecated Status = "deprecated"
)

// Valid reports whether the status is defined.
func (s Status) Valid() bool {
	switch s {
	case StatusDraft, StatusPublished, StatusDeprecated:
		return true
	}
	return false
}

// legacyStatus maps the retired ADR-008 lifecycle onto the three states so
// old clients, seeds and stored provenance keep working.
var legacyStatus = map[string]Status{
	"approved":     StatusPublished,
	"experimental": StatusDraft,
	"verified":     StatusDraft,
	"in_review":    StatusDraft,
	"rejected":     StatusDeprecated,
	"archived":     StatusDeprecated,
}

// ParseStatus reads a status name, accepting legacy names.
func ParseStatus(raw string) (Status, bool) {
	name := strings.ToLower(strings.TrimSpace(raw))
	name = strings.TrimPrefix(name, "artifact_status_")
	if st := Status(name); st.Valid() {
		return st, true
	}
	if st, ok := legacyStatus[name]; ok {
		return st, true
	}
	return "", false
}

// transitions encodes the registry lifecycle. published → draft is not an
// explicit transition: it happens when a new revision is saved.
var transitions = map[Status][]Status{
	StatusDraft:      {StatusPublished, StatusDeprecated},
	StatusPublished:  {StatusDeprecated},
	StatusDeprecated: {StatusPublished},
}

// CanTransition reports whether from → to is allowed.
func CanTransition(from, to Status) bool {
	for _, allowed := range transitions[from] {
		if allowed == to {
			return true
		}
	}
	return false
}

// RiskLevel routes candidates to a validation mode.
type RiskLevel string

const (
	RiskLow    RiskLevel = "low"
	RiskMedium RiskLevel = "medium"
	RiskHigh   RiskLevel = "high"
)

// PromotionRecord is one lifecycle transition in the provenance chain.
type PromotionRecord struct {
	From    string    `json:"from"`
	To      string    `json:"to"`
	At      time.Time `json:"at"`
	Actor   string    `json:"actor,omitempty"`
	Reason  string    `json:"reason,omitempty"`
	Trigger string    `json:"trigger,omitempty"`
}

// TransitionMeta captures audit fields for a lifecycle transition.
type TransitionMeta struct {
	Actor   string
	Reason  string
	Trigger string
}

// Provenance records artifact origins and its promotion history (TRS §4.2).
type Provenance struct {
	SourceSessions   []string          `json:"source_sessions"`
	ParentArtifacts  []string          `json:"parent_artifacts"`
	CreatedBy        string            `json:"created_by"`
	PromotionHistory []PromotionRecord `json:"promotion_history,omitempty"`
	// FormationLineage captures how the artifact was assembled: mining
	// signals, parent skill/reflex transitions, and misfit/rollback reasons.
	// Stored as JSONB; not mirrored in events.v1.Provenance proto fields.
	FormationLineage map[string]any `json:"formation_lineage,omitempty"`
}

// Metrics aggregates usage statistics.
type Metrics struct {
	UsageCount   int64   `json:"usage_count"`
	SuccessRate  float64 `json:"success_rate"`
	AvgLatencyMs int64   `json:"avg_latency_ms"`
}

// Artifact is the central persisted entity.
type Artifact struct {
	ID          string
	Type        Type
	Status      Status
	RiskLevel   RiskLevel
	Version     string
	ContentHash string
	// PublishedHash is the revision delivered by resolve-by-name; empty
	// until the atom is first published. It differs from ContentHash while
	// a newer draft revision is pending.
	PublishedHash    string
	Name             string
	Description      string
	OntologyRefs     []string
	ParametersSchema map[string]any
	Content          map[string]any
	Provenance       Provenance
	Metrics          Metrics
	Embedding        []float32
	CreatedAt        time.Time
	UpdatedAt        time.Time
}

// Validate checks invariants before persistence.
func (a Artifact) Validate() error {
	if a.Name == "" {
		return errors.New("artifact name is required")
	}
	if !a.Type.Valid() {
		return fmt.Errorf("invalid artifact type %q", a.Type)
	}
	if !a.Status.Valid() {
		return fmt.Errorf("invalid artifact status %q", a.Status)
	}
	return nil
}

// ContentHash computes the canonical SHA-256 of content: JSON with sorted
// keys, so logically equal content always hashes identically.
func ContentHash(content map[string]any) string {
	canonical, _ := json.Marshal(sortKeys(content))
	sum := sha256.Sum256(canonical)
	return hex.EncodeToString(sum[:])
}

// sortKeys is a no-op for encoding/json (it already sorts map keys), but
// normalizes nested structures recursively for deterministic output.
func sortKeys(v any) any {
	switch t := v.(type) {
	case map[string]any:
		out := make(map[string]any, len(t))
		for k, val := range t {
			out[k] = sortKeys(val)
		}
		return out
	case []any:
		out := make([]any, len(t))
		for i, val := range t {
			out[i] = sortKeys(val)
		}
		return out
	default:
		return v
	}
}

// Bump selects the semver component to increment.
type Bump int

const (
	BumpPatch Bump = iota
	BumpMinor
	BumpMajor
)

// NextVersion increments a semver string per ADR-008.
func NextVersion(current string, bump Bump) (string, error) {
	parts := strings.SplitN(current, ".", 3)
	if len(parts) != 3 {
		return "", fmt.Errorf("invalid semver %q", current)
	}
	nums := make([]int, 3)
	for i, p := range parts {
		n, err := strconv.Atoi(p)
		if err != nil {
			return "", fmt.Errorf("invalid semver %q: %w", current, err)
		}
		nums[i] = n
	}
	switch bump {
	case BumpMajor:
		nums[0]++
		nums[1], nums[2] = 0, 0
	case BumpMinor:
		nums[1]++
		nums[2] = 0
	default:
		nums[2]++
	}
	return fmt.Sprintf("%d.%d.%d", nums[0], nums[1], nums[2]), nil
}
