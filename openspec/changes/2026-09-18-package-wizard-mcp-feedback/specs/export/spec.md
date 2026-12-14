# Delta for Export

## MODIFIED Requirements

### Requirement: Cursor plugin layout
Bundles MUST name component files by the pin's export name: `alias` when set, otherwise the artifact slug. A pin with `role: agents-md` MUST render to `AGENTS.md` at the bundle root in both `cursor-plugin` and `cursor` targets, stripping any front matter from the prompt body. Merging several packages into one workspace tree MUST fail when two packages render `AGENTS.md`.

#### Scenario: Alias and root together
- GIVEN pins `skill dsc-review alias review`, `prompt dsc-reviewer alias reviewer (agent)`, `prompt frontend-agents role agents-md`
- WHEN rendered as `cursor-plugin`
- THEN the bundle contains `skills/review/SKILL.md`, `agents/reviewer.md`, `AGENTS.md`, `.cursor-plugin/plugin.json`, `harness.lock`

## ADDED Requirements

### Requirement: Script tools ship as files
A tool with `backend: script` MUST carry `script_file` (plain file name), `script` (body), optional `usage` and `env` (list of `{name, description, default, required}`). The renderer MUST write it to `tools/<script_file>` (`.cursor/tools/` for the `cursor` target) and MUST write `tools/env.example` listing every declared variable once — description, `required|optional`, the tools that use it, and its default. Two tools MUST NOT render to the same file. `.env*` files MUST never appear in a bundle. MCP tools keep rendering into `mcp.json`; `dsl` tools stay lock-only.

#### Scenario: Two tools share a variable
- GIVEN script tools `jira-issue.mjs` (env `JIRA_URL JIRA_TOKEN [JIRA_FIELDS]`) and `jira-comment.mjs` (env `JIRA_URL JIRA_TOKEN`)
- WHEN rendered as `cursor-plugin`
- THEN the bundle contains `tools/jira-issue.mjs`, `tools/jira-comment.mjs` and one `tools/env.example` where `JIRA_URL` is listed once as `required; used by: jira-comment.mjs, jira-issue.mjs` and `JIRA_FIELDS` as optional

### Requirement: Importing a tools directory
The importer MUST turn every file directly under `tools/` that carries a comment header `tool: <name>` (`#` or `//`, within the first 40 lines; optional `usage:`, `description:`, `env: NAME [OPTIONAL]…`) into a `script` tool whose `script` is the file verbatim. Variable descriptions and defaults MUST come from `tools/env.example`. `env.example`, `README.md` and files without a header MUST be skipped with a warning; `.env*` files MUST be skipped with a warning and never stored.

#### Scenario: Round trip
- GIVEN a plugin directory with `tools/gitlab-mr-create.mjs` (header `tool: gitlab-mr-create`, `env: GITLAB_URL GITLAB_TOKEN GITLAB_PROJECT [GITLAB_DEFAULT_BRANCH]`), `tools/env.example` and a filled `tools/.env`
- WHEN imported with prefix `fe-react-` and exported as `cursor-plugin`
- THEN the catalog has tool `fe-react-gitlab-mr-create` with `script_file: gitlab-mr-create.mjs`, the bundle's `tools/gitlab-mr-create.mjs` equals the source byte for byte, `tools/env.example` lists the four variables, and no `tools/.env` exists in the bundle or the catalog
