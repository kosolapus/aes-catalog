# Remote Agents

Remote and benchmark agents connect to the AES Gateway over HTTP(S) the same way local IDE clients do. The platform provides proxy services for external benchmark frameworks.

## Connection model

```
External benchmark          AES cluster
┌──────────────────┐       ┌─────────────────┐
│ Toolathlon /     │       │ experiment-agent│──▶ Gateway :8090/mcp
│ BFCL / τ-bench   │──────▶│ (OpenAI-compat) │
└──────────────────┘       └─────────────────┘
```

## experiment-agent

OpenAI-compatible proxy for hosted benchmarks (`experiment` profile):

```bash
docker compose -f deploy/compose/docker-compose.yaml \
  --profile demo --profile experiment up -d

curl -sf http://localhost:8095/healthz
```

| Env | Default | Purpose |
| :--- | :--- | :--- |
| `AES_EXPERIMENT_GATEWAY_URL` | `http://gateway:8090` | AES MCP Gateway |
| `AES_EXPERIMENT_API_KEY` | `aes-dev` | Gateway API key |
| `AES_EXPERIMENT_ARM` | `projected` | Arm A/B/C for A/B tests |
| `AES_EXPERIMENT_LLM_BASE_URL` | — | Upstream LLM endpoint |
| `AES_EXPERIMENT_LLM_API_KEY` | — | LLM credentials |

Benchmark scripts point the model endpoint at `http://localhost:8095/v1`.

## Kubernetes / Ingress

For production agents, expose MCP via Ingress:

```yaml
ingress:
  enabled: true
  host: gateway.prod.example.com
  tls:
    enabled: true
```

Client:

```bash
curl -s -X POST https://gateway.prod.example.com/mcp \
  -H "Authorization: Bearer <prod-agent-key>" \
  -H "Content-Type: application/json" \
  -d '{"jsonrpc":"2.0","id":1,"method":"tools/list","params":{}}'
```

## CI harness

Mock agent without LLM (deterministic):

```bash
make test-experiments-mock
```

LLM-backed experiments (opt-in, requires API key):

```bash
export AES_EXPERIMENT_LLM_API_KEY=sk-...
make test-experiments-llm
```

## Benchmark wrappers

| Benchmark | Command | Document |
| :--- | :--- | :--- |
| MCP-Atlas | `make experiment-mcp-atlas` | `experiments/mcp-atlas/` |
| BFCL | `make experiment-bfcl` | `experiments/bfcl/` |
| τ-bench | `make experiment-taubench` | `experiments/taubench/` |
| Toolathlon | `make experiment-toolathlon` | `experiments/toolathlon/` |

## mTLS and network policy

In staging/prod:

- gRPC between services uses mTLS (cert-manager)
- MCP Ingress uses TLS termination
- NetworkPolicy restricts gateway access to ingress controller and experiment pods

## Rate limiting and scaling

Gateway HPA scales 2→10 (staging) or 3→20 (prod) replicas on CPU. For high-load remote agents:

1. Increase `services.gateway.hpa.maxReplicas`
2. Monitor MCP latency on dashboard `AES / Gateway`
3. Ensure Kafka partitions ≥ interceptor replicas

## Next steps

- [Authentication](authentication.md) — production keys
- [Kubernetes / Helm](../deployment/kubernetes-helm.md) — Ingress setup
- [Experiments README](../../../experiments/README.md) — benchmark matrix
