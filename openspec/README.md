# OpenSpec (normative)

Living requirements: [`specs/`](specs/).

Archived changes:
- [`changes/archive/2026-09-16-slim-catalog-pivot/`](changes/archive/2026-09-16-slim-catalog-pivot/) — cut to catalog
- [`changes/archive/2026-09-16-catalog-collections-export/`](changes/archive/2026-09-16-catalog-collections-export/) — collections, Package, Cursor export

Open changes:
- [`changes/2026-09-17-harness-plugin-roundtrip/`](changes/2026-09-17-harness-plugin-roundtrip/) — Cursor plugin standard, import, round-trip, source editing
- [`changes/2026-09-18-package-wizard-mcp-feedback/`](changes/2026-09-18-package-wizard-mcp-feedback/) — package wizard, pin alias + AGENTS.md, agent MCP, ratings/comments
- [`changes/2026-12-14-project-manifest-registry/`](changes/2026-12-14-project-manifest-registry/) — AES as registry; project manifest + lock in the project repo, `aes` CLI, revisions, releases, check

Export a package (Cursor plugin) or a whole role (multi-plugin repo) locally:

```bash
AES_PG_DSN='postgres://aes:aes@localhost:5432/aes?sslmode=disable' \
  go run ./cmd/export-package -name <package> -out ./out
AES_PG_DSN='postgres://aes:aes@localhost:5432/aes?sslmode=disable' \
  go run ./cmd/export-package -ref role.ai-sdlc -out ./out
```

Connect a coding agent to the catalog over MCP (repository publishes `/mcp` on `:8090` in compose;
token `AES_MCP_TOKEN`, default `aes-dev`):

```json
{ "mcpServers": { "aes": { "url": "http://localhost:8090/mcp", "headers": { "Authorization": "Bearer aes-dev" } } } }
```

Tools: `catalog_search`, `artifact_get`, `package_assess`, `package_add_pins`, `package_update_pin`,
`package_remove_pins`, `artifact_create`, `artifact_update`, `artifact_rate`, `artifact_comment`.
Agent writes land as drafts; approve them in Admin.

