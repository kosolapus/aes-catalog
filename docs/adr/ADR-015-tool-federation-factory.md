# ADR-015: Tool Federation Factory (E09)

## Status
Accepted

## Context
Agents previously had to configure many MCP servers locally. AES must act as a
single orchestration layer that federates builtins, scripts, repository
artifacts and external MCP servers through one gateway.

## Decision

1. Introduce **Tool Registry** service with a **Provider factory**
   (`internal/federation`) supporting extensible source kinds:
   `mcp_http`, `mcp_stdio` (future), `builtin`, `script`, `repository`.
2. Federated tools are exposed to agents as `{source_id}__{tool_name}`.
3. Admin REST + Nuxt UI manage sources, sync and health checks.
4. Gateway composes Projection/Repository tools with registry cache.

## Consequences

### Positive
- One MCP endpoint for agents; operators manage sources centrally.
- Factory pattern allows new provider kinds without gateway rewrites.

### Negative
- Additional service (registry) and DB tables to operate.
- External MCP latency adds to `tools/call` path.

## References
- [docs/user/en/tools/external-mcp-federation.md](../user/en/tools/external-mcp-federation.md)
- TRS §4.6 backend proxy

## Addendum: TDD contract for providers (2026-07)

Each `Provider` kind MUST have:
1. Unit tests with httptest fixtures (`mcp_http_test.go` for HTTP MCP).
2. Integration test covering sync → cached tools (where applicable).
3. Regression guard: mock MCP rejecting missing `Accept` or `Mcp-Session-Id`.

Sync failures from providers map to gRPC `FailedPrecondition`, not `Internal`,
so Admin REST/BFF surfaces structured errors and `last_error` on the source.
