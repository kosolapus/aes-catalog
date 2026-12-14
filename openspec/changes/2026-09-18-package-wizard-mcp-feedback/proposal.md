# Proposal: Package Wizard, Agent MCP, Atom Feedback

## Why

A set is only worth packaging when an operator can compose it from scratch in
one pass, give its files the names the harness should see, and ship the root
instructions the harness reads first. The same set must be reachable by the
coding agent that consumes it: an agent that can judge whether a package fits
the task, and propose additions or fixes, closes the loop between usage and
curation. Ratings and comments make that loop visible to operators.

## What Changes

- **Pins carry delivery knobs.** `alias` renames an atom inside the bundle
  (`skills/<alias>/SKILL.md`, `agents/<alias>.md`); `role: agents-md` renders
  a prompt as the bundle's root `AGENTS.md` (agents.md standard, plain
  markdown). At most one `agents-md` pin per package; aliases follow the Cursor
  plugin name grammar. Import recognises a root `AGENTS.md` and, when a prefix
  is applied, records the original file name as the alias so re-export is
  byte-equal.
- **Package wizard** (`/packages/new`): identity → atoms → AGENTS.md → naming
  → review. Produces one draft package; an inline AGENTS.md becomes a draft
  prompt `<pkg>-agents-md` pinned with role `agents-md`.
- **Feedback on atoms**: `artifact_ratings` (one 1..5 score per actor,
  upserted) plus `review_comments`; `GET /feedback`, `PUT /rating`,
  `POST /comments`; Admin shows stars and comments in the artifact aside.
- **MCP for coding agents** at `/mcp` (Streamable HTTP, bearer token, official
  Go SDK): `catalog_search`, `artifact_get`, `package_assess` (applicability
  card: when-to-use, export path, exportability, rating, recent comments, per
  package or per atom ids), `package_add_pins` / `package_update_pin` /
  `package_remove_pins`, `artifact_create` / `artifact_update`,
  `artifact_rate` / `artifact_comment`. Every write lands as a **draft**
  version; operators approve in Admin. Compose publishes it on `:8090`.

## Capabilities

| Capability | Intent |
| :--- | :--- |
| `packages` | Pin alias + agents-md role, validation |
| `export` | AGENTS.md rendering, alias file names |
| `feedback` | Ratings and comments API |
| `mcp` | Agent-facing tools and governance |
| `admin` | Wizard, pins editor knobs, feedback panel |

## Out of Scope

- Nested packages (a package pinning a package).
- Per-version ratings (ratings attach to the artifact; comments pin a version).
- MCP OAuth; the bearer token is deployment-level.
