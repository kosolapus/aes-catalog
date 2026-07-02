package interceptor

import (
	"context"
	"fmt"

	eventsv1 "github.com/aes-platform/aes/gen/events/v1"
	"github.com/aes-platform/aes/internal/ontology"
)

// OntologyValidator validates synthesized candidates against the entity
// type schemas registered in the ontology (TRS §4.3). It resolves the
// entity type by the candidate's kind (skill/routine/reflex) and checks
// the candidate metadata against its JSON schema.
type OntologyValidator struct {
	store *ontology.Store
}

// NewOntologyValidator wraps the ontology store.
func NewOntologyValidator(store *ontology.Store) *OntologyValidator {
	return &OntologyValidator{store: store}
}

func candidateKind(t eventsv1.ArtifactType) ontology.Kind {
	switch t {
	case eventsv1.ArtifactType_ARTIFACT_TYPE_SKILL:
		return ontology.KindSkill
	case eventsv1.ArtifactType_ARTIFACT_TYPE_ROUTINE:
		return ontology.KindRoutine
	case eventsv1.ArtifactType_ARTIFACT_TYPE_REFLEX:
		return ontology.KindReflex
	default:
		return ""
	}
}

// ValidateCandidate implements MetadataValidator. A kind with no
// registered entity type passes: schemas are opt-in per kind.
func (v *OntologyValidator) ValidateCandidate(ctx context.Context, c *eventsv1.ArtifactCandidate) ([]string, error) {
	kind := candidateKind(c.GetType())
	if kind == "" {
		return []string{fmt.Sprintf("unknown artifact type %s", c.GetType())}, nil
	}
	types, err := v.store.ListEntityTypes(ctx, kind)
	if err != nil {
		return nil, fmt.Errorf("list entity types: %w", err)
	}
	if len(types) == 0 || len(types[0].Schema) == 0 {
		return nil, nil
	}

	metadata := map[string]any{
		"name":        c.GetName(),
		"description": c.GetDescription(),
	}
	if content := c.GetContent(); content != nil {
		for k, val := range content.AsMap() {
			metadata[k] = val
		}
	}
	return ontology.ValidateMetadata(types[0].Schema, metadata), nil
}
