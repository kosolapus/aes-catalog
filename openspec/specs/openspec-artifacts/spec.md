# OpenSpec Artifacts

### Requirement: OpenSpec as normative requirements store
The project MUST use OpenSpec changes and archived specs as the normative behavior store for the catalog pivot. Parallel TRS documents MUST NOT be created for the same requirements.

#### Scenario: Pivot documented as change
- GIVEN the slim-catalog-pivot change folder (archived)
- WHEN an implementer looks for acceptance criteria for the cut
- THEN proposal, design, tasks, and delta specs are present under the archived change
- AND living requirements live under `openspec/specs/`

### Requirement: OpenSpecChange as catalog content set
The catalog MUST model OpenSpec changes as a set of artifacts (proposal, design, tasks, specs) that can be versioned, reviewed, packaged, and exported.

#### Scenario: Change is not a fifth flat kind
- GIVEN an OpenSpecChange in the catalog
- WHEN an operator opens it
- THEN they see composing artifacts with roles proposal/design/tasks/spec
- AND not a single undifferentiated blob labeled “openspec”

### Requirement: OpenSpecChange content set
An `openspec_change` artifact MUST store a change_id and a list of composing artifacts with roles (`proposal`, `design`, `tasks`, `spec`) and version pins.

#### Scenario: Change exposes composing roles
- GIVEN an openspec_change with four role refs
- WHEN an operator inspects its content
- THEN they see distinct roles proposal/design/tasks/spec
- AND not a single undifferentiated blob

### Requirement: Nested expansion on resolve
When a Package pins an `openspec_change`, resolve MUST flatten the change's role refs into atoms eligible for export.

#### Scenario: Package pins OpenSpecChange
- GIVEN an approved package pinning an approved openspec_change
- WHEN ResolvePackage runs
- THEN atoms include each role-tagged composing artifact
- AND the change itself is not emitted as a leaf atom without roles
