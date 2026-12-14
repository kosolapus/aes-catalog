# Delta for OpenSpec Artifacts

## ADDED Requirements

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
