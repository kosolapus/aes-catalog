package repository

import (
	"context"
	"errors"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/structpb"
	"google.golang.org/protobuf/types/known/timestamppb"

	eventsv1 "github.com/aes-platform/aes/gen/events/v1"
	repositoryv1 "github.com/aes-platform/aes/gen/repository/v1"
)

// GRPCServer implements repositoryv1.RepositoryServiceServer (read-only).
type GRPCServer struct {
	repositoryv1.UnimplementedRepositoryServiceServer
	store *Store
}

// NewGRPCServer wires the read API to a store.
func NewGRPCServer(store *Store) *GRPCServer {
	return &GRPCServer{store: store}
}

func typeToProto(t Type) eventsv1.ArtifactType {
	switch t {
	case TypeSkill:
		return eventsv1.ArtifactType_ARTIFACT_TYPE_SKILL
	case TypeRoutine:
		return eventsv1.ArtifactType_ARTIFACT_TYPE_ROUTINE
	case TypeReflex:
		return eventsv1.ArtifactType_ARTIFACT_TYPE_REFLEX
	default:
		return eventsv1.ArtifactType_ARTIFACT_TYPE_UNSPECIFIED
	}
}

func statusToProto(s Status) eventsv1.ArtifactStatus {
	switch s {
	case StatusDraft:
		return eventsv1.ArtifactStatus_ARTIFACT_STATUS_DRAFT
	case StatusExperimental:
		return eventsv1.ArtifactStatus_ARTIFACT_STATUS_EXPERIMENTAL
	case StatusVerified:
		return eventsv1.ArtifactStatus_ARTIFACT_STATUS_VERIFIED
	case StatusApproved:
		return eventsv1.ArtifactStatus_ARTIFACT_STATUS_APPROVED
	case StatusDeprecated:
		return eventsv1.ArtifactStatus_ARTIFACT_STATUS_DEPRECATED
	case StatusRejected:
		return eventsv1.ArtifactStatus_ARTIFACT_STATUS_REJECTED
	default:
		return eventsv1.ArtifactStatus_ARTIFACT_STATUS_UNSPECIFIED
	}
}

func riskToProto(r RiskLevel) eventsv1.RiskLevel {
	switch r {
	case RiskMedium:
		return eventsv1.RiskLevel_RISK_LEVEL_MEDIUM
	case RiskHigh:
		return eventsv1.RiskLevel_RISK_LEVEL_HIGH
	case RiskLow:
		return eventsv1.RiskLevel_RISK_LEVEL_LOW
	default:
		return eventsv1.RiskLevel_RISK_LEVEL_UNSPECIFIED
	}
}

func provenanceToProto(p Provenance) *eventsv1.Provenance {
	out := &eventsv1.Provenance{
		SourceSessions:  p.SourceSessions,
		ParentArtifacts: p.ParentArtifacts,
		CreatedBy:       p.CreatedBy,
	}
	for _, r := range p.PromotionHistory {
		out.PromotionHistory = append(out.PromotionHistory, &eventsv1.PromotionRecord{
			FromStatus: r.From,
			ToStatus:   r.To,
			At:         timestamppb.New(r.At),
		})
	}
	return out
}

func artifactToProto(a Artifact) (*repositoryv1.Artifact, error) {
	params, err := structpb.NewStruct(orEmpty(a.ParametersSchema))
	if err != nil {
		return nil, status.Errorf(codes.Internal, "encode parameters: %v", err)
	}
	content, err := structpb.NewStruct(orEmpty(a.Content))
	if err != nil {
		return nil, status.Errorf(codes.Internal, "encode content: %v", err)
	}
	return &repositoryv1.Artifact{
		Content:          content,
		Id:               a.ID,
		Type:             typeToProto(a.Type),
		Status:           statusToProto(a.Status),
		RiskLevel:        riskToProto(a.RiskLevel),
		Version:          a.Version,
		ContentHash:      a.ContentHash,
		Name:             a.Name,
		Description:      a.Description,
		OntologyRefs:     a.OntologyRefs,
		ParametersSchema: params,
		Provenance: provenanceToProto(a.Provenance),
		Metrics: &repositoryv1.ArtifactMetrics{
			UsageCount:   a.Metrics.UsageCount,
			SuccessRate:  a.Metrics.SuccessRate,
			AvgLatencyMs: a.Metrics.AvgLatencyMs,
		},
		CreatedAt: timestamppb.New(a.CreatedAt),
		UpdatedAt: timestamppb.New(a.UpdatedAt),
	}, nil
}

