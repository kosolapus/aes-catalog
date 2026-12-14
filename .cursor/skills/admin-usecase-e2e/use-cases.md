# Admin UI use cases (E11 W1–W6, ADR-016, ADR-019)

Operator-facing semantics for Playwright E2E. Tests assert **outcomes in the viewport**, not implementation details.

## Cross-cutting (ADR-016)

| Route | Use case | Visible semantics | Actions |
| :--- | :--- | :--- | :--- |
| All hub pages | Single page title in shell | One `h1` matching page purpose | — |
| `/login` | Sign in when auth enabled | Login form or SSO button | `login.sso`, `login.username`, `login.password`, `login.submit` |

## W1 — Federation catalog (ADR-019 §2)

| Route | Use case | Visible semantics | Actions |
| :--- | :--- | :--- | :--- |
| `/artifacts?tab=tools` | Federated imports are **Tools**, never Reflex/Skill | Tools tab; rows typed `TOOL`; no `REFLEX` in table | `catalog.tab.tools`, `catalog.tab.skills`, `catalog.tab.routines`, `catalog.tab.reflexes`, `catalog.refresh`, `catalog.filter.name`, `catalog.filter.status`, `catalog.open` |

## W2 — Ontology graph + catalog kinds (ADR-019 §1–4)

| Route | Use case | Visible semantics | Actions |
| :--- | :--- | :--- | :--- |
| `/ontology` (Graph) | Schema graph, not taxonomy tree | SVG graph; entity type nodes | `ontology.tab.graph`, `ontology.tab.schemas`, `ontology.tab.domains`, `ontology.graph.refresh` |
| `/ontology` (Type schemas) | CRUD entity types & relations | Skill/routine/reflex type cards | `ontology.schemas.create`, `ontology.schemas.edit`, `ontology.schemas.delete` |
| `/ontology` (Task domains) | Task-context taxonomy only | Domain tree (`domain.*`) | `ontology.domains.create`, `ontology.domains.edit`, `ontology.domains.delete`, `ontology.domains.expand` |
| `/artifacts` | Unified catalog by `catalog_kind` | Tools / Skills / Routines / Reflexes tabs | (see W1 catalog actions) |

## W3 — Projection ops

| Route | Use case | Visible semantics | Actions |
| :--- | :--- | :--- | :--- |
| `/settings` | Flush projection cache & reindex embeddings | Ops buttons with clear labels | `settings.flushCache`, `settings.reindex`, `settings.viewExperiments` (visible only when experiment reports exist) |

## W4 — Tool federation factory (ADR-015)

| Route | Use case | Visible semantics | Actions |
| :--- | :--- | :--- | :--- |
| `/tool-sources` | Manage MCP/script sources | Source table; create modal | `toolSources.create`, `toolSources.refresh`, `toolSources.sync`, `toolSources.healthCheck`, `toolSources.edit`, `toolSources.delete`, `toolSources.openTools` |

**Federation resync:** operator metadata preservation (`status`, `ontology_refs`) is enforced in registry (`TestCatalogMirrorResyncPreservesOperatorEdits`). Admin E2E asserts `toolSources.sync` completes and federated rows remain `TOOL` in the catalog — not reclassified as reflex/skill.
| `/tool-sources/:id/tools` | Cached tools + integration skill wizard | Namespaced `{slug}__{tool}` rows | `cachedTools.back`, `cachedTools.integrationSkill`, `cachedTools.refresh`, `cachedTools.skill.submit` |

## W5 — Artifact detail (catalog A/B hybrid)

