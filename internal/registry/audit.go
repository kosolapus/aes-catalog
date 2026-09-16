package registry

import (
	"context"

	"github.com/aes-platform/aes/internal/audit"
)

const auditActorSystem = "system"

// ToolAuditor records federated tool lifecycle transitions in audit_log.
type ToolAuditor struct {
	w *audit.Writer
}

// NewToolAuditor wires audit persistence; w may be nil (no-op).
func NewToolAuditor(w *audit.Writer) *ToolAuditor {
	return &ToolAuditor{w: w}
}

func (a *ToolAuditor) write(ctx context.Context, action, artifactID string, details map[string]any) {
	if a == nil || a.w == nil {
		return
	}
	_ = a.w.Write(ctx, auditActorSystem, action, artifactID, details)
}

func sourceDetails(src ToolSource) map[string]any {
	return map[string]any{
		"source_id":   src.ID,
		"source_name": src.Name,
		"kind":        kindToString(src.Kind),
	}
}

func toolDetails(src ToolSource, tool CachedTool, extra map[string]any) map[string]any {
	out := sourceDetails(src)
	out["tool_name"] = tool.Name
	out["namespaced_name"] = tool.NamespacedName
	for k, v := range extra {
		out[k] = v
	}
	return out
}

// ToolSourceRegistered logs creation of a federated provider.
func (a *ToolAuditor) ToolSourceRegistered(ctx context.Context, src ToolSource) {
	a.write(ctx, "tool_source.registered", "", sourceDetails(src))
}

// ToolSourceDeleted logs removal of a federated provider.
func (a *ToolAuditor) ToolSourceDeleted(ctx context.Context, src ToolSource, toolsRemoved int) {
	d := sourceDetails(src)
	d["tools_removed"] = toolsRemoved
	a.write(ctx, "tool_source.deleted", "", d)
}

// ToolSourceSynced logs a successful sync summary.
func (a *ToolAuditor) ToolSourceSynced(ctx context.Context, src ToolSource, total, added, removed int) {
	d := sourceDetails(src)
	d["tools_total"] = total
	d["tools_added"] = added
	d["tools_removed"] = removed
	a.write(ctx, "tool_source.synced", "", d)
}

// ToolRegistered logs a tool entering the registry cache.
func (a *ToolAuditor) ToolRegistered(ctx context.Context, src ToolSource, tool CachedTool) {
	a.write(ctx, "tool.registered", "", toolDetails(src, tool, nil))
}

// ToolRemoved logs a tool leaving the active registry cache.
func (a *ToolAuditor) ToolRemoved(ctx context.Context, src ToolSource, tool CachedTool, reason string) {
	a.write(ctx, "tool.removed", "", toolDetails(src, tool, map[string]any{"reason": reason}))
}

// ToolOntologyRegistered logs a new DSL_TOOL entity type for a federated tool.
func (a *ToolAuditor) ToolOntologyRegistered(ctx context.Context, src ToolSource, namespacedName string) {
	d := sourceDetails(src)
	d["namespaced_name"] = namespacedName
	a.write(ctx, "tool.ontology.registered", "", d)
}

// ToolOntologyRemoved logs removal of a federated DSL_TOOL entity type.
func (a *ToolAuditor) ToolOntologyRemoved(ctx context.Context, sourceID, namespacedName, reason string) {
	a.write(ctx, "tool.ontology.removed", "", map[string]any{
		"source_id":       sourceID,
		"namespaced_name": namespacedName,
		"reason":          reason,
	})
}

// ToolLegacyDeprecated logs deprecation of a legacy mirrored reflex artifact.
func (a *ToolAuditor) ToolLegacyDeprecated(ctx context.Context, sourceID, artifactID, toolName, reason string) {
	a.write(ctx, "tool.legacy_deprecated", artifactID, map[string]any{
		"source_id": sourceID,
		"tool_name": toolName,
		"reason":    reason,
	})
}

func diffCachedTools(before, after []CachedTool) (added, removed []CachedTool) {
	prev := map[string]CachedTool{}
	for _, t := range before {
		prev[t.NamespacedName] = t
	}
	next := map[string]CachedTool{}
	for _, t := range after {
		next[t.NamespacedName] = t
	}
	for name, t := range next {
		if _, ok := prev[name]; !ok {
			added = append(added, t)
		}
	}
	for name, t := range prev {
		if _, ok := next[name]; !ok {
			removed = append(removed, t)
		}
	}
	return added, removed
}
