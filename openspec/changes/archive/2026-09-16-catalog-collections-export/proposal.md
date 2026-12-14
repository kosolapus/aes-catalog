# Proposal: Catalog Collections + Export

## Why

Slice A leaves a slim Postgres catalog with write APIs, but operators still lack first-class collections (`rule`, `prompt`, `package`, `openspec_change`), reviewable OpenSpec artifact sets, package resolution, and a Cursor-compatible export path. Without these, the catalog cannot assemble and deliver agent harnesses.

## What Changes

- Extend artifact types/statuses for collections and review/archive lifecycle.
- Define content shapes for rule, skill, prompt, tool, package, and openspec_change.
- Resolve approved packages (pins + nested OpenSpecChange) into flat atoms.
- Export resolved snapshots to Cursor (`.cursor/*`, `openspec/changes/<id>/`, `harness.lock`).
- Add Admin collection pages (Rules, Skills, Prompts, Packages, OpenSpec) and a CLI exporter.

## Capabilities

| Capability | Intent |
| :--- | :--- |
| `catalog-kinds` | Content shapes and type/status lifecycle for catalog collections |
| `openspec-artifacts` | OpenSpecChange as a versioned set of role-tagged artifacts |
| `packages` | Package pins, resolve to flat atoms, eligibility rules |
| `export` | Cursor render + compat gate + harness.lock |
| `admin-collections` | Admin navigation and list surfaces per collection kind |

## Out of Scope

- Restoring gateway / Kafka / evolution / SessionEngine
- Non-Cursor SOTA targets beyond `compat: unsupported`
- Role / Project meta-entities and live MCP delivery as primary channel
- Changing seed-tools artifact kind away from `tool`

## Approach

One change folder (`catalog-collections-export`) covering domain + `internal/catalog` + Admin pages + `cmd/export-package`. Depends on Slice A write-path and cut being green enough to compile keep packages.
