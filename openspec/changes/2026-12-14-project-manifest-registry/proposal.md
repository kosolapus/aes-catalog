# Proposal: Project Manifest + Registry

## Why

A real harness for a project is assembled from pieces of several sets
(skills from two presets, an MCP server, a couple of house rules) plus what
the project itself demands (stack, gates, trackers, secrets layout). Today:

- Everything project-specific is hand-written into one atom per preset
  (`rules/project-settings.mdc`) and edited again in every repository.
- Atom versioning is expensive and still not reproducible: each atom carries
  semver, content hash, history and an eight-state lifecycle inherited from
  the evolution platform, yet `resolvePin` only matches the **current** row,
  so an exact pin breaks on the next edit and `latest` cannot be replayed.
- Packages cannot include packages, so a role is stitched together by a
  Python script out of ontology tags and graph edges; preset structure
  (`presets/*/domain.json`: layers, binds, prefix) lives outside the catalog.
- Validation checks bundle format only. Missing MCP servers, unset env,
  two always-on rules about the same thing, uncovered project requirements
  and the always-on context size are invisible, and nothing records why an
  operator accepted a warning.

## What Changes

AES becomes a **registry**: it stores atoms and package releases and answers
"what is the latest published thing matching X". It stores **nothing about
projects**. The project owns its harness the way it owns its dependencies.

- **Project manifest in the project repo**: `.aes/project.yaml` names the
  registry, target harnesses, sources (packages with a version range, single
  atoms by name), excludes, aliases, project variables, requirements and
  waivers. `.aes/lock.json` pins every delivered atom to a revision hash.
- **`aes` CLI** (`cmd/aes`): `init`, `add`, `remove`, `sync` (pull latest
  matching versions, rewrite lock, render files), `outdated`, `check`,
  `diff` (local edits vs lock), `propose` (send local edits back as drafts).
- **Content-addressed atom revisions**: an atom is a chain of revisions keyed
  by content hash; atom semver goes away. Lifecycle collapses to `draft →
  published → deprecated`. Resolve reads the exact revision from history.
- **Package releases**: a package publishes immutable semver releases, each
  with a frozen pin list (atom → revision hash). Packages MAY include other
  packages; includes flatten at release time. Roles become packages.
- **Atom contract** in front matter: `requires` (mcp, env, atoms, harness
  features), `provides` (capabilities), `applies_when` (stack, globs),
  `conflicts_with`. Import pre-fills what it can infer.
- **Project check**: one stateless analyzer (shared Go package) run by the
  CLI and exposed as MCP `project_check`: format → dependencies → conflicts →
  requirement coverage → always-on context budget → harness compatibility.
  Findings are fixed or waived in the manifest with a reason.
- **Project variables** (`${project.*}`) replace hand-edited settings atoms;
  the renderer substitutes them or emits a generated settings rule.

## Capabilities

| Capability | Intent |
| :--- | :--- |
| `catalog-kinds` | Three-state lifecycle, content-addressed revisions |
| `packages` | Releases, revision-pinned resolve, package includes |
| `atom-contract` | requires / provides / applies_when / conflicts_with |
| `project-manifest` | `.aes/project.yaml`, `.aes/lock.json`, `aes` CLI |
| `project-check` | Layered analyzer, waivers, shared by CLI and MCP |
| `export` | Lock format v2, project variables |
| `mcp` | `project_check`, `registry_resolve`; publish-only writes stay drafts |

## Out of Scope

- Storing projects, builds or decision logs in AES (they live in the project repo).
- LLM-assisted semantic conflict detection (the analyzer leaves a hook for it).
- Removing the ontology service; it stops taking part in composition and
  remains for tags and search until a separate cleanup.
- Harness targets other than Cursor plugin / workspace; the manifest already
  lists targets so Claude Code / Codex can follow.
