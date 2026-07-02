// Package ontology implements the Ontology & Schema Registry domain (E01):
// entity types (DSLTool, Skill, Routine, Reflex), relations between them
// and metadata validation against JSON-Schema-like definitions.
package ontology

import (
	"errors"
	"fmt"
	"time"
)

// Kind classifies an entity type per TRS §4.1.
type Kind string

const (
	KindDSLTool Kind = "dsl_tool"
	KindSkill   Kind = "skill"
	KindRoutine Kind = "routine"
	KindReflex  Kind = "reflex"
)

// Valid reports whether the kind is one of the defined values.
func (k Kind) Valid() bool {
	switch k {
	case KindDSLTool, KindSkill, KindRoutine, KindReflex:
		return true
	}
	return false
}

// EntityType is a registered type of executable entity.
type EntityType struct {
	ID        string
	Name      string
	Kind      Kind
	Schema    map[string]any
	Version   string
	CreatedAt time.Time
	UpdatedAt time.Time
}

// Validate checks invariants before persistence.
func (e EntityType) Validate() error {
	if e.Name == "" {
		return errors.New("entity type name is required")
	}
	if !e.Kind.Valid() {
		return fmt.Errorf("invalid entity kind %q", e.Kind)
	}
	return nil
}

// RelationType classifies a relation per TRS §4.1.
type RelationType string

const (
	RelationRequires   RelationType = "requires"
	RelationComposedOf RelationType = "composed_of"
	RelationEvolvesTo  RelationType = "evolves_to"
)

// Valid reports whether the relation type is defined.
func (r RelationType) Valid() bool {
	switch r {
	case RelationRequires, RelationComposedOf, RelationEvolvesTo:
		return true
	}
	return false
}

// Relation connects two entity types.
type Relation struct {
	ID           string
	FromEntityID string
	ToEntityID   string
	Type         RelationType
}

// Validate checks invariants before persistence.
func (r Relation) Validate() error {
	if r.FromEntityID == "" || r.ToEntityID == "" {
		return errors.New("relation endpoints are required")
	}
	if r.FromEntityID == r.ToEntityID {
		return errors.New("self-relations are not allowed")
	}
	if !r.Type.Valid() {
		return fmt.Errorf("invalid relation type %q", r.Type)
	}
	return nil
}
