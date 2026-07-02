package ontology

import (
	"testing"
)

func TestEntityTypeValidation(t *testing.T) {
	tests := []struct {
		name    string
		et      EntityType
		wantErr bool
	}{
		{
			name: "valid skill",
			et:   EntityType{Name: "skill-base", Kind: KindSkill, Schema: map[string]any{"type": "object"}},
		},
		{
			name:    "empty name",
			et:      EntityType{Name: "", Kind: KindSkill},
			wantErr: true,
		},
		{
			name:    "invalid kind",
			et:      EntityType{Name: "x", Kind: Kind("bogus")},
			wantErr: true,
		},
		{
			name: "all kinds valid",
			et:   EntityType{Name: "tool", Kind: KindDSLTool},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.et.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("Validate() = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestKindEnumComplete(t *testing.T) {
	want := []Kind{KindDSLTool, KindSkill, KindRoutine, KindReflex}
	for _, k := range want {
		if !k.Valid() {
			t.Errorf("kind %q reported invalid", k)
		}
	}
	if Kind("other").Valid() {
		t.Error("unknown kind reported valid")
	}
}

func TestRelationValidation(t *testing.T) {
	valid := Relation{FromEntityID: "a", ToEntityID: "b", Type: RelationRequires}
	if err := valid.Validate(); err != nil {
		t.Errorf("valid relation rejected: %v", err)
	}

	self := Relation{FromEntityID: "a", ToEntityID: "a", Type: RelationRequires}
	if err := self.Validate(); err == nil {
		t.Error("self-relation accepted")
	}

	badType := Relation{FromEntityID: "a", ToEntityID: "b", Type: RelationType("bogus")}
	if err := badType.Validate(); err == nil {
		t.Error("invalid relation type accepted")
	}

	empty := Relation{FromEntityID: "", ToEntityID: "b", Type: RelationRequires}
	if err := empty.Validate(); err == nil {
		t.Error("empty from id accepted")
	}
}

func TestRelationTypesComplete(t *testing.T) {
	for _, rt := range []RelationType{RelationRequires, RelationComposedOf, RelationEvolvesTo} {
		if !rt.Valid() {
			t.Errorf("relation type %q reported invalid", rt)
		}
	}
}
