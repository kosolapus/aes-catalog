package repository

import (
	"context"
	"errors"
	"math"
	"strings"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/structpb"
	"google.golang.org/protobuf/types/known/timestamppb"

	eventsv1 "github.com/aes-platform/aes/gen/events/v1"
	repositoryv1 "github.com/aes-platform/aes/gen/repository/v1"
)

// GRPCServer implements repositoryv1.RepositoryServiceServer.
type GRPCServer struct {
	repositoryv1.UnimplementedRepositoryServiceServer
	store    *Store
	embedder func(ctx context.Context, text string) ([]float32, error)
}

// NewGRPCServer wires the read/write API to a store.
func NewGRPCServer(store *Store) *GRPCServer {
	return &GRPCServer{store: store}
}

// WithEmbedder enables ReindexEmbeddings RPC.
func (s *GRPCServer) WithEmbedder(embed func(ctx context.Context, text string) ([]float32, error)) *GRPCServer {
	s.embedder = embed
	return s
}

func typeToProto(t Type) eventsv1.ArtifactType {
	switch t {
	case TypeTool:
		return eventsv1.ArtifactType_ARTIFACT_TYPE_TOOL
	case TypeSkill:
		return eventsv1.ArtifactType_ARTIFACT_TYPE_SKILL
	case TypeRoutine:
		return eventsv1.ArtifactType_ARTIFACT_TYPE_ROUTINE
	case TypeReflex:
		return eventsv1.ArtifactType_ARTIFACT_TYPE_REFLEX
	case TypeRule:
		return eventsv1.ArtifactType_ARTIFACT_TYPE_RULE
	case TypePrompt:
		return eventsv1.ArtifactType_ARTIFACT_TYPE_PROMPT
	case TypePackage:
		return eventsv1.ArtifactType_ARTIFACT_TYPE_PACKAGE
	case TypeOpenSpecChange:
		return eventsv1.ArtifactType_ARTIFACT_TYPE_OPENSPEC_CHANGE
	default:
		return eventsv1.ArtifactType_ARTIFACT_TYPE_UNSPECIFIED
	}
}

func statusToProto(s Status) eventsv1.ArtifactStatus {
	switch s {
	case StatusDraft:
		return eventsv1.ArtifactStatus_ARTIFACT_STATUS_DRAFT
	case StatusPublished:
		return eventsv1.ArtifactStatus_ARTIFACT_STATUS_PUBLISHED
	case StatusDeprecated:
		return eventsv1.ArtifactStatus_ARTIFACT_STATUS_DEPRECATED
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
			Actor:      r.Actor,
			Reason:     r.Reason,
			Trigger:    r.Trigger,
		})
	}
	return out
}

