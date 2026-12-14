package registry

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"sort"
	"strings"
	"time"

	"github.com/aes-platform/aes/internal/ontology"
	"github.com/aes-platform/aes/internal/repository"
)

const federationSyncProvenance = "federation_sync"

// MirrorReport captures ontology and repository mirror operations during sync.
type MirrorReport struct {
	OntologyRegistered  []string
	OntologyRemoved     []string
	ArtifactsUpserted   []string
	ArtifactsDeprecated []string
	LegacyDeprecated    []LegacyDeprecation
}

// LegacyDeprecation is one legacy reflex row marked deprecated.
type LegacyDeprecation struct {
	ArtifactID string
	ToolName   string
}

// CatalogMirror mirrors federated tool metadata into ontology (schema registry)
// and repository (unified catalog APPROVED rows). Live call routing stays in
// the registry cache + gateway federation layer (ADR-017 §7).
type CatalogMirror struct {
	db   *sql.DB
	repo *repository.Store
	ont  *ontology.Store
	pub  EventPublisher
}

// NewCatalogMirror wires ontology/repository stores backed by the platform DB.
func NewCatalogMirror(db *sql.DB, repo *repository.Store, ont *ontology.Store, pub EventPublisher) *CatalogMirror {
	return &CatalogMirror{db: db, repo: repo, ont: ont, pub: pub}
}

// SyncTools upserts ontology DSL_TOOL entity types and APPROVED repository
// reflex catalog rows for synced federated tools (ADR-019).
func (m *CatalogMirror) SyncTools(ctx context.Context, source ToolSource, tools []CachedTool) (MirrorReport, error) {
	report := MirrorReport{}
	if m == nil {
		return report, nil
	}

	active := map[string]bool{}
	for _, tool := range tools {
		active[tool.NamespacedName] = true
	}

	if m.ont != nil {
		existingTypes := map[string]ontology.EntityType{}
		types, err := m.ont.ListEntityTypes(ctx, ontology.KindDSLTool)
		if err != nil {
			return report, fmt.Errorf("list dsl_tool types: %w", err)
		}
		for _, et := range types {
			existingTypes[et.Name] = et
		}

		for _, tool := range tools {
			if _, ok := existingTypes[tool.NamespacedName]; ok {
				continue
			}
			etSchema := tool.InputSchema
			if etSchema == nil {
				etSchema = map[string]any{"type": "object"}
			}
			if _, err := m.ont.CreateEntityType(ctx, ontology.EntityType{
				Name: tool.NamespacedName,
				Kind: ontology.KindDSLTool,
				Schema: map[string]any{
					"type":        etSchema["type"],
					"description": tool.Description,
				},
			}); err != nil {
				return report, fmt.Errorf("create entity type %s: %w", tool.NamespacedName, err)
			}
			report.OntologyRegistered = append(report.OntologyRegistered, tool.NamespacedName)
		}

		prefix := source.NamespaceKey() + "__"
		for name, et := range existingTypes {
			if strings.HasPrefix(name, prefix) && !active[name] {
				if err := m.ont.DeleteEntityType(ctx, et.ID); err != nil {
					return report, fmt.Errorf("delete stale entity type %s: %w", name, err)
				}
				report.OntologyRemoved = append(report.OntologyRemoved, name)
			}
		}
	}

	if m.repo != nil {
		for _, tool := range tools {
			if err := m.upsertFederatedTool(ctx, source.ID, tool); err != nil {
				return report, fmt.Errorf("upsert federated artifact %s: %w", tool.NamespacedName, err)
			}
			report.ArtifactsUpserted = append(report.ArtifactsUpserted, tool.NamespacedName)
		}
	}

	deprecated, err := m.deprecateStaleFederatedArtifacts(ctx, source.ID, active)
	if err != nil {
		return report, err
	}
	report.ArtifactsDeprecated = deprecated

	legacy, err := m.deprecateLegacyReflexArtifacts(ctx, source.ID, active)
	if err != nil {
		return report, err
	}
	report.LegacyDeprecated = legacy
	return report, nil
}