| Route | Use case | Visible semantics | Actions |
| :--- | :--- | :--- | :--- |
| `/artifacts/:id` (markdown atom) | Edit skill/rule/prompt as **source** — frontmatter + body as one text, same bytes as the exported file | Default **Source** tab: file tree + source editor (`data-editor-mode="source"`); Rich text is the alternative and keeps frontmatter; Raw JSON secondary; aside tags/versions | `artifact.tab.content`, `artifact.content.tree`, `artifact.content.editor`, `artifact.content.editor.source`, `artifact.content.editor.prose`, `artifact.content.editor.sourceText`, `artifact.content.frontmatter`, `artifact.content.mode.files`, `artifact.content.mode.raw`, `artifact.content.advanced`, `artifact.content.description`, `artifact.content.save`, `artifact.content.reset`, `artifact.content.addFile`, `artifact.metadata.save`, `artifact.lifecycle.menu`, `artifact.promote` |
| `/artifacts/:id` (script tool) | Edit a `backend: script` tool as **source** — `tools/<script_file>` is the file the bundle ships; `tool.json` holds metadata (usage, env) without the script body | Default Source tab: file tree with `tools/<file>` + `tool.json`, code editor (`data-editor-mode="code"`); no typed form | `artifact.content.tree`, `artifact.content.editor`, `artifact.content.editor.codeText`, `artifact.content.save`, `artifact.content.reset` |
| `/artifacts/:id` (mcp/dsl tool / openspec_change) | Edit structured kinds through **typed forms** | `tool`: backend, MCP source/tool/server JSON, input schema; switching backend to `script` shows script file / usage / env fields and, once a file name is set, hands over to the source tree; `openspec_change`: change id + doc refs table; Raw JSON escape hatch | `artifact.content.toolForm`, `artifact.content.tool.backend`, `artifact.content.tool.mcpSource`, `artifact.content.tool.mcpTool`, `artifact.content.tool.mcpServer`, `artifact.content.tool.inputSchema`, `artifact.content.tool.scriptFile`, `artifact.content.tool.usage`, `artifact.content.tool.env`, `artifact.content.openspecForm`, `artifact.content.openspec.changeId`, `artifact.content.openspec.add`, `artifact.content.openspec.remove` |
| `/artifacts/:id` (save) | Versioned save with concurrency guard | Semver bump select (patch/minor/major, default minor) next to Save; POST carries `bump` + `ifMatch`; 409 → "Not saved: artifact changed" warning, never a success toast | `artifact.content.bump`, `artifact.content.save` |
| `/artifacts/:id` (archive) | Retire an approved artifact | Lifecycle menu → Archive → confirmation dialog → `archived`; archived rows hidden from lists by default | `artifact.lifecycle.menu`, `artifact.archive`, `artifact.archive.confirm` |
| `/artifacts/:id` (package) | Open a packed **set** and export it as an installable plugin | Default **Set** tab: resolved plugin files (`.cursor-plugin/plugin.json`, `skills/…`, `agents/…`); target select (`cursor-plugin` default / `cursor`); **Export** downloads `<pkg>-<ver>-<target>.zip`; selecting a file shows an **open atom** link to its source artifact; Pins edits membership with an approved-atom picker; Raw secondary | `artifact.tab.set`, `artifact.package.set`, `artifact.package.set.openAtom`, `artifact.package.exportTarget`, `artifact.package.export`, `artifact.tab.pins`, `artifact.package.pins`, `artifact.package.pin.pick`, `artifact.package.picker`, `artifact.package.picker.item`, `artifact.package.pin.add`, `artifact.package.pin.remove`, `artifact.package.pin.alias`, `artifact.package.pin.agentsMd`, `artifact.package.changelog`, `artifact.content.mode.raw`, `artifact.content.save` |
| `/packages` | Catalog of sets: curated vs imported | **Sets** group (tagged `role.*`/`package.*`) and **Imports** group (untagged archive imports); show-archived toggle; per-row open / export | `packages.refresh`, `packages.group.set`, `packages.group.import`, `packages.showArchived`, `packages.open`, `packages.export` |
| `/packages/new` | Compose a set from scratch (wizard) | Stepper identity → atoms → AGENTS.md → naming → review; Next gated per step; atoms browser by kind with selected cart; AGENTS.md = none / existing prompt / write now (draft `<pkg>-agents-md`); naming table shows alias → bundle path, duplicate-path warning; review lists bundle tree; Create → POST draft package → navigate | `packages.create`, `packages.wizard`, `packages.wizard.identity`, `packages.wizard.name`, `packages.wizard.description`, `packages.wizard.tags`, `packages.wizard.atoms`, `packages.wizard.kind.{skill,rule,prompt,tool}`, `packages.wizard.atoms.search`, `packages.wizard.atom[data-atom]`, `packages.wizard.selected`, `packages.wizard.unselect`, `packages.wizard.agents`, `packages.wizard.agents.mode`, `packages.wizard.agents.search`, `packages.wizard.agents.prompt[data-atom]`, `packages.wizard.agents.body`, `packages.wizard.naming`, `packages.wizard.alias`, `packages.wizard.review`, `packages.wizard.review.tree`, `packages.wizard.back`, `packages.wizard.next`, `packages.wizard.create` |
| `/packages` (export by ref) | Install a whole role at once | Ref input + Export → `GET /api/export?ref=…` → `<ref>-<target>.zip` (multi-plugin marketplace) | `packages.exportRef.form`, `packages.exportRef.ref`, `packages.exportRef` |
| `/packages` (import) | Bring a harness archive into the catalog | Import → modal: zip file, prefix, package name, refs; **Preview** = `dry_run=true` report (`data-dry-run="true"`) with per-item actions and warnings; **Import** writes and links created packages | `packages.import`, `packages.import.form`, `packages.import.file`, `packages.import.prefix`, `packages.import.package`, `packages.import.refs`, `packages.import.dryRun`, `packages.import.submit`, `packages.import.report`, `packages.import.open`, `packages.import.error` |
| `/artifacts` (create) | Start a new atom | Create → same modal with kind (+ delivery for prompts) | `catalog.create`, `artifact.create.kind`, `artifact.create.delivery` |
| `/artifacts/:id` (Feedback) | Rate an atom and leave usage notes | Aside **Feedback**: five stars (own score highlighted, average shown as `4.5 · 2 votes`), comment list with actor/version/date, comment form; PUT `/rating`, POST `/comments` | `artifact.feedback`, `artifact.feedback.stars`, `artifact.feedback.star[data-score]`, `artifact.feedback.summary`, `artifact.feedback.comments`, `artifact.feedback.comment`, `artifact.feedback.send` |
| `/artifacts/:id` (Provenance) | Baseline/federated tools have no lineage | Collapsed aside section; empty-state for atomic tools | `artifact.tab.provenance` |

