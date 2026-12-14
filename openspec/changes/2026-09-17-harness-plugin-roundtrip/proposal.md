# Proposal: Harness Plugin Round-trip

## Why

The first Cursor export shipped a thin package: pins JSON plus a `.cursor/**`
tree an operator could not install as a unit, could not import back, and could
not edit as the files it produced. The live AI SDLC set on `dsc-api` therefore
stayed outside AES. The catalog is only useful when a set can leave AES as an
installable bundle in the harness's own format, be edited in that same format,
and come back without loss.

## What Changes

- Export follows the **Cursor plugin standard**: `.cursor-plugin/plugin.json`,
  `rules/`, `skills/*/SKILL.md`, `agents/*.md`, `commands/*.md`, `mcp.json`;
  the legacy `.cursor/**` workspace layout stays as target `cursor`.
  Prompts carry a `delivery` (`agent` | `command`) that decides the directory.
- Bundles are validated against the plugin-template rules (safe relative paths,
  name format, required frontmatter, declared `${VAR}` variables) before they
  leave the server.
- **Export by ontology ref** (`GET /api/v1/export?ref=role.ai-sdlc`) produces a
  marketplace zip with one plugin per approved package.
- **Import** (`POST /api/v1/import`) accepts plugin, marketplace, or workspace
  archives; each component becomes an atom, each plugin a draft package.
  Re-imports are idempotent (unchanged content → no new version) and preserve
  operator tagging. `dry_run` previews the report.
- Repository upsert gains semver `bump` and `ifMatch` optimistic concurrency;
  errors are RFC 9457 `application/problem+json`.
- Admin: markdown atoms are edited as **source** (frontmatter + body as one
  text) by default with a rich-text alternative; `tool` and `openspec_change`
  get typed forms; packages page separates curated Sets from raw Imports and
  offers create / import / export-by-ref; set files link back to their atom.
- `seed-sdlc-role.py --check` reports drift between the live DSC files and
  the catalog set.

## Capabilities

| Capability | Intent |
| :--- | :--- |
| `export` | Plugin-standard bundle, validation, export by ref |
| `packages` | Archive import, idempotent re-import |
| `catalog` | Versioning (`bump`), optimistic concurrency, problem+json |
| `admin` | Source editing, typed forms, sets vs imports, import upload |

## Out of Scope

- Nested package pins (packages composed of packages)
- Non-Cursor targets beyond `compat: unsupported`
- Hooks (`hooks/hooks.json`) as a catalog kind — imported archives report them
  as warnings
- Live MCP gateway delivery
