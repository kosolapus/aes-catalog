package registry

import (
	"context"
	"errors"
	"fmt"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/structpb"
	"google.golang.org/protobuf/types/known/timestamppb"

	registryv1 "github.com/aes-platform/aes/gen/registry/v1"
	"github.com/aes-platform/aes/internal/federation"
)

// Syncer refreshes cached tools from external providers.
type Syncer interface {
	Sync(ctx context.Context, id string) (ToolSource, int, error)
	HealthCheck(ctx context.Context, id string) error
}

// GRPCServer implements registryv1.RegistryServiceServer.
type GRPCServer struct {
	registryv1.UnimplementedRegistryServiceServer
	store  *Store
	syncer Syncer
	mirror *CatalogMirror
	audit  *ToolAuditor
}

// NewGRPCServer wires the registry API.
func NewGRPCServer(store *Store, syncer Syncer, mirror *CatalogMirror, audit *ToolAuditor) *GRPCServer {
	return &GRPCServer{store: store, syncer: syncer, mirror: mirror, audit: audit}
}

func toProtoSource(ts ToolSource) *registryv1.ToolSource {
	out := &registryv1.ToolSource{
		Id:        ts.ID,
		Name:      ts.Name,
		Slug:      ts.Slug,
		Kind:      ts.Kind,
		Status:    ts.Status,
		LastError: ts.LastError,
		CreatedAt: timestamppb.New(ts.CreatedAt),
		UpdatedAt: timestamppb.New(ts.UpdatedAt),
	}
	if ts.LastSyncAt != nil {
		out.LastSyncAt = timestamppb.New(*ts.LastSyncAt)
	}
	if ts.Config != nil {
		if s, err := structpb.NewStruct(ts.Config); err == nil {
			out.Config = s
		}
	}
	return out
}

// CreateToolSource implements the RPC.
func (s *GRPCServer) CreateToolSource(ctx context.Context, req *registryv1.CreateToolSourceRequest) (*registryv1.CreateToolSourceResponse, error) {
	cfg := map[string]any{}
	if c := req.GetConfig(); c != nil {
		cfg = c.AsMap()
	}
	ts, err := s.store.Create(ctx, req.GetName(), req.GetKind(), cfg, req.GetSlug())
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	if s.audit != nil {
		s.audit.ToolSourceRegistered(ctx, ts)
	}
	if s.syncer != nil {
		go func(id string) {
			if _, _, err := s.syncer.Sync(context.Background(), id); err != nil {
				// Sync errors are persisted on the source; worker will retry.
			}
		}(ts.ID)
	}
	return &registryv1.CreateToolSourceResponse{Source: toProtoSource(ts)}, nil
}

// GetToolSource implements the RPC.
func (s *GRPCServer) GetToolSource(ctx context.Context, req *registryv1.GetToolSourceRequest) (*registryv1.GetToolSourceResponse, error) {
	ts, err := s.store.Get(ctx, req.GetId())
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return nil, status.Error(codes.NotFound, err.Error())
		}
		return nil, status.Error(codes.Internal, err.Error())
	}
	return &registryv1.GetToolSourceResponse{Source: toProtoSource(ts)}, nil
}

// ListToolSources implements the RPC.
func (s *GRPCServer) ListToolSources(ctx context.Context, req *registryv1.ListToolSourcesRequest) (*registryv1.ListToolSourcesResponse, error) {
	items, err := s.store.List(ctx, req.GetKind(), req.GetStatus())
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	resp := &registryv1.ListToolSourcesResponse{}
	for _, ts := range items {
		resp.Sources = append(resp.Sources, toProtoSource(ts))
	}
	return resp, nil
}

// UpdateToolSource implements the RPC.
func (s *GRPCServer) UpdateToolSource(ctx context.Context, req *registryv1.UpdateToolSourceRequest) (*registryv1.UpdateToolSourceResponse, error) {
	cfg := map[string]any{}
	if c := req.GetConfig(); c != nil {
		cfg = c.AsMap()
	}
	ts, err := s.store.Update(ctx, req.GetId(), req.GetName(), req.GetKind(), cfg, req.GetStatus())
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return nil, status.Error(codes.NotFound, err.Error())
		}
		return nil, status.Error(codes.Internal, err.Error())
	}
	return &registryv1.UpdateToolSourceResponse{Source: toProtoSource(ts)}, nil
}

