# Развёртывание: Docker Compose

Локальный и demo-стек AES описан в `deploy/compose/docker-compose.yaml`. Профили позволяют поднимать только нужные компоненты.

## Профили

| Профиль | Сервисы |
| :--- | :--- |
| `infra` | Kafka, Schema Registry, PostgreSQL, Redis, MinIO |
| `demo` | Все AES-сервисы + migrate + **Admin UI** (поверх `infra`) |
| `dev` | То же, что `demo`, плюс hot-reload gateway через `docker-compose.dev.yaml` |
| `observability` | Prometheus `:9099`, Grafana `:3000` |
| `experiment` | OpenAI-compatible `experiment-agent` `:8095` |

## Demo-стек (включая Admin UI)

```bash
cp deploy/compose/.env.example deploy/compose/.env
docker compose -f deploy/compose/docker-compose.yaml --profile demo up -d --build
./scripts/smoke-test.sh
make seed-tools
```

Admin UI поднимается автоматически на **http://localhost:3001** (отдельный профиль не нужен).

| Компонент | URL |
| :--- | :--- |
| Admin UI | http://localhost:3001 |
| MCP Gateway | http://localhost:8090/mcp |
| Ontology REST | http://localhost:8181/api/v1/ontology/ |
| Artifacts REST | http://localhost:8182/api/v1/artifacts |
| Reviews REST | http://localhost:8185/api/v1/reviews |
| Tool Registry REST | http://localhost:8186/api/v1/tool-sources |
| Tool Registry health | http://localhost:8086/healthz |

У Admin UI нет встроенного логина в demo-стеке; ограничивайте доступ сетью (VPN, только `localhost`) или auth на ingress в production.

## Полный стек с мониторингом

```bash
docker compose -f deploy/compose/docker-compose.yaml \
  --profile demo,observability up -d --build
```

| Компонент | URL |
| :--- | :--- |
| Grafana | http://localhost:3000 (anonymous admin) |
| Prometheus | http://localhost:9099 |

## Dev-профиль (hot-reload gateway)

```bash
make compose-dev
# или
docker compose -f deploy/compose/docker-compose.yaml \
  -f deploy/compose/docker-compose.dev.yaml --profile dev up -d --build
```

## Порты сервисов (host)

| Сервис | Health | REST / MCP |
| :--- | :--- | :--- |
| gateway | 8080 | MCP 8090 |
| ontology | 8081 | REST 8181 |
| repository | 8082 | REST 8182 |
| projection | 8083 | gRPC 9093 |
| interceptor | 8084 | — |
| validation | 8085 | REST 8185 |
| registry | 8086 | REST 8186 |
| admin | — | UI 3001 |

## Сброс demo-стека

```bash
docker compose -f deploy/compose/docker-compose.yaml --profile demo down -v
docker compose -f deploy/compose/docker-compose.yaml --profile demo up -d --build
```

См. также [configuration-reference.md](configuration-reference.md) и [observability.md](observability.md).
