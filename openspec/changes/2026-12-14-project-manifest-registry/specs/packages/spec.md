# Delta for Packages

## MODIFIED Requirements

### Requirement: Package pins
A package draft MUST declare sources: atom pins `{kind, id, revision?, alias?, role?}` and package includes `{package, version}` where version is a semver range or `latest`. A package release MUST hold the frozen, flattened list `{kind, id, revision, alias?, role?, via}`.

#### Scenario: Include flattens
- GIVEN package `role.ai-sdlc` includes `sdlc.runtime@^1` and `testing.guard@latest`
- WHEN it is published as `2.0.0`
- THEN the release lists the atoms of both included releases with `via` set to the source release

### Requirement: Resolve eligibility
Resolve MUST read the exact revision named by a release or lock from the revision history. Resolving by name without a revision MUST return the latest published revision. Draft and deprecated atoms MUST NOT be added by resolve-by-name; a revision already frozen in a release MUST still resolve after the atom is deprecated.

#### Scenario: Pinned revision survives edits
- GIVEN release `frontend-react-harness@1.4.2` pins `skill:sdlc-developer` at `9f2c`
- WHEN the skill is edited and published as `b3d0`
- THEN resolving `1.4.2` still yields `9f2c`

## ADDED Requirements

### Requirement: Package releases
Publishing a package MUST create an immutable semver release. The server MUST suggest the bump: major when an atom is removed or its export name changes, minor when an atom is added, patch when only revisions change. Include cycles and duplicate export paths after flattening MUST fail the publish.

#### Scenario: Cycle rejected
- GIVEN package `a` includes `b` and `b` includes `a`
- WHEN `a` is published
- THEN publish fails with a problem naming the cycle `a → b → a`
