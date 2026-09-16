# Аутентификация

Gateway AES защищает MCP endpoint `/mcp` через API keys и (опционально) JWT. RBAC определяет, какие MCP methods доступны каждой роли.

## Dev default

Если `AES_GATEWAY_API_KEYS` не задан, Gateway использует небезопасный dev-ключ:

| Key | Role |
| :--- | :--- |
| `aes-dev` | `agent` |

```bash
curl -H "Authorization: Bearer aes-dev" http://localhost:8090/mcp ...
```

**Не используйте `aes-dev` в production.**

## API keys

Формат: comma-separated `key:role` pairs.

```bash
AES_GATEWAY_API_KEYS=aes-dev:agent,reviewer-key:reviewer,admin-key:admin
```

Поддерживаемые заголовки:

```http
Authorization: Bearer <key>
X-API-Key: <key>
```

## Роли (RBAC)

| Role | Rank | MCP access |
| :--- | :--- | :--- |
| `agent` | 1 | `tools/list`, `tools/call`, `resources/*`, `initialize`, `ping` |
| `reviewer` | 2 | Всё `agent` + admin REST через reviewer key (Phase 1) |
| `admin` | 3 | Полный доступ |

Иерархия: `admin` ≥ `reviewer` ≥ `agent`. Reviewer key проходит на agent endpoints.

## JWT (опционально)

Включите HS256 JWT:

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

JWT-shaped tokens не принимаются как API keys, если JWT secret не настроен.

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

Admin UI и REST endpoints (`/api/v1/ontology/*`, `/api/v1/artifacts/*`, `/api/v1/reviews`, `/api/v1/audit/events`, `/api/v1/tool-sources/*`) в Phase 1 используют те же API keys или JWT с ролью `reviewer`/`admin`.

Пример:

```bash
curl -H "Authorization: Bearer admin-key" \
  http://localhost:8186/api/v1/tool-sources
```

## Federated MCP sources

Внешние MCP-серверы, зарегистрированные в Registry, могут требовать собственный API key в config:

```json
{
  "url": "https://external-mcp.example.com",
  "api_key": "external-secret"
}
```

Gateway проксирует вызовы `{source_id}__{tool_name}` с credentials из Registry, не из клиентского запроса.

## Phase 4: OAuth2/OIDC

Целевая схема — Keycloak/OIDC для Admin UI и reviewer flows. Закрытие: [ADR-013 §10](../../adr/ADR-013-implementation-closure.md) (Wave 4).

## Troubleshooting

| HTTP | Причина |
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

## Ссылки

- [ADR-010 Security](../../adr/ADR-010-security.md)
- [Configuration reference](../deployment/configuration-reference.md)
