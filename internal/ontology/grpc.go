package ontology

import (
	"context"
	"errors"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/structpb"
	"google.golang.org/protobuf/types/known/timestamppb"

	ontologyv1 "github.com/aes-platform/aes/gen/ontology/v1"
)

// GRPCServer implements ontologyv1.OntologyServiceServer on top of Store.
type GRPCServer struct {
	ontologyv1.UnimplementedOntologyServiceServer
	store     *Store
	schemaPub SchemaPublisher
}

// GRPCOption configures the ontology gRPC server.
type GRPCOption func(*GRPCServer)

// WithSchemaPublisher enables PublishSchema Kafka invalidation.
func WithSchemaPublisher(pub SchemaPublisher) GRPCOption {
	return func(s *GRPCServer) {
		s.schemaPub = pub
	}
}

// NewGRPCServer wires the handler to a store.
func NewGRPCServer(store *Store, opts ...GRPCOption) *GRPCServer {
	s := &GRPCServer{store: store}
	for _, opt := range opts {
		opt(s)
	}
	return s
}

func taxonomyToProto(d TaxonomyDomain) *ontologyv1.TaxonomyDomain {
	return &ontologyv1.TaxonomyDomain{
		Id:       d.Name,
		Name:     d.Name,
		Label:    d.Description,
		ParentId: d.Parent,
	}
}

func kindFromProto(k ontologyv1.EntityKind) Kind {
	switch k {
	case ontologyv1.EntityKind_ENTITY_KIND_DSL_TOOL:
		return KindDSLTool
	case ontologyv1.EntityKind_ENTITY_KIND_SKILL:
		return KindSkill
	case ontologyv1.EntityKind_ENTITY_KIND_ROUTINE:
		return KindRoutine
	case ontologyv1.EntityKind_ENTITY_KIND_REFLEX:
		return KindReflex
	default:
		return ""
	}
}

func kindToProto(k Kind) ontologyv1.EntityKind {
	switch k {
	case KindDSLTool:
		return ontologyv1.EntityKind_ENTITY_KIND_DSL_TOOL
	case KindSkill:
		return ontologyv1.EntityKind_ENTITY_KIND_SKILL
	case KindRoutine:
		return ontologyv1.EntityKind_ENTITY_KIND_ROUTINE
	case KindReflex:
		return ontologyv1.EntityKind_ENTITY_KIND_REFLEX
	default:
		return ontologyv1.EntityKind_ENTITY_KIND_UNSPECIFIED
	}
}

func relTypeFromProto(t ontologyv1.RelationType) RelationType {
	switch t {
	case ontologyv1.RelationType_RELATION_TYPE_REQUIRES:
		return RelationRequires
	case ontologyv1.RelationType_RELATION_TYPE_COMPOSED_OF:
		return RelationComposedOf
	case ontologyv1.RelationType_RELATION_TYPE_EVOLVES_TO:
		return RelationEvolvesTo
	default:
		return ""
	}
}

func relTypeToProto(t RelationType) ontologyv1.RelationType {
	switch t {
	case RelationRequires:
		return ontologyv1.RelationType_RELATION_TYPE_REQUIRES
	case RelationComposedOf:
		return ontologyv1.RelationType_RELATION_TYPE_COMPOSED_OF
	case RelationEvolvesTo:
		return ontologyv1.RelationType_RELATION_TYPE_EVOLVES_TO
	default:
		return ontologyv1.RelationType_RELATION_TYPE_UNSPECIFIED
	}
}

func entityToProto(et EntityType) (*ontologyv1.EntityType, error) {
	schema, err := structpb.NewStruct(et.Schema)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "encode schema: %v", err)
	}
	return &ontologyv1.EntityType{
		Id:        et.ID,
		Name:      et.Name,
		Kind:      kindToProto(et.Kind),
		Schema:    schema,
		Version:   et.Version,
		CreatedAt: timestamppb.New(et.CreatedAt),
		UpdatedAt: timestamppb.New(et.UpdatedAt),
	}, nil
}

