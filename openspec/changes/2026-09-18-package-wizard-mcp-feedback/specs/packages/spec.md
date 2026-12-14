# Delta for Packages

## ADDED Requirements

### Requirement: Pin alias
A package pin MAY carry `alias`, the slug the atom takes inside this package's bundle. Aliases MUST match the Cursor plugin name grammar `^[a-z0-9][a-z0-9._-]*$`. An empty alias means the artifact's own slug. Two pins of the same kind MUST NOT resolve to the same bundle path.

#### Scenario: Aliased skill
- GIVEN pin `{kind: skill, id: dsc-review, alias: review}`
- WHEN the package is rendered as `cursor-plugin`
- THEN the file is `skills/review/SKILL.md` with `name: review` in its front matter

#### Scenario: Invalid alias
- WHEN a package is saved with `alias: "Bad Name"`
- THEN the content is rejected with an error naming the alias grammar

### Requirement: AGENTS.md pin role
A package MAY mark exactly one `prompt` pin with `role: agents-md`. That prompt renders as the bundle's root `AGENTS.md` (plain markdown, no front matter) instead of an agent or command file. A second `agents-md` pin or a non-prompt pin with the role MUST be rejected.

#### Scenario: Root instructions
- GIVEN a prompt `frontend-agents` pinned with `role: agents-md`
- WHEN the package is exported
- THEN `AGENTS.md` at the bundle root holds the prompt body
- AND `harness.lock` maps the pin to `["AGENTS.md"]`
- AND no `agents/frontend-agents.md` or `commands/frontend-agents.md` exists

#### Scenario: Two roots
- WHEN two pins carry `role: agents-md`
- THEN saving fails with "at most one is allowed"

### Requirement: Import keeps names and root instructions
Importing an archive with a root `AGENTS.md` MUST create a prompt `<package>-agents-md` pinned with `role: agents-md`. When a `prefix` renames atoms, each imported rule/skill/prompt pin MUST carry `alias` equal to its original file slug so re-export reproduces the archive.

#### Scenario: Prefixed round-trip
- GIVEN archive `skills/review/SKILL.md` imported with `prefix=dsc-`
- THEN atom `dsc-review` exists and the package pin is `{kind: skill, id: dsc-review, alias: review}`
- AND re-export yields `skills/review/SKILL.md`

#### Scenario: Skill and subagent share a name
- GIVEN archive `skills/sdlc-analyst/SKILL.md` and `agents/sdlc-analyst.md` imported with `prefix=fe-`
- THEN the skill is `fe-sdlc-analyst` and the agent is `fe-prompt-sdlc-analyst` (`<prefix><kind>-<name>`) with `alias: sdlc-analyst`
- AND re-export yields both `skills/sdlc-analyst/SKILL.md` and `agents/sdlc-analyst.md`
- AND two files of the **same** kind with one name still fail with "both import as"
