# Delta for Export

## ADDED Requirements

### Requirement: Package export target model
The catalog MUST support resolving an approved Package into a snapshot and rendering it for an export target. Cursor is the first implemented target (slice B).

#### Scenario: Unsupported target
- GIVEN a package snapshot
- WHEN export is requested for a non-Cursor SOTA target before its adapter exists
- THEN the system reports `compat: unsupported` without inventing files

#### Scenario: Cursor export includes OpenSpec tree
- GIVEN a package that pins rules, skills, tools, and an OpenSpecChange
- WHEN export target is `cursor`
- THEN the bundle contains `.cursor/*` and `openspec/changes/<id>/` artifacts
- AND a harness.lock records package version, digest, and target