// RemoveSource removes ontology types and deprecates mirrored repository rows.
func (m *CatalogMirror) RemoveSource(ctx context.Context, sourceID string) (MirrorReport, error) {
	report := MirrorReport{}
	if m == nil {
		return report, nil
	}
	if m.ont != nil {
		prefix := namespacePrefix(ctx, m.db, sourceID)
		types, err := m.ont.ListEntityTypes(ctx, ontology.KindDSLTool)
		if err != nil {
			return report, fmt.Errorf("list dsl_tool types: %w", err)
		}
		for _, et := range types {
			if strings.HasPrefix(et.Name, prefix) {
				if err := m.ont.DeleteEntityType(ctx, et.ID); err != nil {
					return report, fmt.Errorf("delete entity type %s: %w", et.Name, err)
				}
				report.OntologyRemoved = append(report.OntologyRemoved, et.Name)
			}
		}
	}
	deprecated, err := m.deprecateStaleFederatedArtifacts(ctx, sourceID, map[string]bool{})
	if err != nil {
		return report, err
	}
	report.ArtifactsDeprecated = deprecated

	legacy, err := m.deprecateLegacyReflexArtifacts(ctx, sourceID, map[string]bool{})
	if err != nil {
		return report, err
	}
	report.LegacyDeprecated = legacy
	return report, nil
}

func federatedArtifact(sourceID string, tool CachedTool) repository.Artifact {
	schema := tool.InputSchema
	if schema == nil {
		schema = map[string]any{"type": "object"}
	}
	return repository.Artifact{
		Name:             tool.NamespacedName,
		Description:      tool.Description,
		Type:             repository.TypeTool,
		Status:           repository.StatusPublished,
		Version:          "1.0.0",
		RiskLevel:        repository.RiskLow,
		OntologyRefs:     []string{"DSL_TOOL", tool.NamespacedName, "domain.data", "action.read", "risk.low"},
		ParametersSchema: schema,
		Content: map[string]any{
			"kind":         "federated_tool",
			"catalog_kind": "federated_tool",
			"source_id":    sourceID,
			"tool_name":    tool.Name,
			"federated":    true,
		},
		Provenance: repository.Provenance{CreatedBy: federationSyncProvenance},
	}
}

// upsertFederatedTool inserts new mirrored tools or merges upstream schema changes
// into existing rows without resetting operator edits (status, ontology_refs, description).
func (m *CatalogMirror) upsertFederatedTool(ctx context.Context, sourceID string, tool CachedTool) error {
	incoming := federatedArtifact(sourceID, tool)
	beforeRefs := append([]string{}, incoming.OntologyRefs...)
	_ = ontology.ApplyTagging(ctx, &incoming, nil)
	enriched := !ontologyRefsEqual(beforeRefs, incoming.OntologyRefs)

	existing, err := m.repo.GetByName(ctx, incoming.Name)
	if err != nil {
		if !errors.Is(err, repository.ErrNotFound) {
			return err
		}
		stored, err := m.repo.Upsert(ctx, incoming)
		if err != nil {
			return err
		}
		if enriched {
			logFederatedOntologyEnrichment(ctx, sourceID, tool.NamespacedName, beforeRefs, stored.OntologyRefs)
		}
		return nil
	}
	merged := MergeFederatedTool(existing, incoming)
	if len(existing.OntologyRefs) > 0 {
		merged.OntologyRefs = append([]string{}, existing.OntologyRefs...)
	} else {
		merged.OntologyRefs = incoming.OntologyRefs
	}
	// Upstream schema changes of a published mirror stay published: the
	// source is the truth for its tools, the operator only decides status.
	stored, err := m.repo.Upsert(ctx, merged, repository.UpsertOptions{
		Publish: existing.Status == repository.StatusPublished,
		Actor:   "federation:" + sourceID,
	})
	if err != nil {
		return err
	}
	if enriched {
		logFederatedOntologyEnrichment(ctx, sourceID, tool.NamespacedName, beforeRefs, stored.OntologyRefs)
	}
	return nil
}

