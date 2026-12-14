package ontology

import "fmt"

// ValidateMetadata checks metadata against a minimal JSON-Schema subset:
// top-level "required" (list of property names) and per-property "type"
// (string | number | boolean | object | array). It returns a list of
// human-readable violations; empty means valid.
//
// The subset is intentionally small for Phase 1; ADR notes it can be
// replaced by a full JSON Schema library once artifact schemas need
// nesting or composition.
func ValidateMetadata(schema, metadata map[string]any) []string {
	var errs []string

	if required, ok := schema["required"].([]any); ok {
		for _, r := range required {
			name, ok := r.(string)
			if !ok {
				continue
			}
			if _, present := metadata[name]; !present {
				errs = append(errs, fmt.Sprintf("missing required property %q", name))
			}
		}
	}

	props, _ := schema["properties"].(map[string]any)
	for name, value := range metadata {
		propSchema, ok := props[name].(map[string]any)
		if !ok {
			continue // unknown properties are allowed
		}
		wantType, ok := propSchema["type"].(string)
		if !ok {
			continue
		}
		if !typeMatches(wantType, value) {
			errs = append(errs, fmt.Sprintf("property %q: expected %s, got %T", name, wantType, value))
		}
	}

	return errs
}

func typeMatches(wantType string, v any) bool {
	switch wantType {
	case "string":
		_, ok := v.(string)
		return ok
	case "number":
		switch v.(type) {
		case float64, float32, int, int32, int64:
			return true
		}
		return false
	case "boolean":
		_, ok := v.(bool)
		return ok
	case "object":
		_, ok := v.(map[string]any)
		return ok
	case "array":
		_, ok := v.([]any)
		return ok
	default:
		return true // unknown type constraint: skip
	}
}