## W6 — Experiments nav

| Route | Use case | Visible semantics | Actions |
| :--- | :--- | :--- | :--- |
| Main nav | Hide Experiments when no reports | No Experiments link when API returns `reports: []` | — |
| `/experiments` | Benchmark report browser | Table or empty state | `experiments.filter.benchmark`, `experiments.compare`, `experiments.refresh` |
| `/experiments/compare` | Arm comparison chart | Pass-rate bars by arm | `experimentsCompare.back`, `experimentsCompare.benchmark`, `experimentsCompare.refresh` |

## Audit

| Route | Use case | Visible semantics | Actions |
| :--- | :--- | :--- | :--- |
| `/audit` | Operator audit trail | Actor/action/summary rows | `audit.filter.actor`, `audit.filter.action`, `audit.filter.apply`, `audit.refresh`, `audit.expand`, `audit.openArtifact` |

## Fixture IDs (stable E2E)

| Entity | UUID |
| :--- | :--- |
| Session | `66666666-6666-6666-6666-666666666601` |
| Artifact (federated tool) | `33333333-3333-3333-3333-333333333301` |
| Artifact (skill, approved) | `33333333-3333-3333-3333-333333333302` |
| Package (approved, `domain.web`) | `44444444-4444-4444-4444-444444444401` |
| Review | `77777777-7777-7777-7777-777777777701` |
| Tool source | `88888888-8888-8888-8888-888888888801` |
