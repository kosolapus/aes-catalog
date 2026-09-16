package audit

import (
	"context"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/structpb"
	"google.golang.org/protobuf/types/known/timestamppb"

	auditv1 "github.com/aes-platform/aes/gen/audit/v1"
)

// GRPCServer implements auditv1.AuditServiceServer.
type GRPCServer struct {
	auditv1.UnimplementedAuditServiceServer
	store *Store
}

// NewGRPCServer wires the audit API.
func NewGRPCServer(store *Store) *GRPCServer {
	return &GRPCServer{store: store}
}

// ListEvents implements the RPC.
func (s *GRPCServer) ListEvents(ctx context.Context, req *auditv1.ListEventsRequest) (*auditv1.ListEventsResponse, error) {
	events, next, err := s.store.List(ctx, req.GetArtifactId(), req.GetActor(), req.GetAction(), int(req.GetPageSize()), req.GetPageToken())
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	resp := &auditv1.ListEventsResponse{NextPageToken: next}
	for _, ev := range events {
		item := &auditv1.AuditEvent{
			Id:         ev.ID,
			Actor:      ev.Actor,
			Action:     ev.Action,
			ArtifactId: ev.ArtifactID,
			CreatedAt:  timestamppb.New(ev.CreatedAt),
		}
		if ev.Details != nil {
			if st, err := structpb.NewStruct(ev.Details); err == nil {
				item.Details = st
			}
		}
		resp.Events = append(resp.Events, item)
	}
	return resp, nil
}