func artifactToProto(a Artifact) (*repositoryv1.Artifact, error) {
	params, err := structpb.NewStruct(orEmpty(a.ParametersSchema))
	if err != nil {
		return nil, status.Errorf(codes.Internal, "encode parameters: %v", err)
	}
	contentMap := orEmpty(a.Content)
	if a.Provenance.FormationLineage != nil {
		if contentMap == nil {
			contentMap = map[string]any{}
		} else {
			cloned := make(map[string]any, len(contentMap)+1)
			for k, v := range contentMap {
				cloned[k] = v
			}
			contentMap = cloned
		}
		contentMap["formation_lineage"] = a.Provenance.FormationLineage
	}
	content, err := structpb.NewStruct(contentMap)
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
		Provenance:       provenanceToProto(a.Provenance),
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
	f := ListFilter{
		OntologyRef: req.GetOntologyRef(),
		Name:        req.GetName(),
		CatalogKind: req.GetCatalogKind(),
	}
	if st := statusFromProto(req.GetStatus()); st != "" {
		f.Status = st
	}
	if t := typeFromProto(req.GetType()); t != "" {
		f.Type = t
	}

	limit := pageLimit(req.GetPageSize())
	offset, tokenLimit, err := decodePageToken(req.GetPageToken())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}
	if tokenLimit > 0 && req.GetPageSize() <= 0 {
		limit = tokenLimit
	}
	f.Limit = limit + 1 // fetch one extra to detect a next page
	f.Offset = offset

	list, err := s.store.List(ctx, f)
	if err != nil {
		return nil, mapErr(err)
	}
	resp := &repositoryv1.ListArtifactsResponse{}
	for i, a := range list {
		if i >= limit {
			resp.NextPageToken = encodePageToken(offset+limit, limit)
			break
		}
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
	results, err := s.store.SearchByEmbedding(ctx, req.GetEmbedding(), topK, req.GetMinSimilarity(), statusFromProto(req.GetStatusFilter()))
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

// GetArtifactProvenance implements the RPC.
func (s *GRPCServer) GetArtifactProvenance(ctx context.Context, req *repositoryv1.GetArtifactProvenanceRequest) (*repositoryv1.GetArtifactProvenanceResponse, error) {
	view, err := s.store.GetProvenance(ctx, req.GetId())
	if err != nil {
		return nil, mapErr(err)
	}
	resp := &repositoryv1.GetArtifactProvenanceResponse{
		ArtifactId: view.ArtifactID,
		CreatedBy:  view.CreatedBy,
	}
	for _, p := range view.Parents {
		resp.Parents = append(resp.Parents, &repositoryv1.ResolvedParentArtifact{
			Id:      p.ID,
			Name:    p.Name,
			Type:    string(p.Type),
			Status:  string(p.Status),
			Version: p.Version,
		})
	}
	for _, sess := range view.SourceSessions {
		item := &repositoryv1.ResolvedSourceSession{
			SessionId: sess.SessionID,
			AgentId:   sess.AgentID,
		}
		if !sess.StartedAt.IsZero() {
			item.StartedAt = timestamppb.New(sess.StartedAt)
		}
		resp.SourceSessions = append(resp.SourceSessions, item)
	}
	for _, rec := range view.PromotionChain {
		resp.PromotionChain = append(resp.PromotionChain, &eventsv1.PromotionRecord{
			FromStatus: rec.From,
			ToStatus:   rec.To,
			At:         timestamppb.New(rec.At),
			Actor:      rec.Actor,
			Reason:     rec.Reason,
			Trigger:    rec.Trigger,
		})
	}
	return resp, nil
}

// ReindexEmbeddings implements the RPC.
func (s *GRPCServer) ReindexEmbeddings(ctx context.Context, req *repositoryv1.ReindexEmbeddingsRequest) (*repositoryv1.ReindexEmbeddingsResponse, error) {
	if s.embedder == nil {
		return nil, status.Error(codes.FailedPrecondition, "embedder not configured")
	}
	n, err := s.store.ReindexEmbeddings(ctx, s.embedder, int(req.GetBatchSize()))
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	if n > math.MaxInt32 {
		n = math.MaxInt32
	}
	return &repositoryv1.ReindexEmbeddingsResponse{Reindexed: int32(n)}, nil
}

// parseStatus resolves a lowercase lifecycle status name.
func parseStatus(s string) (Status, bool) { return ParseStatus(s) }

// mapWriteErr keeps domain rejections (invalid transition, failed validation)
// out of the Internal bucket so the Admin UI can surface them.
// ifMatch resolves the optimistic-concurrency tag: the request field, or the
// HTTP `If-Match` header forwarded by grpc-gateway. Quotes and a weak
// validator prefix are stripped so `"abc"`, `W/"abc"` and `abc` all match.
func ifMatch(ctx context.Context, field string) string {
	raw := field
	if raw == "" {
		if md, ok := metadata.FromIncomingContext(ctx); ok {
			for _, key := range []string{"grpcgateway-if-match", "if-match"} {
				if vals := md.Get(key); len(vals) > 0 {
					raw = vals[0]
					break
				}
			}
		}
	}
	raw = strings.TrimSpace(raw)
	raw = strings.TrimPrefix(raw, "W/")
	raw = strings.Trim(raw, `"`)
	if raw == "*" {
		return ""
	}
	return raw
}

func mapWriteErr(err error) error {
	switch {
	case err == nil:
		return nil
	case errors.Is(err, ErrNotFound):
		return status.Error(codes.NotFound, err.Error())
	case errors.Is(err, ErrPreconditionFailed):
		// grpc-gateway maps ABORTED to HTTP 409 Conflict.
		return status.Error(codes.Aborted, err.Error())
	case strings.Contains(err.Error(), "invalid status transition"):
		return status.Error(codes.FailedPrecondition, err.Error())
	default:
		return status.Error(codes.Internal, err.Error())
	}
}

func typeFromProto(t eventsv1.ArtifactType) Type {
	switch t {
	case eventsv1.ArtifactType_ARTIFACT_TYPE_TOOL:
		return TypeTool
	case eventsv1.ArtifactType_ARTIFACT_TYPE_SKILL:
		return TypeSkill
	case eventsv1.ArtifactType_ARTIFACT_TYPE_ROUTINE:
		return TypeRoutine
	case eventsv1.ArtifactType_ARTIFACT_TYPE_REFLEX:
		return TypeReflex
	case eventsv1.ArtifactType_ARTIFACT_TYPE_RULE:
		return TypeRule
	case eventsv1.ArtifactType_ARTIFACT_TYPE_PROMPT:
		return TypePrompt
	case eventsv1.ArtifactType_ARTIFACT_TYPE_PACKAGE:
		return TypePackage
	case eventsv1.ArtifactType_ARTIFACT_TYPE_OPENSPEC_CHANGE:
		return TypeOpenSpecChange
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
	case eventsv1.RiskLevel_RISK_LEVEL_LOW:
		return RiskLow
	default:
		return RiskLow
	}
}

// statusFromProto maps wire values, legacy ones included, onto the
// three-state lifecycle.
func statusFromProto(s eventsv1.ArtifactStatus) Status {
	if s == eventsv1.ArtifactStatus_ARTIFACT_STATUS_UNSPECIFIED {
		return ""
	}
	st, _ := ParseStatus(s.String())
	return st
}

// UpsertArtifact implements the write RPC: the repository is the write API,
// admin and agent mutations do not go through an event bus.
func (s *GRPCServer) UpsertArtifact(ctx context.Context, req *repositoryv1.UpsertArtifactRequest) (*repositoryv1.UpsertArtifactResponse, error) {
	pbIn := req.GetArtifact()
	if pbIn == nil {
		return nil, status.Error(codes.InvalidArgument, "artifact is required")
	}
	if pbIn.GetName() == "" {
		return nil, status.Error(codes.InvalidArgument, "name is required")
	}
	a := Artifact{
		ID:           pbIn.GetId(),
		Name:         pbIn.GetName(),
		Type:         typeFromProto(pbIn.GetType()),
		Status:       statusFromProto(pbIn.GetStatus()),
		RiskLevel:    riskFromProto(pbIn.GetRiskLevel()),
		Version:      pbIn.GetVersion(),
		Description:  pbIn.GetDescription(),
		OntologyRefs: pbIn.GetOntologyRefs(),
	}
	if a.Status == "" {
		a.Status = StatusDraft
	}
	if pbIn.GetParametersSchema() != nil {
		a.ParametersSchema = pbIn.GetParametersSchema().AsMap()
	}
	if pbIn.GetContent() != nil {
		a.Content = pbIn.GetContent().AsMap()
	}
	if pbIn.GetProvenance() != nil {
		a.Provenance.CreatedBy = pbIn.GetProvenance().GetCreatedBy()
	}
	if a.Provenance.CreatedBy == "" {
		a.Provenance.CreatedBy = "admin"
	}
	if err := a.Validate(); err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	opts := UpsertOptions{RefreshMetadata: req.GetRefreshMetadata()}
	if raw := req.GetBump(); raw != "" {
		bump, ok := ParseBump(raw)
		if !ok {
			return nil, status.Error(codes.InvalidArgument, "bump must be patch, minor or major")
		}
		opts.Bump = &bump
	}
	opts.ExpectedContentHash = ifMatch(ctx, req.GetIfMatch())
	saved, err := s.store.Upsert(ctx, a, opts)
	if err != nil {
		return nil, mapWriteErr(err)
	}
	pb, err := artifactToProto(saved)
	if err != nil {
		return nil, err
	}
	return &repositoryv1.UpsertArtifactResponse{Artifact: pb}, nil
}

// TransitionArtifactStatus implements the admin lifecycle RPC.
func (s *GRPCServer) TransitionArtifactStatus(ctx context.Context, req *repositoryv1.TransitionArtifactStatusRequest) (*repositoryv1.TransitionArtifactStatusResponse, error) {
	if req.GetArtifactId() == "" {
		return nil, status.Error(codes.InvalidArgument, "artifact_id is required")
	}
	raw := req.GetTargetStatus()
	if raw == "" {
		raw = req.GetToStatus()
	}
	to, ok := parseStatus(raw)
	if !ok {
		return nil, status.Error(codes.InvalidArgument, "invalid target_status")
	}
	actor := req.GetActor()
	if actor == "" {
		actor = "admin"
	}
	if err := s.store.UpdateStatus(ctx, req.GetArtifactId(), to, TransitionMeta{
		Actor:   actor,
		Reason:  req.GetReason(),
		Trigger: "admin",
	}); err != nil {
		return nil, mapWriteErr(err)
	}
	return &repositoryv1.TransitionArtifactStatusResponse{Accepted: true}, nil
}

// UpdateArtifactOntologyRefs implements the admin ontology refs RPC.
func (s *GRPCServer) UpdateArtifactOntologyRefs(ctx context.Context, req *repositoryv1.UpdateArtifactOntologyRefsRequest) (*repositoryv1.UpdateArtifactOntologyRefsResponse, error) {
	if req.GetArtifactId() == "" {
		return nil, status.Error(codes.InvalidArgument, "artifact_id is required")
	}
	actor := req.GetActor()
	if actor == "" {
		actor = "admin"
	}
	if err := s.store.UpdateOntologyRefs(ctx, req.GetArtifactId(), req.GetOntologyRefs(), TransitionMeta{
		Actor:   actor,
		Reason:  req.GetReason(),
		Trigger: "admin",
	}); err != nil {
		return nil, mapWriteErr(err)
	}
	return &repositoryv1.UpdateArtifactOntologyRefsResponse{Accepted: true}, nil
}
