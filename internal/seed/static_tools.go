// Package seed loads baseline platform data (static DSL tools, ontology types).
package seed

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"

	"github.com/aes-platform/aes/internal/ontology"
	"github.com/aes-platform/aes/internal/repository"
)

// StaticTool describes one baseline DSL primitive seeded into the ontology.
type StaticTool struct {
	Name        string
	Description string
	Schema      map[string]any
}

// BaselineStaticTools are the read-only primitives every deployment ships with
// (PLAN M1-5, E03-F04-T02). Gateway executes them via repository APPROVED
// skill artifacts and in-process builtin handlers (ADR-017).
var BaselineStaticTools = []StaticTool{
	{
		Name:        "fetch",
		Description: "Fetch remote content (read-only HTTP GET)",
		Schema: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"url": map[string]any{"type": "string"},
			},
			"required": []any{"url"},
		},
	},
	{
		Name:        "parse",
		Description: "Parse structured data from raw text",
		Schema: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"format": map[string]any{"type": "string", "enum": []any{"json", "xml", "csv"}},
				"body":   map[string]any{"type": "string"},
			},
		},
	},
	{
		Name:        "echo",
		Description: "Echo input arguments (diagnostics)",
		Schema: map[string]any{
			"type":                 "object",
			"additionalProperties": true,
		},
	},
	{
		Name:        "store",
		Description: "Persist a key/value record (sandbox mock only in validation)",
		Schema: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"key":   map[string]any{"type": "string"},
				"value": map[string]any{},
			},
		},
	},
	{
		Name:        "get_data",
		Description: "Retrieve a stored record by key",
		Schema: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"key": map[string]any{"type": "string"},
			},
			"required": []any{"key"},
		},
	},
}

const staticSeedProvenance = "static_seed_v2"

// StaticToolsReport counts idempotent seed outcomes (ADR-017).
type StaticToolsReport struct {
	Created   int
	Updated   int
	Unchanged int
}

// StaticTools seeds ontology DSL_TOOL types and APPROVED tool artifacts for
// baseline builtins. Idempotent per tool name.
func StaticTools(ctx context.Context, repo *repository.Store, ont *ontology.Store) (StaticToolsReport, error) {
	report := StaticToolsReport{}

	if ont != nil {
		if err := ensureDSLToolType(ctx, ont); err != nil {
			return report, err
		}
	}

	existingTypes := map[string]ontology.EntityType{}
	if ont != nil {
		types, err := ont.ListEntityTypes(ctx, ontology.KindDSLTool)
		if err != nil {
			return report, fmt.Errorf("list dsl_tool entity types: %w", err)
		}
		for _, et := range types {
			existingTypes[et.Name] = et
		}
	}

	for _, tool := range BaselineStaticTools {
		if ont != nil {
			schema := map[string]any{
				"type":        "object",
				"description": tool.Description,
			}
			if et, ok := existingTypes[tool.Name]; ok {
				if !schemaEqual(et.Schema, schema) {
					if _, err := ont.UpdateEntityTypeSchema(ctx, et.ID, schema); err != nil {
						return report, fmt.Errorf("update entity type %s: %w", tool.Name, err)
					}
				}
			} else {
				if _, err := ont.CreateEntityType(ctx, ontology.EntityType{
					Name:   tool.Name,
					Kind:   ontology.KindDSLTool,
					Schema: schema,
				}); err != nil {
					return report, fmt.Errorf("create entity type %s: %w", tool.Name, err)
				}
			}
		}

		if repo == nil {
			continue
		}

		desired := baselineArtifact(tool)
		_ = ontology.ApplyTagging(ctx, &desired, nil)
		before, beforeErr := repo.GetByName(ctx, tool.Name)
		stored, err := repo.Upsert(ctx, desired, repository.UpsertOptions{RefreshMetadata: true, Publish: true, Actor: "seed"})
		if err != nil {
			return report, fmt.Errorf("upsert baseline artifact %s: %w", tool.Name, err)
		}
		switch {
		case errors.Is(beforeErr, repository.ErrNotFound):
			report.Created++
		case artifactEqual(before, stored):
			report.Unchanged++
		default:
			report.Updated++
		}
	}
	return report, nil
}

func ensureDSLToolType(ctx context.Context, ont *ontology.Store) error {
	types, err := ont.ListEntityTypes(ctx, ontology.KindDSLTool)
	if err != nil {
		return fmt.Errorf("list dsl_tool types: %w", err)
	}
	for _, et := range types {
		if et.Name == "DSL_TOOL" {
			return nil
		}
	}
	_, err = ont.CreateEntityType(ctx, ontology.EntityType{
		Name: "DSL_TOOL",
		Kind: ontology.KindDSLTool,
		Schema: map[string]any{
			"type":        "object",
			"description": "Baseline static DSL tool type",
		},
	})
	if err != nil {
		return fmt.Errorf("create DSL_TOOL entity type: %w", err)
	}
	return nil
}

func baselineArtifact(tool StaticTool) repository.Artifact {
	refs := []string{"DSL_TOOL", "tool." + tool.Name, "domain.data"}
	switch tool.Name {
	case "store":
		refs = append(refs, "action.write", "risk.medium")
	default:
		refs = append(refs, "action.read", "risk.low")
	}
	return repository.Artifact{
		Name:             tool.Name,
		Description:      tool.Description,
		Type:             repository.TypeTool,
		Status:           repository.StatusPublished,
		Version:          "1.0.0",
		RiskLevel:        repository.RiskLow,
		OntologyRefs:     refs,
		ParametersSchema: tool.Schema,
		Content: map[string]any{
			"kind":         "dsl_tool",
			"catalog_kind": "baseline_dsl",
		},
		Provenance: repository.Provenance{CreatedBy: staticSeedProvenance},
	}
}

func schemaEqual(a, b map[string]any) bool {
	ja, _ := json.Marshal(a)
	jb, _ := json.Marshal(b)
	return string(ja) == string(jb)
}

func artifactEqual(a, b repository.Artifact) bool {
	return a.ID == b.ID &&
		a.Version == b.Version &&
		a.ContentHash == b.ContentHash &&
		a.Status == b.Status &&
		a.Description == b.Description &&
		reflect.DeepEqual(a.OntologyRefs, b.OntologyRefs)
}
