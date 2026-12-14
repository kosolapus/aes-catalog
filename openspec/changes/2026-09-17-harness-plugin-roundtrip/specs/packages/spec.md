# Delta for Packages

## ADDED Requirements

### Requirement: Archive import
The repository MUST accept `POST /api/v1/import` with a zip archive (multipart field `file` or raw `application/zip`) in Cursor plugin, marketplace, workspace (`.cursor/**`), or agent-plugin layout. Each rule/skill/agent/command/MCP server becomes a catalog atom; each plugin becomes a draft `package` pinning those atoms. `dry_run=true` MUST return the same report without writing.

#### Scenario: Plugin archive
- GIVEN a zip with `.cursor-plugin/plugin.json`, `rules/style.mdc`, `skills/review/SKILL.md`, `agents/reviewer.md`
- WHEN imported
- THEN atoms `style` (rule), `review` (skill), `reviewer` (prompt, delivery agent) exist as drafts
- AND a draft package named from the manifest pins all three
- AND the report lists each item with `action: create`

#### Scenario: Dry run
- GIVEN the same archive
- WHEN imported with `dry_run=true`
- THEN the report is identical except `dry_run: true`
- AND no artifact is written

#### Scenario: Namespacing and tagging
- WHEN imported with `prefix=dsc-&refs=role.ai-sdlc,source.dsc`
- THEN every created artifact name starts with `dsc-`
- AND created packages carry both ontology refs

### Requirement: Idempotent re-import
Re-importing MUST NOT create versions for unchanged content. Changed content MUST bump the minor version, return the atom to `draft`, keep existing ontology refs and risk level, and refuse to change an atom's kind.

#### Scenario: Unchanged content
- GIVEN the archive was imported once
- WHEN it is imported again
- THEN every item reports `action: unchanged` with the existing version

#### Scenario: Edited skill
- GIVEN `skills/review/SKILL.md` body changed
- WHEN imported again
- THEN `review` reports `action: update`, version `0.1.0` → `0.2.0`
- AND its ontology refs are the union of existing and requested refs

### Requirement: Round-trip fidelity
Export → import → export MUST reproduce the same bundle bytes for every file except `harness.lock` metadata that legitimately differs (digest, IDs).

#### Scenario: Round-trip
- GIVEN an approved package exported as `cursor-plugin`
- WHEN the zip is imported into an empty catalog and the resulting package is approved and exported again
- THEN all rendered component files are byte-equal to the first export
