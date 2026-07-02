package projection

import (
	"context"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/structpb"

	projectionv1 "github.com/aes-platform/aes/gen/projection/v1"
)

// GRPCServer implements projectionv1.ProjectionServiceServer.
type GRPCServer struct {
	projectionv1.UnimplementedProjectionServiceServer
	svc *Service
}

// NewGRPCServer wires the handler.
func NewGRPCServer(svc *Service) *GRPCServer {
	return &GRPCServer{svc: svc}
}

// RecordFeedback implements the RPC (TRS §4.5: the gateway reports the
// tool selected by the agent; projection publishes projection.feedback).
func (g *GRPCServer) RecordFeedback(ctx context.Context, req *projectionv1.RecordFeedbackRequest) (*projectionv1.RecordFeedbackResponse, error) {
	if req.GetSelectedToolId() == "" {
		return nil, status.Error(codes.InvalidArgument, "selected_tool_id is required")
	}
	if err := g.svc.RecordFeedback(ctx, req.GetSessionId(), req.GetSelectedToolId(), req.GetOfferedToolIds()); err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	return &projectionv1.RecordFeedbackResponse{}, nil
}

// ProjectTools implements the RPC.
func (g *GRPCServer) ProjectTools(ctx context.Context, req *projectionv1.ProjectToolsRequest) (*projectionv1.ProjectToolsResponse, error) {
	r := Request{
		AgentID:      req.GetAgentId(),
		SessionID:    req.GetSessionId(),
		Context:      req.GetContext(),
		OntologyRefs: req.GetOntologyRefs(),
		History:      req.GetHistory(),
	}
	if b := req.GetBudget(); b != nil {
		r.Budget = Budget{MaxTools: int(b.GetMaxTools()), MaxTokens: int(b.GetMaxTokens())}
	}

	res, err := g.svc.Project(ctx, r)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}

	resp := &projectionv1.ProjectToolsResponse{FromCache: res.FromCache}
	for _, t := range res.Tools {
		pb := &projectionv1.ToolDescriptor{
			Id:              t.ID,
			Name:            t.Name,
			Description:     t.Description,
			Status:          t.Status,
			EstimatedTokens: int32(t.EstimatedTokens), // #nosec G115 -- token estimates are small
		}
		if t.InputSchema != nil {
			if s, err := structpb.NewStruct(t.InputSchema); err == nil {
				pb.InputSchema = s
			}
		}
		resp.Tools = append(resp.Tools, pb)
	}
	return resp, nil
}
