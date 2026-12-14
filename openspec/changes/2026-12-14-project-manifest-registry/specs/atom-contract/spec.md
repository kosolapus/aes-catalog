# Atom Contract

## ADDED Requirements

### Requirement: Contract fields
Every atom MAY declare in front matter (or the typed form for tools):
- `requires`: `mcp:<server>`, `env:<VAR>`, `<kind>:<name>`, `harness:<feature>`
- `provides`: `capability:<slug>` list
- `applies_when`: `stack` keywords and/or `globs`
- `conflicts_with`: `<kind>:<name>` or `capability:<slug>`
The contract MUST be part of the revision body, so changing it creates a revision.

#### Scenario: Skill needs MCP
- GIVEN skill `jira-triage` with `requires: [mcp:jira, env:JIRA_TOKEN]`
- WHEN a project without `mcp: jira` resolves it
- THEN check reports `deps.mcp` for `jira-triage`

### Requirement: Import infers contract
Import MUST pre-fill `requires` from `${VAR}` placeholders, `tools/env.example` entries and MCP server names referenced in the body, and MUST mark inferred entries so an operator can confirm them.

#### Scenario: Script tool env inferred
- GIVEN an imported script tool whose header lists `env: GITLAB_TOKEN`
- THEN its contract has `requires: [env:GITLAB_TOKEN]` marked `inferred`
