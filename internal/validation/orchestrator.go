package validation

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/google/uuid"
	"google.golang.org/protobuf/types/known/structpb"
	"google.golang.org/protobuf/types/known/timestamppb"

	eventsv1 "github.com/aes-platform/aes/gen/events/v1"
	"github.com/aes-platform/aes/pkg/kafka"
)

// Orchestrator consumes candidates and drives them through the assigned
// validation mode (E06-F01, ADR-009 state machine).
type Orchestrator struct {
	canary  *Canary
	sandbox *Sandbox
	queue   *ReviewQueue
	status  *StatusPublisher
	pub     Publisher
	log     *slog.Logger
}

// NewOrchestrator wires the components; log may be nil.
func NewOrchestrator(canary *Canary, sandbox *Sandbox, queue *ReviewQueue, pub Publisher, log *slog.Logger) *Orchestrator {
	if log == nil {
		log = slog.Default()
	}
	return &Orchestrator{
		canary:  canary,
		sandbox: sandbox,
		queue:   queue,
		status:  NewStatusPublisher(pub),
		pub:     pub,
		log:     log,
	}
}

// HandleCandidate processes one artifact.candidate.created payload.
func (o *Orchestrator) HandleCandidate(ctx context.Context, payload []byte) error {
	var c eventsv1.ArtifactCandidate
	if err := kafka.Decode(payload, &c); err != nil {
		return fmt.Errorf("decode candidate: %w", err)
	}
	if c.GetArtifactId() == "" {
		return fmt.Errorf("candidate without artifact_id")
	}

	mode := RouteByRisk(c.GetRiskLevel())
	o.log.InfoContext(ctx, "candidate routed",
		"artifact_id", c.GetArtifactId(), "risk", c.GetRiskLevel().String(), "mode", string(mode))

	switch mode {
	case ModeCanary:
		return o.canary.Start(ctx, c.GetArtifactId())

	case ModeSandbox:
		verdict, err := o.sandbox.Validate(ctx, &c)
		if err != nil {
			return fmt.Errorf("sandbox validation: %w", err)
		}
		reason := "sandbox " + verdict.String()
		if err := o.status.PublishValidated(ctx, c.GetArtifactId(), verdict, ModeSandbox, reason); err != nil {
			return err
		}
		if verdict == eventsv1.ArtifactStatus_ARTIFACT_STATUS_VERIFIED {
			return o.status.PublishPublished(ctx, c.GetArtifactId(), verdict)
		}
		return nil

	default: // ModeHumanReview
		id, err := o.queue.Enqueue(ctx, &c)
		if err != nil {
			return fmt.Errorf("enqueue review: %w", err)
		}
		o.log.InfoContext(ctx, "review enqueued", "review_id", id, "artifact_id", c.GetArtifactId())
		return nil
	}
}

// ApplyVerdict converts a human verdict into lifecycle events
// (E06-F04-T03 → E06-F05). editedContent is only used for VerdictEdit.
func (o *Orchestrator) ApplyVerdict(ctx context.Context, item ReviewItem, v Verdict, editedContent map[string]any, reviewerID string) error {
	switch v {
	case VerdictApprove:
		// High-risk artifacts approved by a human become VERIFIED first,
		// then APPROVED (ADR-008 path draft→verified→approved).
		if err := o.status.PublishValidated(ctx, item.ArtifactID,
			eventsv1.ArtifactStatus_ARTIFACT_STATUS_VERIFIED, ModeHumanReview, "review approved"); err != nil {
			return err
		}
		if err := o.status.PublishValidated(ctx, item.ArtifactID,
			eventsv1.ArtifactStatus_ARTIFACT_STATUS_APPROVED, ModeHumanReview, "review approved"); err != nil {
			return err
		}
		return o.status.PublishPublished(ctx, item.ArtifactID,
			eventsv1.ArtifactStatus_ARTIFACT_STATUS_APPROVED)

	case VerdictReject:
		return o.status.PublishValidated(ctx, item.ArtifactID,
			eventsv1.ArtifactStatus_ARTIFACT_STATUS_REJECTED, ModeHumanReview, "review rejected")

	case VerdictEdit:
		// The edited content restarts the validation loop as a fresh
		// candidate for the same artifact id: the repository ingests it
		// as a new DRAFT version and risk routing runs again (E06-F05).
		if len(editedContent) == 0 {
			return fmt.Errorf("edit verdict for %s without edited_content", item.ArtifactID)
		}
		contentStruct, err := structpb.NewStruct(editedContent)
		if err != nil {
			return fmt.Errorf("encode edited content: %w", err)
		}
		artifactType := eventsv1.ArtifactType_ARTIFACT_TYPE_SKILL
		if ts, ok := item.Card["artifact_type"].(string); ok {
			if v, known := eventsv1.ArtifactType_value[ts]; known && v != 0 {
				artifactType = eventsv1.ArtifactType(v)
			}
		}
		candidate := &eventsv1.ArtifactCandidate{
			EventId:     uuid.NewString(),
			ArtifactId:  item.ArtifactID,
			Name:        item.ArtifactName,
			Description: "edited in human review",
			Type:        artifactType,
			RiskLevel:   eventsv1.RiskLevel(eventsv1.RiskLevel_value[item.RiskLevel]),
			Content:     contentStruct,
			Provenance: &eventsv1.Provenance{
				ParentArtifacts: []string{item.ArtifactID},
				CreatedBy:       "review:" + reviewerID,
			},
			CreatedAt: timestamppb.Now(),
		}
		if err := o.pub.Publish(ctx, kafka.TopicArtifactCandidateCreated, item.ArtifactID, candidate); err != nil {
			return fmt.Errorf("republish edited candidate: %w", err)
		}
		o.log.InfoContext(ctx, "edited candidate republished for validation",
			"artifact_id", item.ArtifactID, "reviewer", reviewerID)
		return nil

	default:
		return fmt.Errorf("unknown verdict %q", v)
	}
}