func logFederatedOntologyEnrichment(ctx context.Context, sourceID, namespaced string, before, after []string) {
	slog.InfoContext(ctx, "federated tool ontology enriched on import",
		"source_id", sourceID,
		"namespaced_name", namespaced,
		"ontology_refs_before", before,
		"ontology_refs_after", after,
		"enrichment", "heuristic_tagging",
	)
}

func ontologyRefsEqual(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// MergeFederatedTool applies upstream MCP metadata while preserving operator-facing fields.
func MergeFederatedTool(existing, incoming repository.Artifact) repository.Artifact {
	out := existing
	out.Type = incoming.Type
	out.ParametersSchema = incoming.ParametersSchema

	content := cloneJSONMap(existing.Content)
	if content == nil {
		content = map[string]any{}
	}
	for k, v := range incoming.Content {
		switch k {
		case "kind", "catalog_kind", "source_id", "tool_name", "federated":
			content[k] = v
		}
	}
	content["upstream"] = map[string]any{
		"description":       incoming.Description,
		"parameters_schema": incoming.ParametersSchema,
		"synced_at":         time.Now().UTC().Format(time.RFC3339),
	}
	out.Content = content
	out.ContentHash = ""
	return out
}

func cloneJSONMap(in map[string]any) map[string]any {
	if in == nil {
		return nil
	}
	b, err := json.Marshal(in)
	if err != nil {
		out := map[string]any{}
		for k, v := range in {
			out[k] = v
		}
		return out
	}
	var out map[string]any
	if err := json.Unmarshal(b, &out); err != nil {
		return map[string]any{}
	}
	return out
}

func (m *CatalogMirror) deprecateStaleFederatedArtifacts(ctx context.Context, sourceID string, active map[string]bool) ([]string, error) {
	if m == nil || m.repo == nil {
		return nil, nil
	}
	rows, err := m.db.QueryContext(ctx, `
		SELECT id, name FROM artifacts
		WHERE content->>'kind' = 'federated_tool'
		  AND content->>'source_id' = $1
		  AND status <> 'deprecated'`, sourceID)
	if err != nil {
		return nil, fmt.Errorf("list federated artifacts: %w", err)
	}
	defer func() { _ = rows.Close() }()

	var out []string
	for rows.Next() {
		var id, name string
		if err := rows.Scan(&id, &name); err != nil {
			return nil, err
		}
		if active[name] {
			continue
		}
		if err := m.repo.UpdateStatus(ctx, id, repository.StatusDeprecated); err != nil {
			return nil, fmt.Errorf("deprecate federated %s: %w", name, err)
		}
		if err := PublishArtifactDeprecated(ctx, m.pub, id, "federated tool removed from source sync"); err != nil {
			return nil, fmt.Errorf("publish deprecated %s: %w", id, err)
		}
		out = append(out, name)
	}
	return out, rows.Err()
}

func (m *CatalogMirror) deprecateLegacyReflexArtifacts(ctx context.Context, sourceID string, active map[string]bool) ([]LegacyDeprecation, error) {
	if m == nil || m.repo == nil {
		return nil, nil
	}
	rows, err := m.db.QueryContext(ctx, `
		SELECT id, name FROM artifacts
		WHERE content->>'federated' = 'true'
		  AND content->>'kind' IS DISTINCT FROM 'federated_tool'
		  AND content->>'source_id' = $1
		  AND status <> 'deprecated'`, sourceID)
	if err != nil {
		return nil, fmt.Errorf("list legacy federated artifacts: %w", err)
	}
	defer func() { _ = rows.Close() }()

	var out []LegacyDeprecation
	for rows.Next() {
		var id, name string
		if err := rows.Scan(&id, &name); err != nil {
			return nil, err
		}
		if active[name] {
			continue
		}
		if err := m.repo.UpdateStatus(ctx, id, repository.StatusDeprecated); err != nil {
			return nil, fmt.Errorf("deprecate legacy %s: %w", name, err)
		}
		if err := PublishArtifactDeprecated(ctx, m.pub, id, "legacy federated reflex row superseded"); err != nil {
			return nil, fmt.Errorf("publish deprecated %s: %w", id, err)
		}
		out = append(out, LegacyDeprecation{ArtifactID: id, ToolName: name})
	}
	return out, rows.Err()
}

// ReconcileAllLegacy deprecates legacy federated reflex rows across all sources.
func (m *CatalogMirror) ReconcileAllLegacy(ctx context.Context) (int, error) {
	if m == nil || m.db == nil {
		return 0, nil
	}
	rows, err := m.db.QueryContext(ctx, `SELECT id::text FROM tool_sources`)
	if err != nil {
		return 0, fmt.Errorf("list tool sources: %w", err)
	}
	defer func() { _ = rows.Close() }()
	total := 0
	for rows.Next() {
		var sourceID string
		if err := rows.Scan(&sourceID); err != nil {
			return total, err
		}
		legacy, err := m.deprecateLegacyReflexArtifacts(ctx, sourceID, map[string]bool{})
		if err != nil {
			return total, err
		}
		total += len(legacy)
	}
	return total, rows.Err()
}

// IntegrationSkillResult is the outcome of operator skill generation.
type IntegrationSkillResult struct {
	ArtifactID   string
	ArtifactName string
}

// CreateIntegrationSkill builds a skill artifact that delegates to federated tools.
func (m *CatalogMirror) CreateIntegrationSkill(ctx context.Context, source ToolSource, skillName, description string, domainRefs, toolNames []string, tools []CachedTool) (IntegrationSkillResult, error) {
	var out IntegrationSkillResult
	if m == nil || m.repo == nil {
		return out, fmt.Errorf("catalog mirror repository not configured")
	}
	if skillName == "" {
		skillName = source.Name + "-integration"
	}
	selected := tools
	if len(toolNames) > 0 {
		want := map[string]bool{}
		for _, n := range toolNames {
			want[n] = true
		}
		filtered := make([]CachedTool, 0, len(toolNames))
		for _, t := range tools {
			if want[t.Name] || want[t.NamespacedName] {
				filtered = append(filtered, t)
			}
		}
		selected = filtered
	}
	if len(selected) == 0 {
		return out, fmt.Errorf("no federated tools selected for integration skill")
	}
	steps := make([]any, len(selected))
	for i, t := range selected {
		steps[i] = map[string]any{"tool": t.NamespacedName}
	}
	if description == "" {
		description = "Integration skill for MCP source " + source.Name
	}
	refs := append([]string{"Skill"}, domainRefs...)
	for _, t := range selected {
		refs = append(refs, t.NamespacedName)
	}
	content := map[string]any{
		"steps":                 steps,
		"catalog_kind":          "skill",
		"integration_source_id": source.ID,
		// The body is what a project receives as SKILL.md; the contract
		// makes `aes check` ask the project for the MCP server.
		"front_matter": map[string]any{"name": skillName, "description": description},
		"body":         integrationSkillBody(source, skillName, description, selected),
		"contract": map[string]any{
			"requires": []any{"mcp:" + source.NamespaceKey()},
			"provides": []any{"capability:" + source.NamespaceKey() + "-integration"},
		},
	}
	art := repository.Artifact{
		Name:             skillName,
		Description:      description,
		Type:             repository.TypeSkill,
		Status:           repository.StatusPublished,
		Version:          "1.0.0",
		RiskLevel:        repository.RiskLow,
		OntologyRefs:     refs,
		ParametersSchema: map[string]any{"type": "object"},
		Content:          content,
		ContentHash:      repository.ContentHash(content),
		Provenance: repository.Provenance{
			CreatedBy: federationSyncProvenance,
		},
	}
	saved, err := m.repo.Upsert(ctx, art, repository.UpsertOptions{RefreshMetadata: true, Publish: true})
	if err != nil {
		return out, fmt.Errorf("upsert integration skill: %w", err)
	}
	if m.ont != nil {
		et, err := m.ont.GetEntityTypeByName(ctx, skillName)
		if err != nil {
			et, err = m.ont.CreateEntityType(ctx, ontology.EntityType{
				Name:   skillName,
				Kind:   ontology.KindSkill,
				Schema: map[string]any{"type": "object", "description": description},
			})
		}
		if err == nil {
			for _, t := range selected {
				toolET, err := m.ont.GetEntityTypeByName(ctx, t.NamespacedName)
				if err != nil {
					continue
				}
				_, _ = m.ont.CreateRelation(ctx, ontology.Relation{
					FromEntityID: et.ID,
					ToEntityID:   toolET.ID,
					Type:         ontology.RelationComposedOf,
				})
			}
		}
	}
	if err := PublishArtifactPublished(ctx, m.pub, saved.ID); err != nil {
		return out, fmt.Errorf("publish integration skill: %w", err)
	}
	out.ArtifactID = saved.ID
	out.ArtifactName = saved.Name
	return out, nil
}

func (a *ToolAuditor) recordMirrorReport(ctx context.Context, src ToolSource, report MirrorReport, ontologyRemoveReason, legacyReason string) {
	for _, name := range report.OntologyRegistered {
		a.ToolOntologyRegistered(ctx, src, name)
	}
	for _, name := range report.OntologyRemoved {
		a.ToolOntologyRemoved(ctx, src.ID, name, ontologyRemoveReason)
	}
	for _, name := range report.ArtifactsUpserted {
		a.write(ctx, "federation.artifact.upserted", "", map[string]any{
			"source_id": src.ID, "namespaced_name": name,
		})
	}
	for _, name := range report.ArtifactsDeprecated {
		a.write(ctx, "federation.artifact.deprecated", "", map[string]any{
			"source_id": src.ID, "namespaced_name": name,
		})
	}
	for _, dep := range report.LegacyDeprecated {
		a.ToolLegacyDeprecated(ctx, src.ID, dep.ArtifactID, dep.ToolName, legacyReason)
	}
}

func namespacePrefix(ctx context.Context, db *sql.DB, sourceID string) string {
	var slug sql.NullString
	_ = db.QueryRowContext(ctx, `SELECT slug FROM tool_sources WHERE id::text = $1`, sourceID).Scan(&slug)
	if slug.Valid && slug.String != "" {
		return slug.String + "__"
	}
	return sourceID + "__"
}

// integrationSkillBody renders the instructions an agent reads: which
// federated tools to call, under which names, with which arguments.
func integrationSkillBody(source ToolSource, skillName, description string, tools []CachedTool) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# %s\n\n%s\n\n", skillName, description)
	fmt.Fprintf(&b, "Навык работает через MCP-сервер **%s**: проект подключает его сам (`environment.mcp: [%s]` в `.aes/project.yaml`), `aes check` проверяет это.\n\n", source.Name, source.NamespaceKey())
	b.WriteString("## Инструменты\n\n")
	for _, t := range tools {
		fmt.Fprintf(&b, "- `%s`", t.Name)
		if t.Description != "" {
			fmt.Fprintf(&b, " — %s", t.Description)
		}
		if args := toolArgs(t.InputSchema); args != "" {
			fmt.Fprintf(&b, " Аргументы: %s.", args)
		}
		b.WriteString("\n")
	}
	b.WriteString("\n## Порядок\n\n1. Получи данные задачи, прежде чем что-то менять.\n2. Изменения (комментарии, переходы статуса) делай только по явной просьбе пользователя.\n3. В ответе укажи, какие инструменты вызваны и с каким результатом.\n")
	return b.String()
}

func toolArgs(schema map[string]any) string {
	props, _ := schema["properties"].(map[string]any)
	if len(props) == 0 {
		return ""
	}
	required := map[string]bool{}
	if req, ok := schema["required"].([]any); ok {
		for _, r := range req {
			if s, ok := r.(string); ok {
				required[s] = true
			}
		}
	}
	names := make([]string, 0, len(props))
	for n := range props {
		names = append(names, n)
	}
	sort.Strings(names)
	for i, n := range names {
		if required[n] {
			names[i] = "`" + n + "`*"
		} else {
			names[i] = "`" + n + "`"
		}
	}
	return strings.Join(names, ", ")
}
