# Delta for Catalog

## ADDED Requirements

### Requirement: Semver bump on upsert
`UpsertArtifact` MUST accept `bump` = `patch` | `minor` | `major` (default `minor`) and apply it only when the content hash changed. Unchanged content MUST NOT create a version.

#### Scenario: Major bump
- GIVEN an approved artifact at `1.2.3`
- WHEN upserted with changed content and `bump: major`
- THEN the new version is `2.0.0`

#### Scenario: No-op save
- WHEN upserted with identical content
- THEN the version stays and no new row is written

### Requirement: Optimistic concurrency
`UpsertArtifact` MUST accept `ifMatch` (request field or `If-Match` header). When set and different from the stored `contentHash`, the write MUST be refused with HTTP 409 and `application/problem+json`.

#### Scenario: Stale editor
- GIVEN operator A loaded content hash `h1` and operator B saved `h2`
- WHEN A saves with `ifMatch: h1`
- THEN the response is 409
- AND A's content is not stored

### Requirement: Archive transition
`approved` artifacts MUST be transitionable to `archived`. List endpoints and Admin lists MUST hide archived artifacts unless explicitly requested.

#### Scenario: Archive a package
- GIVEN an approved package
- WHEN status is set to `archived`
- THEN it disappears from `/packages` by default
- AND reappears with the show-archived toggle

### Requirement: Problem details
Catalog HTTP errors MUST be `application/problem+json` (RFC 9457) with `title`, `status`, `detail`.

#### Scenario: Export of a draft pin
- WHEN a package with a draft pin is exported
- THEN 422 with `detail` naming the pin
