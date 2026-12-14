# Delta for Admin

## ADDED Requirements

### Requirement: Markdown source editing
Markdown atoms (`SKILL.md`, `RULE.mdc`, `PROMPT.md`) MUST be editable as a single source text — YAML frontmatter and body together, exactly as the exported file — by default. A rich-text mode MAY be offered as an alternative; switching modes MUST NOT lose frontmatter. The mode choice persists per operator.

#### Scenario: Default source mode
- GIVEN a skill with `front_matter` and `body`
- WHEN its detail page opens
- THEN the editor shows `---\n<frontmatter>\n---\n\n<body>` in one textarea

#### Scenario: Toggle keeps frontmatter
- WHEN the operator switches to rich text and back
- THEN the frontmatter block is unchanged

### Requirement: Typed forms for structured kinds
`tool` and `openspec_change` atoms MUST be edited through typed forms (backend, MCP source/tool/server; change id and doc refs) with Raw JSON as the escape hatch.

#### Scenario: MCP tool
- GIVEN a tool with `backend: mcp`
- WHEN its detail page opens
- THEN source, tool, and server config fields are shown populated

### Requirement: Set surface links to atoms
On a package detail page the resolved set (file tree) MUST be the primary surface and each file MUST link to the atom it was rendered from.

#### Scenario: Open atom from set
- WHEN the operator selects `skills/demo-skill/SKILL.md`
- THEN an "open atom" link targets `/artifacts/<skill id>`

### Requirement: Package lifecycle from Admin
Admin MUST let an operator create a draft artifact or package, pick approved atoms as pins, choose the export target and semver bump, archive approved artifacts behind a confirmation, and import an archive with a dry-run report before writing.

#### Scenario: Import with preview
- WHEN the operator picks a zip and clicks Preview
- THEN a report lists packages and items with actions and warnings
- AND nothing is written until Import is clicked

### Requirement: Packages page grouping
`/packages` MUST separate curated Sets (tagged `role.*` / `package.*`) from raw Imports and MUST offer export by ontology ref.

#### Scenario: Role export
- WHEN the operator enters `role.ai-sdlc` and exports
- THEN a marketplace zip named after the ref downloads
