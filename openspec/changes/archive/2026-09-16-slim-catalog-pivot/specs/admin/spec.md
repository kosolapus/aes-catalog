# Delta for Admin

## ADDED Requirements

### Requirement: Catalog-only Admin navigation
Admin MUST expose catalog surfaces (artifacts/ontology/tool-sources/settings/audit) and MUST NOT expose sessions, evolution reviews, or experiments.

#### Scenario: Sidebar after cut
- GIVEN slim Admin is running
- WHEN an operator opens the shell
- THEN sessions, reviews, and experiments links are absent
- AND artifacts, ontology, and tool-sources are present

### Requirement: Mutations via repository
Admin artifact status and ontology-ref edits MUST call repository APIs, not validation.

#### Scenario: Status change
- GIVEN an artifact detail page
- WHEN the operator transitions status
- THEN the BFF proxies to repository
- AND validation URL is not required
