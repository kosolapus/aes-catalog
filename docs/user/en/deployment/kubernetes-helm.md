# Deployment: Kubernetes / Helm

Production and staging deployments use the Helm chart at `deploy/helm/aes-platform`. The chart deploys all AES services, optional in-cluster infrastructure, and a pre-upgrade migration Job.

## Requirements

- Kubernetes 1.28+
- Helm 3.12+
- (staging/prod) cert-manager for mTLS
- (prod) Managed Kafka, PostgreSQL, Redis — set `infra.enabled: false`

## Quick start (staging)

```bash
helm upgrade --install aes deploy/helm/aes-platform \
  -n aes --create-namespace \
  -f deploy/helm/aes-platform/values-staging.yaml

kubectl -n aes rollout status deploy/aes-gateway
kubectl -n aes get pods
```

## Value overlays

| File | Purpose |
| :--- | :--- |
| `values.yaml` | Base defaults (staging-like) |
| `values-staging.yaml` | mTLS, K8s sandbox, NetworkPolicy |
| `values-prod.yaml` | HPA 3→20, external secrets, prod Kafka/PG |
| `values-kind.yaml` | Local kind cluster for e2e |

## kind e2e (local)

```bash
AES_KIND_TESTS=1 go test -count=1 -timeout 15m \
  -run 'TestHelmInstall|TestRollingUpdate' ./tests/deploy/ -v
```

## Database migrations

The `aes-migrate` Job runs as a Helm `pre-install` / `pre-upgrade` hook. If migration fails, the release is aborted — fix the SQL and retry the upgrade.

```bash
kubectl -n aes logs job/aes-migrate
```

## MCP Gateway access

Inside the cluster, gateway listens for MCP on port `:8090`. For external agents, enable Ingress:

```yaml
# values-staging.yaml (fragment)
ingress:
  enabled: true
  className: nginx
  host: gateway.example.com
  tls:
    enabled: true
    secretName: aes-gateway-mcp-tls
```

Port-forward for local debugging:

```bash
kubectl -n aes port-forward svc/aes-gateway 8090:8090
curl -s -X POST http://localhost:8090/mcp \
  -H "Authorization: Bearer aes-dev" \
  -H "Content-Type: application/json" \
  -d '{"jsonrpc":"2.0","id":1,"method":"ping"}'
```

## Secrets and API keys

```yaml
secrets:
  existingSecret: aes-platform-secrets   # prod: External Secrets Operator
  gatewayApiKeys: "demo-key:agent,admin-key:admin"
  pgDsn: postgres://aes:***@aes-postgres:5432/aes?sslmode=disable
```

Gateway reads `AES_GATEWAY_API_KEYS` from the Secret. Without configuration in dev, the fallback is `aes-dev:agent`.

## Scaling

| Service | HPA (prod) | Signal |
| :--- | :--- | :--- |
| gateway | 3→20 replicas | CPU > 70% |
| projection | 1→5 | CPU, p99 latency |
| interceptor | 1→5 | CPU (Kafka lag via KEDA) |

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

SQL migrations are forward-only; code rollback is safe because migrations are additive.

## Sandbox validation

In Helm, `AES_VALIDATION_SANDBOX_MODE=k8s`. Validation creates isolated Jobs using `sandbox.image`. Sandbox RBAC is enabled via `rbac.validationSandbox.enabled`.

## In-cluster infra (dev/kind)

```yaml
infra:
  enabled: true   # Kafka KRaft, pgvector PG, Redis, MinIO, Schema Registry
```

For prod, set `infra.enabled: false` and point `config.*` at managed endpoints.

## Next steps

- [Configuration reference](configuration-reference.md)
- [Observability](observability.md)
- [Authentication](../agents/authentication.md)

## References

- [runbook.md §1–2](../../runbook.md) — deploy and rollback
- [ADR-007](../../adr/ADR-007-deployment-strategy.md) — deployment strategy
