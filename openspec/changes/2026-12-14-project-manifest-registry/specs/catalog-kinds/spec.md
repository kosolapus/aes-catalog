# Delta for Catalog Kinds

## REMOVED Requirements

### Requirement: Review and archive statuses
**Reason**: The eight-state lifecycle served evolution-platform validation that no longer exists.
**Migration**: `approved` → `published`; `draft`, `experimental`, `verified`, `in_review` → `draft`; `rejected`, `archived`, `deprecated` → `deprecated`.

## ADDED Requirements

### Requirement: Three-state lifecycle
An atom MUST be in exactly one of `draft`, `published`, `deprecated`. `draft` → `published` publishes the draft revision; `published` → `draft` happens implicitly when a new revision is saved (the published revision stays deliverable); any state → `deprecated` is allowed and `deprecated` → `published` is allowed for un-deprecation.

#### Scenario: Edit a published atom
- GIVEN skill `qa-video` published at revision `a1`
- WHEN an operator saves new content
- THEN revision `a2` is the draft, `a1` stays the published revision
- AND resolve of `skill:qa-video` still returns `a1` until `a2` is published

### Requirement: Content-addressed revisions
Every saved body MUST be stored as a revision keyed by the hash of its canonical form, with parent hash, author and time. Saving content identical to an existing revision MUST NOT create a new revision. Atom semver MUST NOT be required; a free-form `label` MAY be attached to a revision for display.

#### Scenario: Idempotent save
- GIVEN rule `commits` with published revision `c7`
- WHEN the same body is saved again
- THEN no revision is created and the status is unchanged
