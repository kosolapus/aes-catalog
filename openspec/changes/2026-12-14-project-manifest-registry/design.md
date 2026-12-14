# Design: Project Manifest + Registry

## Split of responsibility

| Lives in AES (registry) | Lives in the project repo |
| :--- | :--- |
| Atoms and their revision chains | `.aes/project.yaml` — what the project wants |
| Package releases (frozen pin lists) | `.aes/lock.json` — exactly what it got |
| Atom contracts, ratings, comments | Waivers (decisions with reasons) |
| Drafts proposed by agents / `aes propose` | Rendered harness files (`.cursor/**`, plugin dir, `AGENTS.md`) |

AES never learns which projects consume it. Anything a project-level UI
would need is computed by the CLI from the manifest plus registry reads.

## Manifest

```yaml
# .aes/project.yaml
registry: https://aes.internal/api/v1
targets: [cursor-plugin]          # cursor | cursor-plugin; later claude-code, codex
sources:
  - package: frontend-react-harness
    version: ^1.4                 # semver range over package releases; "latest" allowed
  - package: testing.guard
    version: latest
  - atom: skill:qa-video          # single atom; tracks latest published revision
  - atom: rule:commits
    revision: 9f2c1e7             # hard pin to a revision hash prefix
exclude:
  - skill:caveman
alias:
  skill:sdlc-developer: developer
variables:                        # rendered into ${project.*}
  stack: react-19 + vite + fsd
  tracker: jira
  vcs: gitlab
  gates: "npm run lint && npm run test"
environment:                      # what this project can offer to atoms
  mcp: [github, jira]
  env: [GITLAB_TOKEN, JIRA_TOKEN]
requirements:
  - id: R1
    text: Every MR links a Jira issue
    needs: [capability:mr-jira-link]
  - id: R2
    text: Autotests run before review
    needs: [capability:autotest-run]
waivers:
  - finding: budget.always-on
    reason: Accepted 14k tokens while the orchestrator rule is being split
    until: 2027-02-01
```

## Lock

```json
{
  "lock_version": 2,
  "registry": "https://aes.internal/api/v1",
  "generated_at": "2026-12-14T10:00:00Z",
  "packages": { "frontend-react-harness": "1.4.2", "testing.guard": "0.3.0" },
  "atoms": [
    { "ref": "skill:sdlc-developer", "revision": "9f2c1e7…", "via": "frontend-react-harness@1.4.2",
      "alias": "developer", "files": ["skills/developer/SKILL.md"], "digest": "sha256:…" }
  ],
  "targets": ["cursor-plugin"]
}
```

`digest` covers the rendered bytes, so `aes diff` detects local edits without
contacting the registry.

## Revisions and lifecycle

- `artifacts` keeps one row per atom (name, type, current published revision
  pointer, draft revision pointer, status).
- `artifact_versions` becomes `artifact_revisions(artifact_id, hash, body,
  author, created_at, parent_hash)`; `hash` is the content hash of the
  canonical body. Identical content never creates a new revision.
- Status: `draft` (has unpublished revision), `published`, `deprecated`.
  Publishing moves the published pointer to the draft revision.
- Migration: `approved` → `published`; `draft`, `experimental`, `verified`,
  `in_review` → `draft`; `rejected`, `archived`, `deprecated` → `deprecated`.
  Existing semver strings become a `label` on the revision for display.

## Package releases

- A package draft holds sources like a manifest does (pins by name, optional
  revision, includes of other packages with a range).
- `publish` resolves the draft into a release `x.y.z`: a frozen, flattened
  list of `(atom, revision, alias, role)`. Release semver is chosen by the
  operator; the server suggests major when an atom is removed/renamed, minor
  when one is added, patch when only revisions change.
- Include cycles and alias collisions after flattening fail the publish.

## Check pipeline

One package `internal/check` (pure, registry-reads via interface), run by
`aes check`, `aes sync` (blocking on errors) and MCP `project_check`.

| Layer | Finding ids | Default severity |
| :--- | :--- | :--- |
| Format | `format.*` (current `export.Validate`) | error |
| Dependencies | `deps.mcp`, `deps.env`, `deps.atom`, `deps.harness` | error |
| Conflicts | `conflict.name`, `conflict.declared`, `conflict.scope` (two always-apply rules sharing a declared capability) | error / warning |
| Applicability | `applies.stack` (atom `applies_when` does not match `variables`) | warning |
| Coverage | `coverage.requirement` (a `needs` capability nobody provides) | warning |
| Budget | `budget.always-on` (tokens of always-apply rules + AGENTS.md over threshold) | warning |
| Freshness | `fresh.deprecated`, `fresh.outdated` | warning / info |

A waiver matches by finding id (optionally `finding@atom`) and may expire.
Expired waivers re-raise the finding.

## Why not keep projects in AES

Keeping projects server-side needs project entities, ACLs, build history and
a sync channel back to the repo — the heavy part of the platform this cut
removed. A manifest in the repo is reviewed in the project's own MRs,
versioned with its code, and works offline against the lock.
