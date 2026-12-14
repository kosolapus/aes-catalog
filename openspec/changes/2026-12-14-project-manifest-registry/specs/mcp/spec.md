# Delta for MCP

## ADDED Requirements

### Requirement: Project tools for agents
The MCP server MUST offer `registry_resolve` (manifest sources → releases and revisions, no writes) and `project_check` (manifest text + optional lock → findings). Neither tool MAY persist anything about the calling project.

#### Scenario: Agent checks its project
- GIVEN an agent passes its `.aes/project.yaml`
- WHEN it calls `project_check`
- THEN it receives the same findings `aes check` would print
