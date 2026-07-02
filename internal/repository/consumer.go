package repository

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	eventsv1 "github.com/aes-platform/aes/gen/events/v1"
	"github.com/aes-platform/aes/pkg/kafka"
)

// Writer is the store surface the event handler needs; *Store implements it.
type Writer interface {
	Upsert(ctx context.Context, a Artifact) (Artifact, error)
	UpdateStatus(ctx context.Context, id string, to Status) error
	RecordUsage(ctx context.Context, toolName string, success bool, latencyMs int64) error
}

// ReflexStorer offloads reflex code to object storage; *ReflexStore
// implements it.
type ReflexStorer interface {
	Store(ctx context.Context, contentHash string, code []byte) (string, error)
}

// EventHandler applies Kafka write-path events to the store (E02-F06).
// The Repository has no write API: this is the only ingestion path.
type EventHandler struct {
	store  Writer
	log    *slog.Logger
	embed  func(ctx context.Context, text string) ([]float32, error)
	reflex ReflexStorer
}

// NewEventHandler wires the handler; log may be nil.
func NewEventHandler(store Writer, log *slog.Logger) *EventHandler {
	if log == nil {
		log = slog.Default()
	}
	return &EventHandler{store: store, log: log}
}

// WithEmbedder makes ingested candidates immediately vector-searchable by
// computing an embedding from name+description (E04 retrieval path).
func (h *EventHandler) WithEmbedder(embed func(ctx context.Context, text string) ([]float32, error)) *EventHandler {
	h.embed = embed
	return h
}

// WithReflexStore offloads reflex code bodies to MinIO/S3 on ingestion
// (ADR-005: PG keeps metadata, object storage keeps the code).
func (h *EventHandler) WithReflexStore(rs ReflexStorer) *EventHandler {
	h.reflex = rs
	return h
}

// offloadReflexCode moves content["code"] of REFLEX artifacts to object
// storage, replacing it with a code_ref key.
func (h *EventHandler) offloadReflexCode(ctx context.Context, a *Artifact) {
	if h.reflex == nil || a.Type != TypeReflex || a.Content == nil {
		return
	}
	code, ok := a.Content["code"].(string)
	if !ok || code == "" {
		return
	}
	key, err := h.reflex.Store(ctx, a.ContentHash, []byte(code))
	if err != nil {
		h.log.WarnContext(ctx, "reflex offload failed, keeping code inline",
			"name", a.Name, "err", err)
		return
	}
	delete(a.Content, "code")
	a.Content["code_ref"] = key
}

func typeFromProto(t eventsv1.ArtifactType) Type {
	switch t {
	case eventsv1.ArtifactType_ARTIFACT_TYPE_SKILL:
		return TypeSkill
	case eventsv1.ArtifactType_ARTIFACT_TYPE_ROUTINE:
		return TypeRoutine
	case eventsv1.ArtifactType_ARTIFACT_TYPE_REFLEX:
		return TypeReflex
	default:
		return ""
	}
}

func riskFromProto(r eventsv1.RiskLevel) RiskLevel {
	switch r {
	case eventsv1.RiskLevel_RISK_LEVEL_MEDIUM:
		return RiskMedium
	case eventsv1.RiskLevel_RISK_LEVEL_HIGH:
		return RiskHigh
	default:
		return RiskLow
	}
}

func statusFromProto(s eventsv1.ArtifactStatus) Status {
	switch s {
	case eventsv1.ArtifactStatus_ARTIFACT_STATUS_DRAFT:
		return StatusDraft
	case eventsv1.ArtifactStatus_ARTIFACT_STATUS_EXPERIMENTAL:
		return StatusExperimental
	case eventsv1.ArtifactStatus_ARTIFACT_STATUS_VERIFIED:
		return StatusVerified
	case eventsv1.ArtifactStatus_ARTIFACT_STATUS_APPROVED:
		return StatusApproved
	case eventsv1.ArtifactStatus_ARTIFACT_STATUS_DEPRECATED:
		return StatusDeprecated
	case eventsv1.ArtifactStatus_ARTIFACT_STATUS_REJECTED:
		return StatusRejected
	default:
		return ""
	}
}

