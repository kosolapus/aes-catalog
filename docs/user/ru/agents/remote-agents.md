# Удалённые агенты

Удалённые и benchmark-агенты подключаются к AES Gateway по HTTP(S) так же, как локальные IDE-клиенты. Платформа предоставляет proxy-сервисы для внешних benchmark-фреймворков.

## Модель подключения

```
External benchmark          AES cluster
┌──────────────────┐       ┌─────────────────┐
│ Toolathlon /     │       │ experiment-agent│──▶ Gateway :8090/mcp
│ BFCL / τ-bench   │──────▶│ (OpenAI-compat) │
└──────────────────┘       └─────────────────┘
```

## experiment-agent

OpenAI-compatible proxy для hosted benchmarks (profile `experiment`):

```bash
docker compose -f deploy/compose/docker-compose.yaml \
  --profile demo --profile experiment up -d

curl -sf http://localhost:8095/healthz
```

| Env | Default | Назначение |
| :--- | :--- | :--- |
| `AES_EXPERIMENT_GATEWAY_URL` | `http://gateway:8090` | AES MCP Gateway |
| `AES_EXPERIMENT_API_KEY` | `aes-dev` | Gateway API key |
| `AES_EXPERIMENT_ARM` | `projected` | Arm A/B/C для A/B тестов |
| `AES_EXPERIMENT_LLM_BASE_URL` | — | Upstream LLM endpoint |
| `AES_EXPERIMENT_LLM_API_KEY` | — | LLM credentials |

Benchmark-скрипты указывают model endpoint на `http://localhost:8095/v1`.

## Kubernetes / Ingress

Для production-агентов expose MCP через Ingress:

```yaml
ingress:
  enabled: true
  host: gateway.prod.example.com
  tls:
    enabled: true
```

Клиент:

```bash
curl -s -X POST https://gateway.prod.example.com/mcp \
  -H "Authorization: Bearer <prod-agent-key>" \
  -H "Content-Type: application/json" \
  -d '{"jsonrpc":"2.0","id":1,"method":"tools/list","params":{}}'
```

## CI harness

Mock agent без LLM (deterministic):

```bash
make test-experiments-mock
```

LLM-backed experiments (opt-in, требует API key):

```bash
export AES_EXPERIMENT_LLM_API_KEY=sk-...
make test-experiments-llm
```

## Benchmark wrappers

| Benchmark | Команда | Документ |
| :--- | :--- | :--- |
| MCP-Atlas | `make experiment-mcp-atlas` | `experiments/mcp-atlas/` |
| BFCL | `make experiment-bfcl` | `experiments/bfcl/` |
| τ-bench | `make experiment-taubench` | `experiments/taubench/` |
| Toolathlon | `make experiment-toolathlon` | `experiments/toolathlon/` |

## mTLS и network policy

В staging/prod:

- gRPC между сервисами — mTLS (cert-manager)
- MCP Ingress — TLS termination
- NetworkPolicy ограничивает доступ к gateway только из ingress controller и experiment pods

## Rate limiting и масштабирование

Gateway HPA масштабирует 2→10 (staging) или 3→20 (prod) replicas по CPU. Для высоконагруженных remote agents:

1. Увеличить `services.gateway.hpa.maxReplicas`
2. Мониторить MCP latency на dashboard `AES / Gateway`
3. Убедиться, что Kafka partitions ≥ interceptor replicas

## Следующие шаги

- [Authentication](authentication.md) — production keys
- [Kubernetes / Helm](../deployment/kubernetes-helm.md) — Ingress setup
- [Experiments README](../../../experiments/README.md) — benchmark matrix
