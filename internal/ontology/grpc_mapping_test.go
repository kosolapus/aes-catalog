package ontology

import (
	"errors"
	"testing"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	ontologyv1 "github.com/aes-platform/aes/gen/ontology/v1"
)

func TestKindProtoRoundTrip(t *testing.T) {
	for _, k := range []Kind{KindDSLTool, KindSkill, KindRoutine, KindReflex} {
		if got := kindFromProto(kindToProto(k)); got != k {
			t.Errorf("round trip %s -> %s", k, got)
		}
	}
	if kindFromProto(ontologyv1.EntityKind_ENTITY_KIND_UNSPECIFIED) != "" {
		t.Error("unspecified proto kind mapped to a value")
	}
	if kindToProto("bogus") != ontologyv1.EntityKind_ENTITY_KIND_UNSPECIFIED {
		t.Error("unknown kind mapped to a proto value")
	}
}

func TestRelationTypeProtoRoundTrip(t *testing.T) {
	for _, r := range []RelationType{RelationRequires, RelationComposedOf, RelationEvolvesTo} {
		if got := relTypeFromProto(relTypeToProto(r)); got != r {
			t.Errorf("round trip %s -> %s", r, got)
		}
	}
	if relTypeFromProto(ontologyv1.RelationType_RELATION_TYPE_UNSPECIFIED) != "" {
		t.Error("unspecified proto relation mapped to a value")
	}
	if relTypeToProto("bogus") != ontologyv1.RelationType_RELATION_TYPE_UNSPECIFIED {
		t.Error("unknown relation mapped to a proto value")
	}
}

func TestMapStoreErr(t *testing.T) {
	if mapStoreErr(nil) != nil {
		t.Error("nil error mapped to non-nil")
	}
	if status.Code(mapStoreErr(ErrNotFound)) != codes.NotFound {
		t.Error("ErrNotFound not mapped to NotFound")
	}
	if status.Code(mapStoreErr(errors.New("boom"))) != codes.Internal {
		t.Error("generic error not mapped to Internal")
	}
}

func TestEntityToProto(t *testing.T) {
	pb, err := entityToProto(EntityType{
		ID: "id-1", Name: "n", Kind: KindSkill,
		Schema: map[string]any{"type": "object"}, Version: "0.1.0",
	})
	if err != nil {
		t.Fatal(err)
	}
	if pb.GetId() != "id-1" || pb.GetKind() != ontologyv1.EntityKind_ENTITY_KIND_SKILL {
		t.Errorf("proto = %+v", pb)
	}
	if pb.GetSchema().AsMap()["type"] != "object" {
		t.Errorf("schema = %v", pb.GetSchema().AsMap())
	}
}