func mapStoreErr(err error) error {
	switch {
	case err == nil:
		return nil
	case errors.Is(err, ErrNotFound):
		return status.Error(codes.NotFound, err.Error())
	default:
		return status.Error(codes.Internal, err.Error())
	}
}

// CreateEntityType implements the RPC.
func (s *GRPCServer) CreateEntityType(ctx context.Context, req *ontologyv1.CreateEntityTypeRequest) (*ontologyv1.CreateEntityTypeResponse, error) {
	et := EntityType{
		Name: req.GetName(),
		Kind: kindFromProto(req.GetKind()),
	}
	if req.GetSchema() != nil {
		et.Schema = req.GetSchema().AsMap()
	}
	if err := et.Validate(); err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	created, err := s.store.CreateEntityType(ctx, et)
	if err != nil {
		return nil, mapStoreErr(err)
	}
	pb, err := entityToProto(created)
	if err != nil {
		return nil, err
	}
	return &ontologyv1.CreateEntityTypeResponse{EntityType: pb}, nil
}

// GetEntityType implements the RPC.
func (s *GRPCServer) GetEntityType(ctx context.Context, req *ontologyv1.GetEntityTypeRequest) (*ontologyv1.GetEntityTypeResponse, error) {
	et, err := s.store.GetEntityType(ctx, req.GetId())
	if err != nil {
		return nil, mapStoreErr(err)
	}
	pb, err := entityToProto(et)
	if err != nil {
		return nil, err
	}
	return &ontologyv1.GetEntityTypeResponse{EntityType: pb}, nil
}

// ListEntityTypes implements the RPC.
func (s *GRPCServer) ListEntityTypes(ctx context.Context, req *ontologyv1.ListEntityTypesRequest) (*ontologyv1.ListEntityTypesResponse, error) {
	limit := pageLimit(req.GetPageSize())
	offset, tokenLimit, err := decodePageToken(req.GetPageToken())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}
	if tokenLimit > 0 && req.GetPageSize() <= 0 {
		limit = tokenLimit
	}

	list, nextToken, err := s.store.ListEntityTypesPage(ctx, kindFromProto(req.GetKind()), offset, limit)
	if err != nil {
		return nil, mapStoreErr(err)
	}
	resp := &ontologyv1.ListEntityTypesResponse{NextPageToken: nextToken}
	for _, et := range list {
		pb, err := entityToProto(et)
		if err != nil {
			return nil, err
		}
		resp.EntityTypes = append(resp.EntityTypes, pb)
	}
	return resp, nil
}

// UpdateEntityType implements the RPC.
func (s *GRPCServer) UpdateEntityType(ctx context.Context, req *ontologyv1.UpdateEntityTypeRequest) (*ontologyv1.UpdateEntityTypeResponse, error) {
	var schema map[string]any
	if req.GetSchema() != nil {
		schema = req.GetSchema().AsMap()
	}
	et, err := s.store.UpdateEntityTypeSchema(ctx, req.GetId(), schema)
	if err != nil {
		return nil, mapStoreErr(err)
	}
	pb, err := entityToProto(et)
	if err != nil {
		return nil, err
	}
	return &ontologyv1.UpdateEntityTypeResponse{EntityType: pb}, nil
}

// DeleteEntityType implements the RPC.
func (s *GRPCServer) DeleteEntityType(ctx context.Context, req *ontologyv1.DeleteEntityTypeRequest) (*ontologyv1.DeleteEntityTypeResponse, error) {
	if err := s.store.DeleteEntityType(ctx, req.GetId()); err != nil {
		return nil, mapStoreErr(err)
	}
	return &ontologyv1.DeleteEntityTypeResponse{}, nil
}