// DeleteToolSource implements the RPC.
func (s *GRPCServer) DeleteToolSource(ctx context.Context, req *registryv1.DeleteToolSourceRequest) (*registryv1.DeleteToolSourceResponse, error) {
	ts, err := s.store.Get(ctx, req.GetId())
	if err != nil {
		if errors.Is(err, ErrNotFound) {
			return nil, status.Error(codes.NotFound, err.Error())
		}
		return nil, status.Error(codes.Internal, err.Error())
	}
	cached, err := s.store.ListCachedTools(ctx, req.GetId())
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	if s.mirror != nil {
		report, err := s.mirror.RemoveSource(ctx, req.GetId())
		if err != nil {
			return nil, status.Error(codes.Internal, err.Error())
		}
		if s.audit != nil {
			s.audit.recordMirrorReport(ctx, ts, report, "source_deleted", "source_deleted")
		}
	}
	if s.audit != nil {
		for _, tool := range cached {
			s.audit.ToolRemoved(ctx, ts, tool, "source_deleted")
		}
		s.audit.ToolSourceDeleted(ctx, ts, len(cached))
	}
	if err := s.store.Delete(ctx, req.GetId()); err != nil {
		if errors.Is(err, ErrNotFound) {
			return nil, status.Error(codes.NotFound, err.Error())
		}
		return nil, status.Error(codes.Internal, err.Error())
	}
	return &registryv1.DeleteToolSourceResponse{}, nil
}

// SyncToolSource implements the RPC.
func (s *GRPCServer) SyncToolSource(ctx context.Context, req *registryv1.SyncToolSourceRequest) (*registryv1.SyncToolSourceResponse, error) {
	ts, n, err := s.syncer.Sync(ctx, req.GetId())
	if err != nil {
		return nil, status.Error(codes.FailedPrecondition, err.Error())
	}
	return &registryv1.SyncToolSourceResponse{Source: toProtoSource(ts), ToolsSynced: int32(n)}, nil // #nosec G115 -- sync count bounded by catalog size
}

// HealthCheckToolSource implements the RPC.
func (s *GRPCServer) HealthCheckToolSource(ctx context.Context, req *registryv1.HealthCheckToolSourceRequest) (*registryv1.HealthCheckToolSourceResponse, error) {
	if err := s.syncer.HealthCheck(ctx, req.GetId()); err != nil {
		return &registryv1.HealthCheckToolSourceResponse{Healthy: false, Message: err.Error()}, nil
	}
	return &registryv1.HealthCheckToolSourceResponse{Healthy: true, Message: "ok"}, nil
}

// ListCachedTools implements the RPC.
func (s *GRPCServer) ListCachedTools(ctx context.Context, req *registryv1.ListCachedToolsRequest) (*registryv1.ListCachedToolsResponse, error) {
	tools, err := s.store.ListCachedTools(ctx, req.GetSourceId())
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	resp := &registryv1.ListCachedToolsResponse{}
	for _, t := range tools {
		ct := &registryv1.CachedTool{
			SourceId:       t.SourceID,
			Name:           t.Name,
			NamespacedName: t.NamespacedName,
			Description:    t.Description,
		}
		if t.InputSchema != nil {
			if s, err := structpb.NewStruct(t.InputSchema); err == nil {
				ct.InputSchema = s
			}
		}
		resp.Tools = append(resp.Tools, ct)
	}
	return resp, nil
}

// ReconcileLegacyFederated implements the RPC.
func (s *GRPCServer) ReconcileLegacyFederated(ctx context.Context, _ *registryv1.ReconcileLegacyFederatedRequest) (*registryv1.ReconcileLegacyFederatedResponse, error) {
	if s.mirror == nil {
		return nil, status.Error(codes.FailedPrecondition, "catalog mirror not configured")
	}
	n, err := s.mirror.ReconcileAllLegacy(ctx)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	return &registryv1.ReconcileLegacyFederatedResponse{DeprecatedCount: int32(n)}, nil
}

