# Cursor и IDE

Подключите Cursor (или другой MCP-совместимый IDE) к локальному AES Gateway вместо десятков отдельных MCP-серверов.

## Предварительные условия

1. Demo-стек запущен:

```bash
docker compose -f deploy/compose/docker-compose.yaml --profile demo up -d --build
./scripts/smoke-test.sh
make seed-tools
```

2. Gateway MCP доступен на порту **8090** (не `:8080` — там только health/metrics).

Проверьте перед настройкой Cursor:

```bash
# Streamable HTTP (рекомендуется — протокол 2025-03-26)
curl -sf -X POST http://localhost:8090/mcp \
  -H "Authorization: Bearer aes-dev" \
  -H "Accept: application/json, text/event-stream" \
  -H "Content-Type: application/json" \
  -d '{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-03-26"}}'
# ожидается: 200 JSON + заголовок Mcp-Session-Id

# синхронный JSON-RPC (curl, harness — без dual Accept)
curl -sf -X POST http://localhost:8090/mcp \
  -H "Authorization: Bearer aes-dev" \
  -H "Content-Type: application/json" \
  -d '{"jsonrpc":"2.0","id":1,"method":"ping"}'
```

Если `/mcp` возвращает `404` или `405`, пересоберите образ gateway:

```bash
docker compose -f deploy/compose/docker-compose.yaml --profile demo up -d --build gateway
```

### Статус транспорта

AES Gateway отдаёт **Streamable HTTP** (протокол MCP `2025-03-26`) на **`POST /mcp`**. Cursor и современные MCP-клиенты подключаются сюда напрямую. Устаревший HTTP+SSE (`GET /mcp/sse` + `POST /mcp/message`, протокол `2024-11-05`) сохранён для старых клиентов. Синхронный `POST /mcp` без dual `Accept` работает для curl и Go harness.

## Конфигурация Cursor

Cursor подключается через **Streamable HTTP** (предпочтительно) или legacy SSE. Используйте единый MCP endpoint:

| Область | Путь |
| :--- | :--- |
| Проект (рекомендуется для этого репо) | `.cursor/mcp.json` в корне репозитория |
| Глобальный | `~/.cursor/mcp.json` |

**Рекомендуется — локальный docker-compose (Streamable HTTP):**

```json
{
  "mcpServers": {
    "aes": {
      "url": "http://localhost:8090/mcp",
      "headers": {
        "Authorization": "Bearer aes-dev"
      }
    }
  }
}
```

Скопируйте из [`.cursor/mcp.json.example`](../../../../.cursor/mcp.json.example).

Альтернативный заголовок авторизации:

```json
{
  "mcpServers": {
    "aes": {
      "url": "http://localhost:8090/mcp",
      "headers": {
        "X-API-Key": "aes-dev"
      }
    }
  }
}
```

После сохранения перезапустите Cursor или обновите MCP-серверы в настройках. Проверьте **Output → MCP Logs**, если сервер не подключается.

## Проверка подключения

1. Откройте чат в режиме Cursor Agent.
2. Убедитесь, что сервер `aes` подключён.
3. Попросите агента вызвать tool `echo`:

   > Call the echo tool with `{"test": "cursor"}` and show the result.

4. В логах gateway должны появиться `tools/call`:

```bash
docker compose -f deploy/compose/docker-compose.yaml logs -f gateway
```

## Доступные tools

После `make seed-tools` агент видит baseline tools:

| Tool | Назначение |
| :--- | :--- |
| `echo` | Диагностика — возвращает переданные аргументы |
| `fetch` | Read-only HTTP GET (mock в dev) |
| `parse` | Парсинг json/xml/csv |
| `store` / `get_data` | In-memory KV (sandbox mock) |

Federated tools имеют префикс `{source_id}__`, например `github__create_issue`.

## Admin UI (опционально)

Для просмотра артефактов и очереди review:

```bash
docker compose -f deploy/compose/docker-compose.yaml \
  --profile demo,admin up -d
```

Admin UI: http://localhost:3001

## Удалённый Gateway (staging/prod)

Замените хост на Ingress и используйте production API key. Helm ingress маршрутизирует `/mcp` (prefix) на gateway port `8090`:

```json
{
  "mcpServers": {
    "aes-staging": {
      "url": "https://gateway.staging.example.com/mcp",
      "headers": {
        "Authorization": "Bearer <staging-agent-key>"
      }
    }
  }
}
```

TLS завершается на Ingress (см. [kubernetes-helm.md](../deployment/kubernetes-helm.md)). Не включайте compose override `docker-compose.mtls.yaml` для Cursor — он добавляет mTLS только между внутренними gRPC-сервисами; MCP `:8090` в dev остаётся plain HTTP.

## Legacy SSE (2024-11-05)

Старые клиенты могут использовать `http://localhost:8090/mcp/sse`. Новые интеграции должны использовать `/mcp`.

## Troubleshooting

| Проблема | Решение |
| :--- | :--- |
| Connection refused | Стек запущен? `docker compose -f deploy/compose/docker-compose.yaml --profile demo ps`; MCP — **8090**, не 8080 |
| 401 / `missing API key` | Добавьте `Authorization: Bearer aes-dev` (или `X-API-Key: aes-dev`); сверьте с `AES_GATEWAY_API_KEYS` в `.env` |
| `/mcp` → 404 | Пересоберите gateway: `docker compose ... up -d --build gateway` |
| Cursor зависает / нет tools | Используйте **`http://localhost:8090/mcp`** (Streamable HTTP), не sync-only режим curl |
| Пустой tools/list | Запустите `make seed-tools`; проверьте логи projection |
| Federated tools отсутствуют | Registry запущен? `curl localhost:8086/healthz` |
| Всё ещё не работает | Cursor **Output → MCP Logs**; логи gateway: `docker compose ... logs -f gateway` |

## Дальше

- [Локальная разработка](local-development.md) — тесты без IDE
- [External MCP federation](../tools/external-mcp-federation.md) — подключение внешних серверов
- [Аутентификация](authentication.md) — роли и JWT
