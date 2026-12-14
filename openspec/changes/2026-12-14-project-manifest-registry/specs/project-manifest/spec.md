# Project Manifest

## ADDED Requirements

### Requirement: Manifest lives in the project
A project MUST describe its harness in `.aes/project.yaml` (registry, targets, sources, exclude, alias, variables, environment, requirements, waivers) and MUST record the resolved result in `.aes/lock.json` (lock_version 2). AES MUST NOT store project entities or lock files.

#### Scenario: Registry stays project-agnostic
- WHEN `aes sync` runs in any project
- THEN AES receives only read requests for packages, releases and atoms

### Requirement: Sync pulls latest matching versions
`aes sync` MUST resolve every source to the newest published release or revision matching its range, apply exclude and alias, run the check, and on success rewrite the lock and render target files. `aes sync --frozen` MUST render exactly the lock without contacting the registry for resolution.

#### Scenario: Minor release picked up
- GIVEN the manifest asks `frontend-react-harness: ^1.4` and the lock has `1.4.2`
- WHEN `1.5.0` is published and `aes sync` runs
- THEN the lock records `1.5.0` and the CLI prints the atom-level diff

### Requirement: CLI commands
`aes` MUST provide `init`, `add <ref>`, `remove <ref>`, `sync [--frozen]`, `outdated`, `check`, `diff` and `propose`. `diff` MUST compare rendered files with lock digests offline. `propose` MUST send locally edited atoms to the registry as draft revisions and MUST NOT publish.

#### Scenario: Local edit proposed
- GIVEN `skills/developer/SKILL.md` was edited in the project
- WHEN `aes diff` then `aes propose` run
- THEN diff lists the file against `skill:sdlc-developer@9f2c`
- AND the registry holds a new draft revision with parent `9f2c`

### Requirement: Project variables
Atom bodies MAY reference `${project.<key>}`. Rendering MUST substitute values from manifest `variables`; a missing key MUST be a `deps.variable` finding. A target MAY additionally emit a generated `project-settings` rule listing all variables.

#### Scenario: Stack substituted
- GIVEN a rule body containing `Stack: ${project.stack}` and `variables.stack: react-19`
- THEN the rendered rule reads `Stack: react-19`
