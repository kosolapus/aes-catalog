# Authentication

The AES Gateway protects the MCP endpoint `/mcp` with API keys and (optionally) JWT. RBAC defines which MCP methods each role may use.

## Dev default

If `AES_GATEWAY_API_KEYS` is unset, Gateway uses an insecure dev key:

| Key | Role |
| :--- | :--- |
| `aes-dev` | `agent` |

```bash
curl -H "Authorization: Bearer aes-dev" http://localhost:8090/mcp ...
```

**Do not use `aes-dev` in production.**

## API keys

Format: comma-separated `key:role` pairs.

```bash
AES_GATEWAY_API_KEYS=aes-dev:agent,reviewer-key:reviewer,admin-key:admin
```

Supported headers:

```http
Authorization: Bearer <key>
X-API-Key: <key>
```

## Roles (RBAC)

| Role | Rank | MCP access |
| :--- | :--- | :--- |
| `agent` | 1 | `tools/list`, `tools/call`, `resources/*`, `initialize`, `ping` |
| `reviewer` | 2 | All `agent` + admin REST via reviewer key (Phase 1) |
| `admin` | 3 | Full access |

Hierarchy: `admin` ≥ `reviewer` ≥ `agent`. A reviewer key passes agent endpoints.

## JWT (optional)

Enable HS256 JWT:

```bash
AES_GATEWAY_JWT_SECRET=your-256-bit-secret
```

Token payload:

```json
{
  "role": "agent",
  "exp": 1735689600
}
```

```bash
curl -H "Authorization: Bearer <jwt>" http://localhost:8090/mcp ...
```

JWT-shaped tokens are not accepted as API keys when JWT secret is not configured.

## Helm / Kubernetes

```yaml
secrets:
  gatewayApiKeys: "prod-agent:agent,prod-reviewer:reviewer,prod-admin:admin"
```

External Secrets Operator (prod):

```yaml
secrets:
  existingSecret: aes-platform-secrets
```

## REST admin API

Admin UI and REST endpoints (`/api/v1/ontology/*`, `/api/v1/artifacts/*`, `/api/v1/reviews`, `/api/v1/audit/events`, `/api/v1/tool-sources/*`) in Phase 1 use the same API keys or JWT with `reviewer`/`admin` role.

Example:

```bash
curl -H "Authorization: Bearer admin-key" \
  http://localhost:8186/api/v1/tool-sources
```

## Federated MCP sources

External MCP servers registered in Registry may require their own API key in config:

```json
{
  "url": "https://external-mcp.example.com",
  "api_key": "external-secret"
}
```

Gateway proxies `{source_id}__{tool_name}` calls with credentials from Registry, not from the client request.

## Phase 4: OAuth2/OIDC

Admin UI supports pluggable auth providers (local password, OIDC/Keycloak SSO,
API key for automation). Dev/demo compose leaves auth disabled — no login page.

### Admin UI auth modes

| `NUXT_AES_AUTH_MODE` | Behavior |
| :--- | :--- |
| unset / `disabled` | Open access (default in local compose) |
| `required` | All routes except `/login` and auth APIs require session |
| `optional` | Session used when present; anonymous read allowed |

Enable providers via `NUXT_AES_AUTH_PROVIDERS` (comma-separated: `oidc`, `local`,
`api_key`) or by setting the corresponding env vars (OIDC issuer/audience, local
users hash, admin API keys).

### Keycloak setup (staging/prod)

1. Create realm `aes` and client `aes-admin-ui` (confidential or public + PKCE).
2. Set redirect URI: `https://<admin-host>/api/auth/oidc/callback`.
3. Map realm roles to Admin UI roles via token claims:
   - `admin` → full Admin UI access
   - `reviewer` → reviews, artifacts, sessions (no ontology write)
   - default / `agent` → read-only where allowed
4. Helm values (see `values-staging.yaml` / `values-prod.yaml`):

```yaml
admin:
  env:
    NUXT_AES_AUTH_MODE: required
    NUXT_AES_AUTH_PROVIDERS: oidc
    NUXT_PUBLIC_AUTH_ENABLED: "true"
    NUXT_AES_ADMIN_OIDC_ISSUER: https://keycloak.example/realms/aes
    NUXT_AES_ADMIN_OIDC_AUDIENCE: aes-platform
    NUXT_AES_ADMIN_OIDC_CLIENT_ID: aes-admin-ui
    # secrets: NUXT_AES_ADMIN_OIDC_CLIENT_SECRET, NUXT_AES_AUTH_SESSION_SECRET
```

Gateway MCP keys remain separate (`AES_GATEWAY_API_KEYS`); Admin UI session
forwards the OIDC `id_token` as Bearer to upstream REST when configured.

## Troubleshooting

| HTTP | Cause |
| :--- | :--- |
| 401 | Missing/invalid key or expired JWT |
| 403 | Valid key, insufficient role |
| 200 | Auth OK |

```bash
# verify key works
curl -sf -X POST http://localhost:8090/mcp \
  -H "Authorization: Bearer aes-dev" \
  -H "Content-Type: application/json" \
  -d '{"jsonrpc":"2.0","id":1,"method":"ping"}'
```

## References

- [ADR-010 Security](../../adr/ADR-010-security.md)
- [Configuration reference](../deployment/configuration-reference.md)
