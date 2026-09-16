# Design: Catalog Collections + Export

## Domain

Artifact types gain `rule`, `prompt`, `package`, `openspec_change` alongside existing `tool` / `skill` / `routine` / `reflex`.

Status machine adds:

- `draft → in_review | experimental | verified | rejected | deprecated`
- `in_review → approved | rejected`
- `approved → deprecated | archived`
- Legacy path kept: `experimental → verified → approved`

Postgres CHECK constraints already allow the new type/status values in the slim baseline migration.

## Content shapes (`internal/catalog`)

Typed parsers over `artifact.Content map[string]any`:

| Kind | Key fields |
| :--- | :--- |
| rule | body, always_apply, globs |
| skill | front_matter, body, scripts |
| prompt | body, variables, role |
| tool | backend, mcp_source, mcp_tool, input_schema |
| package | pins[{kind,id,version}], changelog |
| openspec_change | change_id, meta, artifacts[{role,artifact_id,version}] |

`CatalogKind` string is preserved on each shape for ontology/catalog tagging without changing seed-tools (`kind` stays `tool`).

## Resolve

`ResolvePackage(ctx, getter, pkg)` expands pins. Nested `openspec_change` pins flatten to role-tagged atoms. Eligibility: status `approved`, or `experimental` for tools only. `ArtifactGetter` is a narrow interface so unit tests use an in-memory map (no Docker/PG).

## Export

`Compat(target)` returns unsupported for anything other than `cursor`.

`RenderCursor(snapshot, pkgMeta)` produces:

- `.cursor/rules/<name>.mdc`
- `.cursor/skills/<name>/SKILL.md`
- `.cursor/mcp.json` (tools with `backend=mcp`)
- `.cursor/prompts/<name>.md`
- `openspec/changes/<change_id>/<role>.md` (role → filename)
- `harness.lock` JSON: `package@version`, digest, `target=cursor`

## Admin / CLI

Collection pages list via existing `useAesApi().artifacts({ type: 'ARTIFACT_TYPE_...' })`. Sidebar adds Rules, Skills, Prompts, Packages, OpenSpec; `/artifacts` remains the unified catalog.

CLI: `cmd/export-package` loads package by name from repository store, resolves, checks compat, renders, writes files under `-out`.
