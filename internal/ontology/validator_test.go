package ontology

import "testing"

func schemaFixture() map[string]any {
	return map[string]any{
		"type":     "object",
		"required": []any{"url", "method"},
		"properties": map[string]any{
			"url":     map[string]any{"type": "string"},
			"method":  map[string]any{"type": "string"},
			"retries": map[string]any{"type": "number"},
			"debug":   map[string]any{"type": "boolean"},
		},
	}
}

func TestValidateValidMetadata(t *testing.T) {
	errs := ValidateMetadata(schemaFixture(), map[string]any{
		"url":    "https://example.com",
		"method": "GET",
	})
	if len(errs) != 0 {
		t.Errorf("valid metadata rejected: %v", errs)
	}
}

func TestValidateMissingRequired(t *testing.T) {
	errs := ValidateMetadata(schemaFixture(), map[string]any{"url": "https://example.com"})
	if len(errs) == 0 {
		t.Error("missing required field accepted")
	}
}

func TestValidateWrongType(t *testing.T) {
	errs := ValidateMetadata(schemaFixture(), map[string]any{
		"url":     "https://example.com",
		"method":  "GET",
		"retries": "three", // must be number
	})
	if len(errs) == 0 {
		t.Error("wrong type accepted")
	}
}

func TestValidateAllPrimitiveTypes(t *testing.T) {
	errs := ValidateMetadata(schemaFixture(), map[string]any{
		"url":     "https://example.com",
		"method":  "POST",
		"retries": 3.0,
		"debug":   true,
	})
	if len(errs) != 0 {
		t.Errorf("all-valid metadata rejected: %v", errs)
	}
}

func TestValidateEmptySchemaAcceptsAnything(t *testing.T) {
	errs := ValidateMetadata(map[string]any{}, map[string]any{"whatever": 1})
	if len(errs) != 0 {
		t.Errorf("empty schema rejected metadata: %v", errs)
	}
}

func TestTypeMatchesAllBranches(t *testing.T) {
	cases := []struct {
		wantType string
		value    any
		match    bool
	}{
		{"string", "s", true},
		{"string", 1, false},
		{"number", 1, true},
		{"number", int64(1), true},
		{"number", float32(1), true},
		{"number", "1", false},
		{"boolean", true, true},
		{"boolean", "true", false},
		{"object", map[string]any{}, true},
		{"object", []any{}, false},
		{"array", []any{}, true},
		{"array", map[string]any{}, false},
		{"unknown-type", 42, true}, // unknown constraint: skipped
	}
	for _, c := range cases {
		if got := typeMatches(c.wantType, c.value); got != c.match {
			t.Errorf("typeMatches(%s, %T) = %v, want %v", c.wantType, c.value, got, c.match)
		}
	}
}
