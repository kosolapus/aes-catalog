# Delta for Catalog Kinds

## ADDED Requirements

### Requirement: Collection artifact types
The repository MUST accept artifact types `rule`, `skill`, `prompt`, `tool`, `package`, and `openspec_change` (legacy `routine` / `reflex` remain valid).

#### Scenario: Create a rule draft
- GIVEN a repository with direct write APIs
- WHEN UpsertArtifact is called with type `rule` and status `draft`
- THEN the artifact is stored
- AND ListArtifacts filtered by `ARTIFACT_TYPE_RULE` returns it

#### Scenario: Seed tools stay tools
- GIVEN seed-tools upserts baseline DSL artifacts
- WHEN they are listed
- THEN their type remains `tool` (not reclassified as rule/prompt)

### Requirement: Review and archive statuses
The lifecycle MUST include `in_review` and `archived` with transitions:

- draft → in_review, experimental, verified, rejected, deprecated
- in_review → approved, rejected
- approved → deprecated, archived
- experimental → verified → approved (legacy path retained)

#### Scenario: Draft enters review then approval
- GIVEN an artifact in `draft`
- WHEN TransitionStatus to `in_review` then to `approved`
- THEN both transitions succeed
- AND a direct draft → approved transition is rejected

#### Scenario: Approved can archive
- GIVEN an approved artifact
- WHEN TransitionStatus to `archived`
- THEN the status is `archived`
- AND further transitions are rejected