// CreateIntegrationSkill implements the RPC.
func (s *GRPCServer) CreateIntegrationSkill(ctx context.Context, req *registryv1.CreateIntegrationSkillRequest) (*registryv1.CreateIntegrationSkillResponse, error) {
	if s.mirror == nil {
		return nil, status.Error(codes.FailedPrecondition, "catalog mirror not configured")
	}
	ts, err := s.store.Get(ctx, req.GetSourceId())
	if err != nil {
		return nil, status.Error(codes.NotFound, err.Error())
	}
	tools, err := s.store.ListCachedTools(ctx, ts.ID)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	result, err := s.mirror.CreateIntegrationSkill(ctx, ts, req.GetSkillName(), req.GetDescription(), req.GetDomainRefs(), req.GetToolNames(), tools)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}
	if s.audit != nil {
		s.audit.ToolSourceSynced(ctx, ts, len(tools), 1, 0)
	}
	return &registryv1.CreateIntegrationSkillResponse{
		ArtifactId:   result.ArtifactID,
		ArtifactName: result.ArtifactName,
	}, nil
}

// ServiceSyncer performs sync and health checks via the federation factory.
type ServiceSyncer struct {
	store   *Store
	factory *federation.Factory
	pub     EventPublisher
	mirror  *CatalogMirror
	audit   *ToolAuditor
}

// NewServiceSyncer wires sync operations.
func NewServiceSyncer(store *Store, factory *federation.Factory, pub EventPublisher, mirror *CatalogMirror, audit *ToolAuditor) *ServiceSyncer {
	return &ServiceSyncer{store: store, factory: factory, pub: pub, mirror: mirror, audit: audit}
}

// Sync refreshes cached tools for one source.
func (s *ServiceSyncer) Sync(ctx context.Context, id string) (ToolSource, int, error) {
	ts, err := s.store.Get(ctx, id)
	if err != nil {
		return ToolSource{}, 0, err
	}
	before, err := s.store.ListCachedTools(ctx, id)
	if err != nil {
		return ToolSource{}, 0, err
	}
	src := federation.Source{ID: ts.ID, Name: ts.Name, Kind: ts.Kind, Config: ts.Config}
	tools, syncErr := s.factory.ListTools(ctx, src)
	cached := make([]CachedTool, 0, len(tools))
	for _, t := range tools {
		cached = append(cached, CachedTool{
			SourceID:       ts.ID,
			Name:           t.Name,
			NamespacedName: federation.NamespacedName(ts.NamespaceKey(), t.Name),
			Description:    t.Description,
			InputSchema:    t.InputSchema,
		})
	}
	if err := s.store.SetSyncResult(ctx, id, cached, syncErr); err != nil {
		return ToolSource{}, 0, err
	}
	updated, err := s.store.Get(ctx, id)
	if err != nil {
		return ToolSource{}, 0, err
	}
	if syncErr != nil {
		return updated, 0, syncErr
	}
	if s.mirror != nil {
		report, err := s.mirror.SyncTools(ctx, updated, cached)
		if err != nil {
			return updated, 0, fmt.Errorf("catalog mirror: %w", err)
		}
		if s.audit != nil {
			added, removed := diffCachedTools(before, cached)
			for _, tool := range added {
				s.audit.ToolRegistered(ctx, updated, tool)
			}
			for _, tool := range removed {
				s.audit.ToolRemoved(ctx, updated, tool, "sync_stale")
			}
			s.audit.recordMirrorReport(ctx, updated, report, "sync_stale", "sync_stale")
			s.audit.ToolSourceSynced(ctx, updated, len(cached), len(added), len(removed))
		}
	}
	_ = PublishToolSourceUpdated(ctx, s.pub, id, len(cached))
	return updated, len(cached), nil
}

// HealthCheck probes a source without updating the cache.
func (s *ServiceSyncer) HealthCheck(ctx context.Context, id string) error {
	ts, err := s.store.Get(ctx, id)
	if err != nil {
		return err
	}
	return s.factory.HealthCheck(ctx, federation.Source{
		ID: ts.ID, Name: ts.Name, Kind: ts.Kind, Config: ts.Config,
	})
}
