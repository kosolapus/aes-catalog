package registry

import (
	"strings"
	"testing"
)

func TestIntegrationSkillBody(t *testing.T) {
	src := ToolSource{Name: "Jira", Slug: "jira"}
	body := integrationSkillBody(src, "jira-qa", "Attach QA evidence", []CachedTool{{
		Name: "jira_get_issue", NamespacedName: "jira__jira_get_issue", Description: "Get an issue.",
		InputSchema: map[string]any{"properties": map[string]any{"key": map[string]any{}, "expand": map[string]any{}}, "required": []any{"key"}},
	}})
	for _, want := range []string{"# jira-qa", "`jira_get_issue` — Get an issue.", "`expand`, `key`*", "environment.mcp: [jira]"} {
		if !strings.Contains(body, want) {
			t.Errorf("body lacks %q:\n%s", want, body)
		}
	}
}
