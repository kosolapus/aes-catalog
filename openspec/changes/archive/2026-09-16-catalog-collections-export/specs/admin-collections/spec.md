# Delta for Admin Collections

## ADDED Requirements

### Requirement: Collection navigation
Admin MUST expose dedicated list pages for Rules, Skills, Prompts, Packages, and OpenSpec collections in addition to the unified `/artifacts` catalog.

#### Scenario: Sidebar collections
- GIVEN slim Admin is running
- WHEN an operator opens the shell
- THEN navigation includes Rules, Skills, Prompts, Packages, and OpenSpec
- AND each page lists artifacts filtered by the corresponding ARTIFACT_TYPE

#### Scenario: Skills filtered by type
- GIVEN the Skills collection page
- WHEN it loads
- THEN the API query uses type `ARTIFACT_TYPE_SKILL`
- AND does not rely solely on catalog_kind evolved_skill tabs
