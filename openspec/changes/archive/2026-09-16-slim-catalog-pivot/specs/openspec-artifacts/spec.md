# Delta for OpenSpec Artifacts

## ADDED Requirements

### Requirement: OpenSpec as normative requirements store
The project MUST use OpenSpec changes and archived specs as the normative behavior store for the catalog pivot. Parallel TRS documents MUST NOT be created for the same requirements.

#### Scenario: Pivot documented as change
- GIVEN the slim-catalog-pivot change folder
- WHEN an implementer looks for acceptance criteria for the cut
- THEN proposal, design, tasks, and delta specs are present under `openspec/changes/slim-catalog-pivot/`

### Requirement: OpenSpecChange as catalog content set
After slice A, the catalog MUST model OpenSpec changes as a set of artifacts (proposal, design, tasks, specs) that can be versioned, reviewed, packaged, and exported. (Implemented in slice B.)

#### Scenario: Change is not a fifth flat kind
- GIVEN an OpenSpecChange in the catalog
- WHEN an operator opens it
- THEN they see composing artifacts with roles proposal/design/tasks/spec
- AND not a single undifferentiated blob labeled “openspec”
