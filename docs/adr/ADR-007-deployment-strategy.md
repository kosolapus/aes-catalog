# ADR-007: Стратегия развертывания

## Status
Accepted

## Context
AES должна развертываться в различных средах:
- **Local dev:** быстрый старт для разработчиков.
- **CI/E2E:** автоматизированное тестирование полного стека.
- **Staging/Prod:** Kubernetes с HA, autoscaling, secrets management.

Требования:
- Одинаковые Docker-образы для всех сред (build once, deploy anywhere).
- Конфигурация через env vars (12-factor).
- Health/readiness probes для K8s.
- Время поднятия dev-стека ≤ 5 min.

## Decision

### 1. Docker (per-service images)

```
deploy/docker/
├── Dockerfile.ontology      # multi-stage: golang:1.22-alpine → distroless/static
├── Dockerfile.repository
├── Dockerfile.gateway
├── Dockerfile.projection
├── Dockerfile.interceptor
├── Dockerfile.validation
└── Dockerfile.migrate       # DB migrations runner
```

- Base: `golang:1.22-alpine` (build) → `gcr.io/distroless/static-debian12` (runtime).
- Non-root user (UID 65532).
- `HEALTHCHECK CMD /app/healthcheck` or `wget -qO- http://localhost:8080/healthz`.
- Labels: `org.opencontainers.image.source`, version, git sha.

### 2. docker-compose

```
deploy/compose/
├── docker-compose.yaml          # base (infra services)
├── docker-compose.dev.yaml      # override: hot-reload, debug ports
├── docker-compose.demo.yaml     # override: production-like config
└── .env.example
```

| Profile | Command | Services |
| :--- | :--- | :--- |
| `infra` | `docker compose --profile infra up` | Kafka, PG, MinIO, Redis, Schema Registry |
| `dev` | `docker compose --profile dev up` | infra + all aes-services (volume mounts) |
| `demo` | `docker compose --profile demo up` | infra + all aes-services (built images) |

Infra services use official images with pinned versions.

### 3. Helm Chart

Wave 7 migrated the flat single-chart layout to an **umbrella chart with service
subcharts** and **External Secrets Operator (ESO)** integration for production.

```
deploy/helm/
├── aes-common/                  # library chart: shared Deployment/Service templates
└── aes-platform/                # umbrella chart
    ├── Chart.yaml               # dependencies + conditions (ontology.enabled, …)
    ├── values.yaml              # global + per-service keys
    ├── values-dev.yaml
    ├── values-staging.yaml
    ├── values-prod.yaml         # externalSecrets.enabled: true
    ├── values-kind.yaml
    ├── charts/                  # packaged subcharts (helm dependency build)
    │   ├── ontology/
    │   ├── repository/
    │   ├── gateway/
    │   ├── projection/
    │   ├── interceptor/
    │   ├── validation/
    │   ├── registry/
    │   └── telemetry/
    ├── test-values/subcharts/   # standalone install values for CI
    └── templates/               # platform resources only
        ├── _helpers.tpl
        ├── admin.yaml           # optional admin BFF (not a subchart)
        ├── externalsecrets.yaml # ExternalSecret → K8s Secret (prod)
        ├── infra.yaml           # dev/demo in-cluster Kafka/PG/Redis/MinIO
        ├── secrets.yaml         # inline Secret when ESO disabled
        ├── certificates.yaml    # cert-manager mTLS
        ├── migrate-job.yaml
        ├── ingress.yaml
        ├── networkpolicy.yaml
        ├── rbac-validation.yaml
        └── serviceaccount.yaml
```

Each **service subchart** renders Deployment, Service and optional HPA via the
`aes-common` library chart. Platform-wide config lives under `global:` in
`values.yaml` and is passed automatically to subcharts. Per-service overrides
use top-level keys (`ontology:`, `repository:`, …) instead of the legacy
`services:` map.

#### Migration path (flat chart → umbrella)

| Step | Action |
| :--- | :--- |
| 1 | Run `helm dependency build` in each subchart, then in `aes-platform`. |
| 2 | Replace `services.<name>` values with top-level `<name>:` keys; mirror shared keys under `global:`. |
| 3 | Keep parent `templates/` for infra, secrets/ESO, cert-manager, migrate hook, ingress, RBAC, NetworkPolicy. |
| 4 | Remove monolithic `templates/services.yaml`; workloads move into subcharts. |
| 5 | Pin prod secrets via `externalSecrets.enabled: true` and `secrets.existingSecret`; disable inline `secrets.yaml`. |
| 6 | Validate with `helm lint`, `helm template -f values-<env>.yaml`, `TestHelmSubchartInstall`, `TestExternalSecretsSync`. |

Existing releases upgrade in place: resource names stay `{release}-{service}` so
`helm upgrade` performs a rolling update without orphan Deployments.

#### External Secrets (production)

When `externalSecrets.enabled: true` (`values-prod.yaml`), the chart renders an
`ExternalSecret` that syncs PG DSN, Kafka SASL, OIDC issuer/audience, Slack
webhook and Jira credentials into the target Kubernetes Secret referenced by
`secrets.existingSecret`. Staging/dev continue to use inline `secrets.yaml` or
pre-provisioned secrets.

Each subchart includes: Deployment, Service, HPA (where applicable). Parent
templates cover ServiceAccount, NetworkPolicy, and optional in-cluster infra.

### 4. Configuration Matrix

| Parameter | dev (compose) | staging (helm) | prod (helm) |
| :--- | :--- | :--- | :--- |
| `AES_LOG_LEVEL` | debug | info | warn |
| `AES_KAFKA_BROKERS` | kafka:9092 | strimzi:9092 | strimzi:9092 |
| `AES_PG_DSN` | compose env | K8s Secret | External Secrets |
| `AES_REDIS_ADDR` | redis:6379 | redis-master:6379 | redis-cluster |
| Replicas | 1 | 2 | 3+ (HPA) |
| mTLS | disabled | enabled | enabled |

## Consequences

### Positive
- Build once, deploy anywhere — same image in compose and K8s.
- Profiles enable fast dev startup without prod complexity.
- Helm values matrix documents config differences across environments.
- Subcharts allow independent versioning of services.

### Negative
- Three deployment artifacts to maintain (Dockerfile × 6, compose, helm).
- docker-compose Kafka is heavy for local dev (~2GB RAM).
- Helm umbrella chart complexity for initial setup.

## Alternatives Considered

| Альтернатива | Причина отклонения |
| :--- | :--- |
| All-in-one binary + compose only | Deferred (ADR-001); no K8s path |
| Kustomize instead of Helm | Helm better for subchart composition and values matrix |
| Podman compose | Docker compose more universal for team |

## References
- [TRS-AES-v2.md §8](../trs/TRS-AES-v2.md)
- [E07-deployment.md](../plan/epics/E07-deployment.md)

## Review History

| Дата | Автор | Изменение |
| :--- | :--- | :--- |
| 2026-07-03 | AES Team | Wave 7: flat chart → umbrella subcharts + ESO (ADR-013 §2–3) |
