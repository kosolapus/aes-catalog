# Delta for Export

## MODIFIED Requirements

### Requirement: Package export target model
The catalog MUST support resolving an approved Package into a snapshot and rendering it for an export target. Cursor is the first implemented target.

#### Scenario: Unsupported target
- GIVEN a package snapshot
- WHEN export is requested for a non-Cursor target
- THEN Compat reports unsupported
- AND no files are invented

#### Scenario: Cursor export layout
- GIVEN a resolved snapshot with rules, skills, MCP tools, prompts, and OpenSpec roles
- WHEN RenderCursor runs
- THEN the bundle contains `.cursor/rules/*.mdc`, `.cursor/skills/*/SKILL.md`, `.cursor/mcp.json`, `.cursor/prompts/*.md`, and `openspec/changes/<id>/*.md`
- AND `harness.lock` records package@version, digest, and target=`cursor`

## ADDED Requirements

### Requirement: Export CLI
Operators MUST be able to export a named package to a local directory via CLI.

#### Scenario: export-package cursor
- GIVEN AES_PG_DSN points at a catalog with an approved package
- WHEN `go run ./cmd/export-package -name <pkg> -target cursor -out ./out` runs
- THEN files are written under `./out` matching RenderCursor output
