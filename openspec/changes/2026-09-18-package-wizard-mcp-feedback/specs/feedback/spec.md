# Feedback (new capability)

## ADDED Requirements

### Requirement: Ratings
Any actor MAY rate an artifact with an integer score 1..5 and an optional note. A second rating by the same actor MUST replace the first. `GET /api/v1/artifacts/{id}/feedback?actor=` MUST return `rating.average`, `rating.count`, the actor's own rating as `rating.mine` (when present) and all comments. Scores outside 1..5 MUST be rejected with 422 `application/problem+json`.

#### Scenario: Re-rating
- GIVEN ann rated `review` 5 and bob rated it 3
- WHEN ann rates it 4
- THEN the summary is average 3.5, count 2, and ann's `mine.score` is 4

### Requirement: Comments
`POST /api/v1/artifacts/{id}/comments` with `{actor, body, version?}` MUST store a comment pinned to `version` (default: the artifact's current version) and return 201. Comments are returned oldest first.

#### Scenario: Version pin
- GIVEN artifact `review@0.2.0`
- WHEN a comment is posted without `version`
- THEN the stored comment has `version: 0.2.0`

### Requirement: Artifact reference
Feedback routes MUST accept an artifact id or name in the path and return 404 problem+json for unknown references.
