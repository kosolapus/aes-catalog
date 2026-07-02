package validation

import (
	"context"
	"errors"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/structpb"
	"google.golang.org/protobuf/types/known/timestamppb"

	validationv1 "github.com/aes-platform/aes/gen/validation/v1"
)

// GRPCServer implements validationv1.ValidationServiceServer (review API).
type GRPCServer struct {
	validationv1.UnimplementedValidationServiceServer
	queue *ReviewQueue
	orch  *Orchestrator
}

// NewGRPCServer wires the review API.
func NewGRPCServer(queue *ReviewQueue, orch *Orchestrator) *GRPCServer {
	return &GRPCServer{queue: queue, orch: orch}
}

// ListPendingReviews implements the RPC.
func (s *GRPCServer) ListPendingReviews(ctx context.Context, req *validationv1.ListPendingReviewsRequest) (*validationv1.ListPendingReviewsResponse, error) {
	items, err := s.queue.ListPending(ctx, int(req.GetPageSize()))
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	resp := &validationv1.ListPendingReviewsResponse{}
	for _, item := range items {
		resp.Items = append(resp.Items, &validationv1.ReviewItem{
			ReviewId:     item.ID,
			ArtifactId:   item.ArtifactID,
			ArtifactName: item.ArtifactName,
			RiskLevel:    item.RiskLevel,
			EnqueuedAt:   timestamppb.New(item.CreatedAt),
		})
	}
	return resp, nil
}

// GetReviewCard implements the RPC.
func (s *GRPCServer) GetReviewCard(ctx context.Context, req *validationv1.GetReviewCardRequest) (*validationv1.GetReviewCardResponse, error) {
	item, err := s.queue.Get(ctx, req.GetReviewId())
	if err != nil {
		if errors.Is(err, ErrReviewNotFound) {
			return nil, status.Error(codes.NotFound, err.Error())
		}
		return nil, status.Error(codes.Internal, err.Error())
	}

	card := &validationv1.ReviewCard{
		ReviewId:   item.ID,
		ArtifactId: item.ArtifactID,
	}
	if g, ok := item.Card["call_graph"].(map[string]any); ok {
		if s, err := structpb.NewStruct(g); err == nil {
			card.CallGraph = s
		}
	}
	if d, ok := item.Card["param_diff"].(map[string]any); ok {
		if s, err := structpb.NewStruct(d); err == nil {
			card.ParamDiff = s
		}
	}
	if r, ok := item.Card["risk_breakdown"].(map[string]any); ok {
		if s, err := structpb.NewStruct(r); err == nil {
			card.RiskBreakdown = s
		}
	}
	return &validationv1.GetReviewCardResponse{Card: card}, nil
}

func verdictFromProto(v validationv1.Verdict) (Verdict, bool) {
	switch v {
	case validationv1.Verdict_VERDICT_APPROVE:
		return VerdictApprove, true
	case validationv1.Verdict_VERDICT_REJECT:
		return VerdictReject, true
	case validationv1.Verdict_VERDICT_EDIT:
		return VerdictEdit, true
	default:
		return "", false
	}
}

// SubmitVerdict implements the RPC.
func (s *GRPCServer) SubmitVerdict(ctx context.Context, req *validationv1.SubmitVerdictRequest) (*validationv1.SubmitVerdictResponse, error) {
	v, ok := verdictFromProto(req.GetVerdict())
	if !ok {
		return nil, status.Error(codes.InvalidArgument, "verdict must be approve/reject/edit")
	}
	if req.GetReviewerId() == "" {
		return nil, status.Error(codes.InvalidArgument, "reviewer_id is required")
	}

	item, err := s.queue.Decide(ctx, req.GetReviewId(), v, req.GetReviewerId(), req.GetComment())
	if err != nil {
		if errors.Is(err, ErrReviewNotFound) {
			return nil, status.Error(codes.NotFound, err.Error())
		}
		return nil, status.Error(codes.Internal, err.Error())
	}

	var edited map[string]any
	if c := req.GetEditedContent(); c != nil {
		edited = c.AsMap()
	}
	if v == VerdictEdit && len(edited) == 0 {
		return nil, status.Error(codes.InvalidArgument, "edit verdict requires edited_content")
	}
	if err := s.orch.ApplyVerdict(ctx, item, v, edited, req.GetReviewerId()); err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	return &validationv1.SubmitVerdictResponse{Accepted: true}, nil
}
