# Развёртывание: Kubernetes / Helm

Production- и staging-развёртывание выполняется Helm-чартом `deploy/helm/aes-platform`. Чарт разворачивает все AES-сервисы, опционально in-cluster инфраструктуру и pre-upgrade Job миграций.

## Требования

- Kubernetes 1.28+
- Helm 3.12+
- (staging/prod) cert-manager для mTLS
- (prod) Managed Kafka, PostgreSQL, Redis — `infra.enabled: false`

## Быстрый старт (staging)

```bash
helm upgrade --install aes deploy/helm/aes-platform \
  -n aes --create-namespace \
  -f deploy/helm/aes-platform/values-staging.yaml

kubectl -n aes rollout status deploy/aes-gateway
kubectl -n aes get pods
```

## Overlay-файлы

| Файл | Назначение |
| :--- | :--- |
| `values.yaml` | Базовые defaults (staging-like) |
| `values-staging.yaml` | mTLS, K8s sandbox, NetworkPolicy |
| `values-prod.yaml` | HPA 3→20, external secrets, prod Kafka/PG |
| `values-kind.yaml` | Локальный kind-кластер для e2e |

## kind e2e (локально)

```bash
AES_KIND_TESTS=1 go test -count=1 -timeout 15m \
  -run 'TestHelmInstall|TestRollingUpdate' ./tests/deploy/ -v
```

## Миграции БД

Job `aes-migrate` запускается как Helm hook `pre-install` / `pre-upgrade`. При ошибке миграции release откатывается — исправьте SQL и повторите upgrade.

```bash
kubectl -n aes logs job/aes-migrate
```

## Доступ к MCP Gateway

Внутри кластера gateway слушает MCP на порту `:8090`. Для внешних агентов включите Ingress:

```yaml
# values-staging.yaml (фрагмент)
ingress:
  enabled: true
  className: nginx
  host: gateway.example.com
  tls:
    enabled: true
    secretName: aes-gateway-mcp-tls
```

Port-forward для локальной отладки:

```bash
kubectl -n aes port-forward svc/aes-gateway 8090:8090
curl -s -X POST http://localhost:8090/mcp \
  -H "Authorization: Bearer aes-dev" \
  -H "Content-Type: application/json" \
  -d '{"jsonrpc":"2.0","id":1,"method":"ping"}'
```

## Секреты и API keys

```yaml
secrets:
  existingSecret: aes-platform-secrets   # prod: External Secrets Operator
  gatewayApiKeys: "demo-key:agent,admin-key:admin"
  pgDsn: postgres://aes:***@aes-postgres:5432/aes?sslmode=disable
```

Gateway читает `AES_GATEWAY_API_KEYS` из Secret. Без настройки в dev используется fallback `aes-dev:agent`.

## Масштабирование

| Сервис | HPA (prod) | Сигнал |
| :--- | :--- | :--- |
| gateway | 3→20 replicas | CPU > 70% |
| projection | 1→5 | CPU, p99 latency |
| interceptor | 1→5 | CPU (Kafka lag — через KEDA) |

```bash
kubectl -n aes get hpa
kubectl -n aes top pods
```

## Rollback

```bash
helm -n aes history aes
helm -n aes rollback aes <REVISION>
kubectl -n aes rollout status deploy/aes-gateway
```

SQL-миграции forward-only; откат кода безопасен, т.к. миграции additive.

## Sandbox validation

В Helm `AES_VALIDATION_SANDBOX_MODE=k8s`. Validation создаёт изолированные Job с образом `sandbox.image`. RBAC для sandbox включён через `rbac.validationSandbox.enabled`.

## In-cluster infra (dev/kind)

```yaml
infra:
  enabled: true   # Kafka KRaft, pgvector PG, Redis, MinIO, Schema Registry
```

Для prod установите `infra.enabled: false` и укажите managed endpoints в `config.*`.

## Следующие шаги

- [Configuration reference](configuration-reference.md)
- [Observability](observability.md)
- [Authentication](../agents/authentication.md)

## Ссылки

- [runbook.md §1–2](../../runbook.md) — deploy и rollback
- [ADR-007](../../adr/ADR-007-deployment-strategy.md) — стратегия развёртывания
