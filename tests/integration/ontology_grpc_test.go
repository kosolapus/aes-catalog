package integration

import (
	"context"
	"database/sql"
	"net"
	"testing"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	"github.com/golang-migrate/migrate/v4/source/iofs"
	_ "github.com/lib/pq"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"
	"google.golang.org/protobuf/types/known/structpb"

	ontologyv1 "github.com/aes-platform/aes/gen/ontology/v1"
	"github.com/aes-platform/aes/internal/ontology"
	"github.com/aes-platform/aes/migrations"
	"github.com/aes-platform/aes/pkg/testutil"
)

func setupOntologyGRPC(t *testing.T) ontologyv1.OntologyServiceClient {
	t.Helper()
	dsn := testutil.StartPostgres(t)

	src, err := iofs.New(migrations.FS, ".")
	if err != nil {
		t.Fatal(err)
	}
	m, err := migrate.NewWithSourceInstance("iofs", src, dsn)
	if err != nil {
		t.Fatal(err)
	}
	if err := m.Up(); err != nil {
		t.Fatal(err)
	}
	m.Close()

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })

	lis := bufconn.Listen(1 << 20)
	server := grpc.NewServer()
	ontologyv1.RegisterOntologyServiceServer(server, ontology.NewGRPCServer(ontology.NewStore(db)))
	go server.Serve(lis)
	t.Cleanup(server.Stop)

	conn, err := grpc.NewClient("passthrough:///bufnet",
		grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) {
			return lis.DialContext(ctx)
		}),
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close() })

	return ontologyv1.NewOntologyServiceClient(conn)
}

// TestIntegrationGRPCEntityTypeCRUD covers E01-F01-T04 + E01-AC-3.
func TestIntegrationGRPCEntityTypeCRUD(t *testing.T) {
	client := setupOntologyGRPC(t)
	ctx := context.Background()

	schema, _ := structpb.NewStruct(map[string]any{
		"type":     "object",
		"required": []any{"url"},
		"properties": map[string]any{
			"url": map[string]any{"type": "string"},
		},
	})

	created, err := client.CreateEntityType(ctx, &ontologyv1.CreateEntityTypeRequest{
		Name:   "http-tool",
		Kind:   ontologyv1.EntityKind_ENTITY_KIND_DSL_TOOL,
		Schema: schema,
	})
	if err != nil {
		t.Fatalf("CreateEntityType: %v", err)
	}
	id := created.GetEntityType().GetId()
	if id == "" {
		t.Fatal("no id in response")
	}

	// Invalid kind rejected
	_, err = client.CreateEntityType(ctx, &ontologyv1.CreateEntityTypeRequest{Name: "x"})
	if status.Code(err) != codes.InvalidArgument {
		t.Errorf("create with unspecified kind = %v, want InvalidArgument", err)
	}

	// NotFound mapping
	_, err = client.GetEntityType(ctx, &ontologyv1.GetEntityTypeRequest{Id: "00000000-0000-0000-0000-000000000000"})
	if status.Code(err) != codes.NotFound {
		t.Errorf("get missing = %v, want NotFound", err)
	}

	// ValidateMetadata: valid + invalid
	ok, err := client.ValidateMetadata(ctx, &ontologyv1.ValidateMetadataRequest{
		EntityTypeId: id,
		Metadata:     mustStruct(t, map[string]any{"url": "https://x"}),
	})
	if err != nil || !ok.GetValid() {
		t.Errorf("valid metadata rejected: %v %v", ok.GetErrors(), err)
	}

	bad, err := client.ValidateMetadata(ctx, &ontologyv1.ValidateMetadataRequest{
		EntityTypeId: id,
		Metadata:     mustStruct(t, map[string]any{"other": 1}),
	})
	if err != nil || bad.GetValid() {
		t.Error("metadata missing required field accepted")
	}

	// Schema version
	v, err := client.GetSchemaVersion(ctx, &ontologyv1.GetSchemaVersionRequest{})
	if err != nil || v.GetVersion() == "" {
		t.Errorf("GetSchemaVersion = %q, %v", v.GetVersion(), err)
	}

	// Relations through gRPC
	other, err := client.CreateEntityType(ctx, &ontologyv1.CreateEntityTypeRequest{
		Name: "composed-skill",
		Kind: ontologyv1.EntityKind_ENTITY_KIND_SKILL,
	})
	if err != nil {
		t.Fatal(err)
	}
	rel, err := client.CreateRelation(ctx, &ontologyv1.CreateRelationRequest{
		FromEntityId: other.GetEntityType().GetId(),
		ToEntityId:   id,
		Type:         ontologyv1.RelationType_RELATION_TYPE_COMPOSED_OF,
	})
	if err != nil {
		t.Fatalf("CreateRelation: %v", err)
	}
	if rel.GetRelation().GetId() == "" {
		t.Error("relation id empty")
	}

	rels, err := client.ListRelationsByEntity(ctx, &ontologyv1.ListRelationsByEntityRequest{EntityId: id})
	if err != nil || len(rels.GetRelations()) != 1 {
		t.Errorf("ListRelationsByEntity = %d relations, err %v; want 1", len(rels.GetRelations()), err)
	}

	// Delete relation, then delete entity type.
	if _, err := client.DeleteRelation(ctx, &ontologyv1.DeleteRelationRequest{Id: rel.GetRelation().GetId()}); err != nil {
		t.Fatalf("DeleteRelation: %v", err)
	}
	if _, err := client.DeleteRelation(ctx, &ontologyv1.DeleteRelationRequest{Id: rel.GetRelation().GetId()}); status.Code(err) != codes.NotFound {
		t.Errorf("delete missing relation = %v, want NotFound", err)
	}
	left, _ := client.ListRelationsByEntity(ctx, &ontologyv1.ListRelationsByEntityRequest{EntityId: id})
	if len(left.GetRelations()) != 0 {
		t.Errorf("relations after delete = %d, want 0", len(left.GetRelations()))
	}

	graph, err := client.GetOntologyGraph(ctx, &ontologyv1.GetOntologyGraphRequest{})
	if err != nil {
		t.Fatalf("GetOntologyGraph: %v", err)
	}
	if len(graph.GetNodes()) < 2 || len(graph.GetEdges()) != 0 {
		t.Errorf("GetOntologyGraph nodes=%d edges=%d; want >=2 nodes before relation restored", len(graph.GetNodes()), len(graph.GetEdges()))
	}
	if _, err := client.DeleteEntityType(ctx, &ontologyv1.DeleteEntityTypeRequest{Id: id}); err != nil {
		t.Fatalf("DeleteEntityType: %v", err)
	}
	if _, err := client.GetEntityType(ctx, &ontologyv1.GetEntityTypeRequest{Id: id}); status.Code(err) != codes.NotFound {
		t.Errorf("get deleted = %v, want NotFound", err)
	}
}

func mustStruct(t *testing.T, m map[string]any) *structpb.Struct {
	t.Helper()
	s, err := structpb.NewStruct(m)
	if err != nil {
		t.Fatal(err)
	}
	return s
}