// CreateRelation implements the RPC.
func (s *GRPCServer) CreateRelation(ctx context.Context, req *ontologyv1.CreateRelationRequest) (*ontologyv1.CreateRelationResponse, error) {
	r := Relation{
		FromEntityID: req.GetFromEntityId(),
		ToEntityID:   req.GetToEntityId(),
		Type:         relTypeFromProto(req.GetType()),
	}
	if err := r.Validate(); err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}
	created, err := s.store.CreateRelation(ctx, r)
	if err != nil {
		return nil, mapStoreErr(err)
	}
	return &ontologyv1.CreateRelationResponse{Relation: &ontologyv1.Relation{
		Id:           created.ID,
		FromEntityId: created.FromEntityID,
		ToEntityId:   created.ToEntityID,
		Type:         relTypeToProto(created.Type),
	}}, nil
}

// ListRelationsByEntity implements the RPC.
func (s *GRPCServer) ListRelationsByEntity(ctx context.Context, req *ontologyv1.ListRelationsByEntityRequest) (*ontologyv1.ListRelationsByEntityResponse, error) {
	list, err := s.store.ListRelationsByEntity(ctx, req.GetEntityId())
	if err != nil {
		return nil, mapStoreErr(err)
	}
	resp := &ontologyv1.ListRelationsByEntityResponse{}
	for _, r := range list {
		resp.Relations = append(resp.Relations, &ontologyv1.Relation{
			Id:           r.ID,
			FromEntityId: r.FromEntityID,
			ToEntityId:   r.ToEntityID,
			Type:         relTypeToProto(r.Type),
		})
	}
	return resp, nil
}

// DeleteRelation implements the RPC.
func (s *GRPCServer) DeleteRelation(ctx context.Context, req *ontologyv1.DeleteRelationRequest) (*ontologyv1.DeleteRelationResponse, error) {
	if err := s.store.DeleteRelation(ctx, req.GetId()); err != nil {
		return nil, mapStoreErr(err)
	}
	return &ontologyv1.DeleteRelationResponse{}, nil
}

// ValidateMetadata implements the RPC.
func (s *GRPCServer) ValidateMetadata(ctx context.Context, req *ontologyv1.ValidateMetadataRequest) (*ontologyv1.ValidateMetadataResponse, error) {
	et, err := s.store.GetEntityType(ctx, req.GetEntityTypeId())
	if err != nil {
		return nil, mapStoreErr(err)
	}
	var metadata map[string]any
	if req.GetMetadata() != nil {
		metadata = req.GetMetadata().AsMap()
	}
	errs := ValidateMetadata(et.Schema, metadata)
	return &ontologyv1.ValidateMetadataResponse{
		Valid:  len(errs) == 0,
		Errors: errs,
	}, nil
}

// ValidateOntologyRefs implements the RPC.
func (s *GRPCServer) ValidateOntologyRefs(ctx context.Context, req *ontologyv1.ValidateOntologyRefsRequest) (*ontologyv1.ValidateOntologyRefsResponse, error) {
	errs, err := s.store.ValidateOntologyRefs(ctx, req.GetRefs())
	if err != nil {
		return nil, mapStoreErr(err)
	}
	return &ontologyv1.ValidateOntologyRefsResponse{
		Valid:  len(errs) == 0,
		Errors: errs,
	}, nil
}

// GetSchemaVersion implements the RPC.
func (s *GRPCServer) GetSchemaVersion(ctx context.Context, _ *ontologyv1.GetSchemaVersionRequest) (*ontologyv1.GetSchemaVersionResponse, error) {
	v, err := s.store.SchemaVersion(ctx)
	if err != nil {
		return nil, mapStoreErr(err)
	}
	return &ontologyv1.GetSchemaVersionResponse{Version: v}, nil
}