// HandleCandidateCreated ingests artifact.candidate.created: upsert as DRAFT.
func (h *EventHandler) HandleCandidateCreated(ctx context.Context, payload []byte) error {
	var ev eventsv1.ArtifactCandidate
	if err := kafka.Decode(payload, &ev); err != nil {
		return fmt.Errorf("decode candidate: %w", err)
	}

	a := Artifact{
		// The candidate's artifact_id is authoritative: validation events
		// reference it, so the repository row must reuse it (ADR-009).
		ID:           ev.GetArtifactId(),
		Name:         ev.GetName(),
		Description:  ev.GetDescription(),
		Type:         typeFromProto(ev.GetType()),
		Status:       StatusDraft,
		RiskLevel:    riskFromProto(ev.GetRiskLevel()),
		ContentHash:  ev.GetContentHash(),
		OntologyRefs: ev.GetOntologyRefs(),
	}
	if ev.GetParametersSchema() != nil {
		a.ParametersSchema = ev.GetParametersSchema().AsMap()
	}
	if ev.GetContent() != nil {
		a.Content = ev.GetContent().AsMap()
	}
	if p := ev.GetProvenance(); p != nil {
		a.Provenance = Provenance{
			SourceSessions:  p.GetSourceSessions(),
			ParentArtifacts: p.GetParentArtifacts(),
			CreatedBy:       p.GetCreatedBy(),
		}
	}
	if err := a.Validate(); err != nil {
		return fmt.Errorf("invalid candidate %s: %w", ev.GetArtifactId(), err)
	}
	if a.ContentHash == "" {
		a.ContentHash = ContentHash(a.Content)
	}
	h.offloadReflexCode(ctx, &a)
	if h.embed != nil {
		emb, err := h.embed(ctx, a.Name+" "+a.Description)
		if err != nil {
			h.log.WarnContext(ctx, "candidate embedding failed", "name", a.Name, "err", err)
		} else {
			a.Embedding = emb
		}
	}

	stored, err := h.store.Upsert(ctx, a)
	if err != nil {
		return fmt.Errorf("upsert candidate: %w", err)
	}
	h.log.InfoContext(ctx, "candidate ingested",
		"artifact_id", stored.ID, "name", stored.Name, "version", stored.Version)
	return nil
}

// updateStatusRetrying applies a status transition, retrying briefly when
// the artifact is not found yet: artifact.validated can overtake
// artifact.candidate.created across topics (no cross-topic ordering).
func (h *EventHandler) updateStatusRetrying(ctx context.Context, id string, to Status) error {
	const attempts = 10
	var err error
	for i := 0; i < attempts; i++ {
		err = h.store.UpdateStatus(ctx, id, to)
		if err == nil || !errors.Is(err, ErrNotFound) {
			return err
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(300 * time.Millisecond):
		}
	}
	return err
}

// HandleValidated applies artifact.validated status transitions.
func (h *EventHandler) HandleValidated(ctx context.Context, payload []byte) error {
	var ev eventsv1.ValidationResult
	if err := kafka.Decode(payload, &ev); err != nil {
		return fmt.Errorf("decode validation result: %w", err)
	}
	to := statusFromProto(ev.GetNewStatus())
	if to == "" {
		return fmt.Errorf("validation result %s: unknown status", ev.GetArtifactId())
	}
	if err := h.updateStatusRetrying(ctx, ev.GetArtifactId(), to); err != nil {
		return fmt.Errorf("apply status %s to %s: %w", to, ev.GetArtifactId(), err)
	}
	h.log.InfoContext(ctx, "validation applied", "artifact_id", ev.GetArtifactId(), "status", to)
	return nil
}

// HandleTrace folds agent.trace.completed into artifact usage metrics so
// canary monitoring sees real traffic (ADR-009).
func (h *EventHandler) HandleTrace(ctx context.Context, payload []byte) error {
	var ev eventsv1.TraceEvent
	if err := kafka.Decode(payload, &ev); err != nil {
		return fmt.Errorf("decode trace: %w", err)
	}
	if ev.GetToolName() == "" {
		return nil
	}
	success := ev.GetErrorCode() == ""
	if err := h.store.RecordUsage(ctx, ev.GetToolName(), success, ev.GetLatencyMs()); err != nil {
		return fmt.Errorf("record usage for %s: %w", ev.GetToolName(), err)
	}
	return nil
}

// HandlePublished applies artifact.published status updates.
func (h *EventHandler) HandlePublished(ctx context.Context, payload []byte) error {
	var ev eventsv1.ArtifactPublished
	if err := kafka.Decode(payload, &ev); err != nil {
		return fmt.Errorf("decode published: %w", err)
	}
	to := statusFromProto(ev.GetStatus())
	if to == "" {
		return fmt.Errorf("published event %s: unknown status", ev.GetArtifactId())
	}
	if err := h.updateStatusRetrying(ctx, ev.GetArtifactId(), to); err != nil {
		return fmt.Errorf("apply published status to %s: %w", ev.GetArtifactId(), err)
	}
	return nil
}
