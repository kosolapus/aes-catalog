# Tasks: Package Wizard, Agent MCP, Atom Feedback

## A. Model + export/import
- [x] A1 `PackagePin.Alias` / `PackagePin.Role` (`agents-md`), validation in `ParsePackageContent`
- [x] A2 Renderer: alias in paths and identity front matter; `AGENTS.md` at bundle root; lock maps the pin to `AGENTS.md`
- [x] A3 Importer: root `AGENTS.md` → prompt + `agents-md` pin; prefix → alias keeps file names

## B. Feedback
- [x] B1 Migration `000002_feedback` (`artifact_ratings`), `catalog.FeedbackStore`
- [x] B2 `internal/catalog/feedbackhttp`: GET feedback, PUT rating, GET/POST comments (problem+json)
- [x] B3 Admin `FeedbackPanel` in artifact aside; BFF proxies inject the operator as actor

## C. MCP
- [x] C1 `internal/mcpserver` on `modelcontextprotocol/go-sdk` (Streamable HTTP, bearer, 503 when unset)
- [x] C2 Tools: search / get / assess / add-update-remove pins / create-update / rate-comment
- [x] C3 Mount at `/mcp` on the repository REST port; compose `8090:8081` + `AES_REPOSITORY_MCP_TOKEN`
- [x] C4 In-memory transport tests for every tool + HTTP bearer test

## D. Admin
- [x] D1 `/packages/new` wizard; Packages → Create routes to it
- [x] D2 Pins editor: alias input, AGENTS.md toggle (single slot)
- [x] D3 Playwright: wizard end-to-end (A2), feedback (F1); use-cases updated

## E. Docs + verify
- [x] E1 OpenAPI: feedback endpoints, `/mcp`, `PackagePin` schema
- [x] E2 OpenSpec delta (this change)
- [x] `go test ./internal/catalog/... ./internal/mcpserver/ ./internal/repository/...`
- [x] `nuxt typecheck`, `eslint`, `playwright test packages.spec.ts artifact-detail.spec.ts`
- [x] Rebuild compose; verify wizard on :3001 and MCP `initialize` on :8090

## F. Preset `frontend-react-harness`
- [x] F1 `presets/frontend-react-harness/` as a Cursor plugin dir: AGENTS.md, 5 rules, 11 skills (orchestrator, sdlc-* ×6, stand-tester + docker runner, caveman scoped, qa-video + visual-parity from the base repo), 7 agents, mcp.json (github, jira via `docker --env-file ${HARNESS_SECRETS_DIR}`)
- [x] F2 Importer: cross-kind name clash (`skills/x` + `agents/x`) → `<prefix><kind>-x` with alias `x`; same-kind clash still an error
- [x] F3 `scripts/seed-frontend-react-harness.py` (`--check` dry run; import → approve → verify export) + `make seed-frontend-react-harness`
- [x] F4 Imported, approved, exported as cursor-plugin (42 files) and shown on :3001

## G. Tools as local commands (GitLab default)
- [x] G1 Model: `ToolContent.script_file/script/usage/env` (+ validation); exporter writes `tools/<file>` + generated `tools/env.example`; importer parses `tools/` headers (`tool:`/`usage:`/`env:`) and `env.example`; `.env*` never imported/exported; round-trip test
- [x] G2 Preset `tools/` (Node ≥18, self-contained, read `tools/.env` next to the file): `git-branch`, `git-push`, `gitlab-mr-create`, `gitlab-mr-comment` (note / diff line / `--upload`), `gitlab-mr-close`, `jira-my-issues`, `jira-issue` (fields from `JIRA_FIELDS`), `jira-comment`, `jira-transition` (by name, `--list`), `stand-health`; `tools/env.example`; preset `.gitignore` for `tools/.env`
- [x] G3 Rules: new `merge-request.mdc` (title, required sections, Draft, uploads, Jira link); `commits.mdc` forbids `.env*`, push only via `git-push`; `project-settings.mdc` → GitLab + `tools/.env`; `review.mdc` → MR line comments
- [x] G4 GitHub/MCP removed: `mcp.json` and `HARNESS_SECRETS_DIR` dropped; AGENTS.md, orchestrator, sdlc-analyst/devops/reviewer skills + agents, stand-tester (compose `env_file` = `tools/.env`, health via `stand-health`) rewritten to the commands
- [x] G5 Admin: script tool opens as source (`tools/<file>` + `tool.json`), typed form gains script fields; `artifact.content.editor.codeText`; Playwright test; use-cases updated
- [x] G6 Smoke: all 10 tools against a mock GitLab/Jira server; seed re-imported (28 artifacts), export `tools/` byte-identical to source