func mapErr(err error) error {
	switch {
	case err == nil:
		return nil
	case errors.Is(err, ErrNotFound):
		return status.Error(codes.NotFound, err.Error())
	default:
		return status.Error(codes.Internal, err.Error())
	}
}

// GetArtifact implements the RPC.
func (s *GRPCServer) GetArtifact(ctx context.Context, req *repositoryv1.GetArtifactRequest) (*repositoryv1.GetArtifactResponse, error) {
	a, err := s.store.Get(ctx, req.GetId())
	if err != nil {
		return nil, mapErr(err)
	}
	pb, err := artifactToProto(a)
	if err != nil {
		return nil, err
	}
	return &repositoryv1.GetArtifactResponse{Artifact: pb}, nil
}

// ListArtifacts implements the RPC.
func (s *GRPCServer) ListArtifacts(ctx context.Context, req *repositoryv1.ListArtifactsRequest) (*repositoryv1.ListArtifactsResponse, error) {
	f := ListFilter{OntologyRef: req.GetOntologyRef(), Name: req.GetName()}
	if st := statusFromProto(req.GetStatus()); st != "" {
		f.Status = st
	}
	switch req.GetType() {
	case eventsv1.ArtifactType_ARTIFACT_TYPE_SKILL:
		f.Type = TypeSkill
	case eventsv1.ArtifactType_ARTIFACT_TYPE_ROUTINE:
		f.Type = TypeRoutine
	case eventsv1.ArtifactType_ARTIFACT_TYPE_REFLEX:
		f.Type = TypeReflex
	}
	if req.GetPageSize() > 0 {
		f.Limit = int(req.GetPageSize())
	}

	list, err := s.store.List(ctx, f)
	if err != nil {
		return nil, mapErr(err)
	}
	resp := &repositoryv1.ListArtifactsResponse{}
	for _, a := range list {
		pb, err := artifactToProto(a)
		if err != nil {
			return nil, err
		}
		resp.Artifacts = append(resp.Artifacts, pb)
	}
	return resp, nil
}

// SearchByEmbedding implements the RPC.
func (s *GRPCServer) SearchByEmbedding(ctx context.Context, req *repositoryv1.SearchByEmbeddingRequest) (*repositoryv1.SearchByEmbeddingResponse, error) {
	topK := int(req.GetTopK())
	if topK <= 0 {
		topK = 10
	}
	results, err := s.store.SearchByEmbedding(ctx, req.GetEmbedding(), topK, req.GetMinSimilarity())
	if err != nil {
		return nil, mapErr(err)
	}
	resp := &repositoryv1.SearchByEmbeddingResponse{}
	for _, r := range results {
		pb, err := artifactToProto(r.Artifact)
		if err != nil {
			return nil, err
		}
		resp.Results = append(resp.Results, &repositoryv1.SearchResult{
			Artifact:   pb,
			Similarity: r.Similarity,
		})
	}
	return resp, nil
}

// GetVersionHistory implements the RPC.
func (s *GRPCServer) GetVersionHistory(ctx context.Context, req *repositoryv1.GetVersionHistoryRequest) (*repositoryv1.GetVersionHistoryResponse, error) {
	history, err := s.store.VersionHistory(ctx, req.GetArtifactId())
	if err != nil {
		return nil, mapErr(err)
	}
	resp := &repositoryv1.GetVersionHistoryResponse{}
	for _, v := range history {
		pb := &repositoryv1.ArtifactVersion{
			Version:     v.Version,
			ContentHash: v.ContentHash,
		}
		if v.CreatedAt.Valid {
			pb.CreatedAt = timestamppb.New(v.CreatedAt.Time)
		}
		resp.Versions = append(resp.Versions, pb)
	}
	return resp, nil
}
