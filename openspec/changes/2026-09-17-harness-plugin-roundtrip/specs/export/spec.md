# Delta for Export

## MODIFIED Requirements

### Requirement: Package export target model
The catalog MUST support resolving an approved Package into a snapshot and rendering it for an export target. `cursor-plugin` is the default target and follows the Cursor plugin standard; `cursor` renders the legacy workspace layout.

#### Scenario: Unsupported target
- GIVEN a package snapshot
- WHEN export is requested for a target other than `cursor-plugin` or `cursor`
- THEN Compat reports unsupported
- AND no files are invented

#### Scenario: Cursor plugin layout
- GIVEN a resolved snapshot with rules, skills, MCP tools, agent prompts, command prompts, and OpenSpec roles
- WHEN the bundle is rendered for `cursor-plugin`
- THEN it contains `.cursor-plugin/plugin.json`, `rules/*.mdc`, `skills/<name>/SKILL.md`, `agents/*.md`, `commands/*.md`, `mcp.json`, and `openspec/changes/<id>/*.md`
- AND `harness.lock` records package@version, digest, target, and for every atom its catalog `id`, kind, name, version, content hash, and rendered files

#### Scenario: Cursor workspace layout
- GIVEN the same snapshot
- WHEN the bundle is rendered for `cursor`
- THEN it contains `.cursor/rules/*.mdc`, `.cursor/skills/*/SKILL.md`, `.cursor/agents/*.md`, `.cursor/commands/*.md`, `.cursor/mcp.json`

### Requirement: Export CLI
Operators MUST be able to export a named package, or every approved package under an ontology ref, to a local directory via CLI.

#### Scenario: export-package by name
- GIVEN AES_PG_DSN points at a catalog with an approved package
- WHEN `go run ./cmd/export-package -name <pkg> -out ./out` runs
- THEN a `cursor-plugin` bundle is written under `./out`

#### Scenario: export-package by ref
- WHEN `go run ./cmd/export-package -ref role.ai-sdlc -out ./out` runs
- THEN `./out/<package>/.cursor-plugin/plugin.json` exists for every approved package tagged `role.ai-sdlc`
- AND `./out/.cursor-plugin/marketplace.json` lists them

## ADDED Requirements

### Requirement: Prompt delivery
A `prompt` atom MUST declare `delivery` = `agent` | `command` (default `command`). Agents render to `agents/<name>.md` with `name`, `description`, and harness frontmatter (e.g. `model`); commands render to `commands/<name>.md`.

#### Scenario: Agent prompt
- GIVEN a prompt with `delivery: agent` and `front_matter.model: inherit`
- WHEN rendered for `cursor-plugin`
- THEN `agents/<name>.md` starts with frontmatter containing `name`, `description`, `model: inherit`
- AND no `commands/<name>.md` is produced

### Requirement: Bundle validation
Every rendered bundle MUST pass plugin-template validation before it is served or written: relative safe paths only, manifest name matching the plugin grammar `^[a-z0-9]([a-z0-9.-]*[a-z0-9])?$`, required `description` on rules/skills/agents/commands, and every `${VAR}` in `mcp.json` declared in the manifest.

#### Scenario: Missing description
- GIVEN a skill whose frontmatter lacks `description`
- WHEN export runs
- THEN the request fails with 422 `application/problem+json` naming the file
- AND no partial bundle is returned

### Requirement: Export HTTP API
The repository MUST serve `GET /api/v1/artifacts/{id}/export?target=&format=json|zip` for a package and `GET /api/v1/export?ref=&target=&format=` for all approved packages under an ontology ref. Zip responses MUST carry `Content-Disposition: attachment; filename=…` (RFC 6266). Errors MUST be `application/problem+json` (RFC 9457).

#### Scenario: Marketplace zip by ref
- GIVEN four approved packages tagged `role.ai-sdlc`
- WHEN `GET /api/v1/export?ref=role.ai-sdlc&format=zip`
- THEN the zip contains `<name>/.cursor-plugin/plugin.json` for each and `.cursor-plugin/marketplace.json` listing them

#### Scenario: Unknown ref
- WHEN `GET /api/v1/export?ref=role.none`
- THEN 404 with `application/problem+json`
