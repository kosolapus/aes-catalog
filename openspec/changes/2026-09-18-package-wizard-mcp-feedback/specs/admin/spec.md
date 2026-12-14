# Delta for Admin

## ADDED Requirements

### Requirement: Package wizard
`/packages/new` MUST guide an operator through identity (plugin-name slug, description, tags), atoms (approved skills / rules / prompts / tools with multi-select), AGENTS.md (none | existing prompt | write now), naming (per-pin alias with live bundle path, duplicate-path warning) and review (bundle tree), then create one draft package. "Write now" MUST first create a draft prompt `<pkg>-agents-md` and pin it with `role: agents-md`. Packages → Create MUST open the wizard.

#### Scenario: Frontend preset
- WHEN the operator names `frontend-harness`, selects skill `demo-skill`, rule `demo-rule`, agent `demo-lead`, picks `demo-agents` as AGENTS.md and aliases the skill `review`
- THEN the created package pins `[skill demo-skill alias review, rule demo-rule, prompt demo-lead, prompt demo-agents role agents-md]`
- AND the browser navigates to the new package

### Requirement: Pins editor knobs
The Pins tab MUST expose an alias input per non-tool pin and a single-slot AGENTS.md toggle per prompt pin (turning it on for one pin turns it off for any other).

### Requirement: Feedback panel
The artifact aside MUST show the aggregate rating, five clickable stars that PUT the operator's own score, the comment list and a comment form posting to `/comments`.

#### Scenario: Rate and comment
- WHEN the operator clicks the fifth star and posts "Misses slots"
- THEN PUT `/rating` carries `score: 5`, the summary updates, and the comment appears in the list

## ADDED Requirements

### Requirement: Script tool is edited as source
On `/artifacts/:id` a `backend: script` tool MUST open in the Source surface with a file tree containing `tools/<script_file>` (code editor, the bytes the bundle ships) and `tool.json` (metadata without the script body). The typed tool form MUST remain for `mcp`/`dsl` tools and MUST offer script file, usage and env fields when the backend is switched to `script`.

#### Scenario: Open a script tool
- GIVEN tool `fe-react-gitlab-mr-create` with `script_file: gitlab-mr-create.mjs`
- WHEN the operator opens its detail page
- THEN the tree shows `gitlab-mr-create.mjs` and `tool.json`, the editor is in `code` mode with the script text, and `tool.json` does not contain `script`