// PublishSchema bumps the global schema version and emits cache invalidation.
func (s *GRPCServer) PublishSchema(ctx context.Context, _ *ontologyv1.PublishSchemaRequest) (*ontologyv1.PublishSchemaResponse, error) {
	if err := s.store.bumpSchemaVersion(ctx, bumpMinor); err != nil {
		return nil, mapStoreErr(err)
	}
	v, err := s.store.SchemaVersion(ctx)
	if err != nil {
		return nil, mapStoreErr(err)
	}
	if s.schemaPub != nil {
		if err := s.schemaPub.PublishSchemaUpdated(ctx, v); err != nil {
			return nil, status.Error(codes.Internal, err.Error())
		}
	}
	return &ontologyv1.PublishSchemaResponse{Version: v}, nil
}

// ListTaxonomyDomains implements the RPC.
func (s *GRPCServer) ListTaxonomyDomains(ctx context.Context, _ *ontologyv1.ListTaxonomyDomainsRequest) (*ontologyv1.ListTaxonomyDomainsResponse, error) {
	list, err := s.store.ListTaxonomyDomains(ctx)
	if err != nil {
		return nil, mapStoreErr(err)
	}
	resp := &ontologyv1.ListTaxonomyDomainsResponse{}
	for _, d := range list {
		resp.Domains = append(resp.Domains, taxonomyToProto(d))
	}
	return resp, nil
}

// CreateTaxonomyDomain implements the RPC.
func (s *GRPCServer) CreateTaxonomyDomain(ctx context.Context, req *ontologyv1.CreateTaxonomyDomainRequest) (*ontologyv1.CreateTaxonomyDomainResponse, error) {
	d, err := s.store.CreateTaxonomyDomain(ctx, TaxonomyDomain{
		Name:        req.GetName(),
		Parent:      req.GetParentId(),
		Description: req.GetLabel(),
	})
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}
	return &ontologyv1.CreateTaxonomyDomainResponse{Domain: taxonomyToProto(d)}, nil
}

// UpdateTaxonomyDomain implements the RPC.
func (s *GRPCServer) UpdateTaxonomyDomain(ctx context.Context, req *ontologyv1.UpdateTaxonomyDomainRequest) (*ontologyv1.UpdateTaxonomyDomainResponse, error) {
	d, err := s.store.UpdateTaxonomyDomain(ctx, req.GetId(), req.GetLabel(), req.GetParentId())
	if err != nil {
		return nil, mapStoreErr(err)
	}
	return &ontologyv1.UpdateTaxonomyDomainResponse{Domain: taxonomyToProto(d)}, nil
}

// DeleteTaxonomyDomain implements the RPC.
func (s *GRPCServer) DeleteTaxonomyDomain(ctx context.Context, req *ontologyv1.DeleteTaxonomyDomainRequest) (*ontologyv1.DeleteTaxonomyDomainResponse, error) {
	if err := s.store.DeleteTaxonomyDomain(ctx, req.GetId()); err != nil {
		return nil, mapStoreErr(err)
	}
	return &ontologyv1.DeleteTaxonomyDomainResponse{}, nil
}

// GetOntologyGraph implements the RPC.
func (s *GRPCServer) GetOntologyGraph(ctx context.Context, _ *ontologyv1.GetOntologyGraphRequest) (*ontologyv1.GetOntologyGraphResponse, error) {
	types, err := s.store.ListEntityTypes(ctx, "")
	if err != nil {
		return nil, mapStoreErr(err)
	}
	relations, err := s.store.ListAllRelations(ctx)
	if err != nil {
		return nil, mapStoreErr(err)
	}
	resp := &ontologyv1.GetOntologyGraphResponse{}
	for _, et := range types {
		pb, err := entityToProto(et)
		if err != nil {
			return nil, err
		}
		resp.Nodes = append(resp.Nodes, pb)
	}
	for _, r := range relations {
		resp.Edges = append(resp.Edges, &ontologyv1.Relation{
			Id:           r.ID,
			FromEntityId: r.FromEntityID,
			ToEntityId:   r.ToEntityID,
			Type:         relTypeToProto(r.Type),
		})
	}
	return resp, nil
}
