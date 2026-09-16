# Delta for Packages

## ADDED Requirements

### Requirement: Package pins
A `package` artifact MUST declare pins of `{kind, id, version}` and an optional changelog.

#### Scenario: Parse package content
- GIVEN package content with two pins
- WHEN ParsePackageContent runs
- THEN both pins and changelog are available to resolve/export

### Requirement: Resolve eligibility
ResolvePackage MUST include only approved atoms, except tools which MAY be experimental.

#### Scenario: Non-approved skill excluded
- GIVEN a package pin to a draft skill
- WHEN ResolvePackage runs
- THEN resolve fails or omits the pin with a clear error
- AND approved pins still resolve when all pins are eligible

#### Scenario: Experimental tool allowed
- GIVEN a package pin to an experimental tool
- WHEN ResolvePackage runs
- THEN the tool atom is included

### Requirement: Testable getter
Resolve MUST depend on a narrow ArtifactGetter interface so unit tests do not require Postgres.

#### Scenario: In-memory getter
- GIVEN a fake getter seeded with package pins
- WHEN ResolvePackage is unit-tested
- THEN no Docker or database is required
