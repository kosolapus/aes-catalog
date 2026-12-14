# MCP for coding agents (new capability)

## ADDED Requirements

### Requirement: Endpoint and authentication
The repository MUST serve Model Context Protocol over Streamable HTTP at `/mcp`. Requests MUST carry `Authorization: Bearer <AES_REPOSITORY_MCP_TOKEN>`; a missing or wrong token yields 401 with `WWW-Authenticate`. When the token is not configured the endpoint MUST answer 503 and MUST NOT serve tools.

#### Scenario: Handshake
- GIVEN the token is `aes-dev`
- WHEN a client POSTs `initialize` with `Authorization: Bearer aes-dev`
- THEN the response is 200 with an `Mcp-Session-Id`

### Requirement: Assess applicability
Tool `package_assess` MUST accept a package (id or name), an optional list of atom identifiers (pin ids, artifact ids or names) and an optional task string, and return per atom: kind, description, `when_to_use` (globs / alwaysApply / delivery semantics), `export_path`, `exportable` (status allows export), rating, up to three recent comments and a body excerpt; identifiers that are not pinned MUST be listed as `unresolved`. A one-paragraph `summary` MUST state counts by kind, exportable count and average rating.

#### Scenario: Subset by id
- GIVEN package `frontend-harness` pins `vue-review` (s1) and `ts-strict` (r1)
- WHEN `package_assess` is called with `atoms: ["r1", "nope"]`
- THEN one assessment for `ts-strict` is returned and `unresolved` is `["nope"]`

### Requirement: Compose packages
Tools `package_add_pins`, `package_update_pin` and `package_remove_pins` MUST edit pins (kind inferred from the artifact; alias and `agents-md` role supported), re-validate the package content, append an actor-attributed changelog line, and save a new **draft** version. Nested packages MUST be refused. Removing an absent pin is a no-op.

#### Scenario: Add root instructions
- WHEN `package_add_pins` adds `{id: frontend-lead, alias: lead, role: agents-md}`
- THEN the package has an `agents-md` pin with alias `lead`, version bumps, status is `draft`
- AND the changelog contains `mcp:<client> added 1 pin(s)`

### Requirement: Edit atoms
`artifact_create` MUST create draft rules, skills, prompts (agent | command), MCP tools or empty packages with a valid plugin-name slug. `artifact_update` MUST replace body / description / front matter / delivery / tags, honour `bump` and `if_match` (content hash) and return the atom to `draft`; packages MUST be redirected to the `package_*` tools.

#### Scenario: Stale edit
- GIVEN `if_match` is not the current content hash
- WHEN `artifact_update` is called
- THEN the tool returns an error mentioning `if_match` and nothing is written

### Requirement: Feedback tools
`artifact_rate` (1..5, one score per actor, actor defaults to `mcp:<client name>`) and `artifact_comment` (pinned to the current version) MUST write through the feedback store and echo the aggregate / stored comment.
