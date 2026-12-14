# Быстрый старт

Adaptive Execution Space (AES) — платформа оркестрации инструментов для LLM-агентов. Агент подключается к **одному** MCP Gateway вместо десятков отдельных MCP-серверов.

## Минимальный запуск (Docker Compose)

```bash
cp deploy/compose/.env.example deploy/compose/.env
docker compose -f deploy/compose/docker-compose.yaml --profile demo up -d --build
./scripts/smoke-test.sh
make seed-tools
```

После успешного smoke-test:

| Сервис | URL | Назначение |
| :--- | :--- | :--- |
| MCP Gateway | http://localhost:8090/mcp | Точка входа для агентов |
| Ontology REST | http://localhost:8081/api/v1/ontology/ | Админ: схемы сущностей |
| Repository REST | http://localhost:8182/api/v1/artifacts | Просмотр артефактов |
| Validation REST | http://localhost:8085/api/v1/reviews | Очередь human review |
| Tool Registry REST | http://localhost:8086/api/v1/tool-sources | Внешние источники тулов |
| Admin UI | http://localhost:3001 | Веб-консоль оператора |
| Grafana | http://localhost:3000 | Метрики (profile `observability`) |

## Первый вызов MCP

```bash
curl -s -X POST http://localhost:8090/mcp \
  -H "Authorization: Bearer aes-dev" \
  -H "Content-Type: application/json" \
  -d '{"jsonrpc":"2.0","id":1,"method":"tools/list","params":{}}'
```

## Следующие шаги

1. [Подключение Cursor](agents/cursor-and-ide.md)
2. [Развёртывание в Kubernetes](deployment/kubernetes-helm.md)
3. [Федерация внешних MCP](tools/external-mcp-federation.md)
4. [Обзор архитектуры](02-architecture-overview.md)

## Ссылки

- Техническая спецификация: [TRS-AES-v2.md](../../trs/TRS-AES-v2.md)
- Операционный runbook: [runbook.md](../../runbook.md)
