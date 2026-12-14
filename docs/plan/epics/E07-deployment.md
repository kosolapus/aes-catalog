# E07 — Deployment & Distribution

| Поле | Значение |
| :--- | :--- |
| **Phase** | 1 (partial, infra in E00), 4 (full) |
| **Зависимости** | E00 (all services implemented) |
| **ADR** | [ADR-007](../adr/ADR-007-deployment-strategy.md) |
| **Оценка** | 2-3 недели |

## DoR Эпика

- [x] E00 Done (compose infra profile)
- [x] All service epics (E01-E06) Done or near Done
- [x] ADR-007 accepted

## AC Эпика

| # | Критерий | Тест |
| :--- | :--- | :--- |
| E07-AC-1 | Docker multi-stage build для каждого сервиса | CI: docker-build job |
| E07-AC-2 | docker-compose --profile demo up ≤ 5 min | smoke: TestComposeDemoStartup |
| E07-AC-3 | helm lint + helm template без ошибок | CI: helm-lint job |
| E07-AC-4 | helm install на staging values успешен | smoke: TestHelmInstall |
| E07-AC-5 | Все сервисы /healthz + /readyz после deploy | smoke: TestAllHealthChecks |
| E07-AC-6 | Trivy scan: 0 critical/high vulnerabilities | CI: trivy-scan job |
| E07-AC-7 | Rolling update Gateway без downtime | smoke: TestRollingUpdate |

---

## F01 — Docker Images

**Описание:** Multi-stage Dockerfiles для каждого сервиса.

### E07-F01-T01: Dockerfile template (multi-stage)

| Поле | Значение |
| :--- | :--- |
| **Оценка** | M |
| **DoR** | E00-F05 service skeletons |
| **TDD** | CI: `docker build -f deploy/docker/Dockerfile.ontology .` succeeds; image size < 30MB |
| **AC** | Template: golang:1.22-alpine → distroless/static; non-root; HEALTHCHECK |
| **Зависимости** | E00 |

### E07-F01-T02: Dockerfiles for all 6 services

| Поле | Значение |
| :--- | :--- |
| **Оценка** | M |
| **DoR** | T01 done |
| **TDD** | CI: build all 6 images; all pass Trivy scan |
| **AC** | Dockerfile.{ontology,repository,gateway,projection,interceptor,validation} |
| **Зависимости** | T01 |

### E07-F01-T03: Docker migrate image

| Поле | Значение |
| :--- | :--- |
| **Оценка** | S |
| **DoR** | E00-F04-T02 migrations |
| **TDD** | `docker run aes-migrate` applies all migrations |
| **AC** | Dockerfile.migrate; runs golang-migrate on startup |
| **Зависимости** | E00-F04-T02 |

---

## F02 — docker-compose Profiles

**Описание:** Compose profiles для dev, demo, infra.

### E07-F02-T01: Demo profile (production-like)

| Поле | Значение |
| :--- | :--- |
| **Оценка** | M |
| **DoR** | F01-T02 done |
| **TDD** | Smoke: `TestComposeDemoStartup` — up in ≤ 5min, all health checks pass |
| **AC** | docker-compose.demo.yaml: infra + all aes-services with built images, prod-like config |
| **Зависимости** | F01-T02 |

### E07-F02-T02: Dev profile (hot-reload)

| Поле | Значение |
| :--- | :--- |
| **Оценка** | M |
| **DoR** | F01-T02 done |
| **TDD** | Smoke: `TestComposeDevStartup`; volume mount changes reflected |
| **AC** | docker-compose.dev.yaml: volume mounts for source code; debug ports exposed |
| **Зависимости** | F01-T02 |

### E07-F02-T03: Smoke test script

| Поле | Значение |
| :--- | :--- |
| **Оценка** | M |
| **DoR** | F02-T01 done |
| **TDD** | Script: `scripts/smoke-test.sh` — health checks, MCP tools/list, basic flow |
| **AC** | Script exits 0 on success; checks all services + basic MCP interaction |
| **Зависимости** | F02-T01 |

---

## F03 — Helm Chart

**Описание:** Umbrella Helm chart с subcharts.

### E07-F03-T01: Umbrella chart scaffolding

| Поле | Значение |
| :--- | :--- |
| **Оценка** | M |
| **DoR** | ADR-007 helm structure |
| **TDD** | `helm lint deploy/helm/aes-platform` passes; `helm template` renders without errors |
| **AC** | Chart.yaml, values.yaml, _helpers.tpl, subchart references |
| **Зависимости** | ADR-007 |

### E07-F03-T02: Service subcharts (6 services)

| Поле | Значение |
| :--- | :--- |
| **Оценка** | L |
| **DoR** | T01 done; F01-T02 images |
| **TDD** | `helm template` for each subchart; Deployment, Service, ConfigMap rendered |
| **AC** | Each subchart: Deployment, Service, ConfigMap, ServiceAccount; resource limits |
| **Зависимости** | T01, F01-T02 |

### E07-F03-T03: Infra subchart (Kafka, PG, Redis, MinIO)

| Поле | Значение |
| :--- | :--- |
| **Оценка** | M |
| **DoR** | T01 done |
| **TDD** | `helm template` renders infra resources |
| **AC** | Subchart aes-infra: references to Strimzi (Kafka), Bitnami (PG, Redis), MinIO operator |
| **Зависимости** | T01 |

### E07-F03-T04: Values matrix (dev/staging/prod)

| Поле | Значение |
| :--- | :--- |
| **Оценка** | M |
| **DoR** | T02, T03 done |
| **TDD** | `helm template -f values-{env}.yaml` for each env; diff review |
| **AC** | values-dev.yaml, values-staging.yaml, values-prod.yaml; documented config differences |
| **Зависимости** | T02, T03 |

### E07-F03-T05: HPA, probes, secrets

| Поле | Значение |
| :--- | :--- |
| **Оценка** | M |
| **DoR** | T02 done |
| **TDD** | `helm template` includes HPA for gateway, projection, interceptor; probes on all |
| **AC** | HPA: gateway (CPU 70%), projection (CPU 70%), interceptor (Kafka lag); liveness/readiness probes |
| **Зависимости** | T02 |

---

## F04 — CI/CD Pipeline

**Описание:** Полный CI/CD pipeline для build, test, deploy.

### E07-F04-T01: Docker build + push in CI

| Поле | Значение |
| :--- | :--- |
| **Оценка** | M |
| **DoR** | F01 done |
| **TDD** | CI job builds and pushes images on tag/release |
| **AC** | GitHub Actions: build all images, push to registry, tag with git sha + semver |
| **Зависимости** | F01 |

### E07-F04-T02: Trivy vulnerability scanning

| Поле | Значение |
| :--- | :--- |
| **Оценка** | S |
| **DoR** | T01 done |
| **TDD** | CI: trivy scan job; fails on critical/high |
| **AC** | Trivy scans all images; 0 critical/high required for deploy |
| **Зависимости** | T01 |

### E07-F04-T03: Helm deploy job (staging)

| Поле | Значение |
| :--- | :--- |
| **Оценка** | M |
| **DoR** | F03 done |
| **TDD** | CI: helm upgrade --install on staging cluster |
| **AC** | Automated deploy to staging on merge to main; smoke test after deploy |
| **Зависимости** | F03, F02-T03 |

---

## F05 — Configuration & Secrets

### E07-F05-T01: Environment configuration matrix

| Поле | Значение |
| :--- | :--- |
| **Оценка** | S |
| **DoR** | ADR-007 config matrix |
| **TDD** | Doc review: all AES_* env vars documented |
| **AC** | `.env.example` with all vars; config documentation in README |
| **Зависимости** | ADR-007 |

### E07-F05-T02: K8s Secrets / External Secrets

| Поле | Значение |
| :--- | :--- |
| **Оценка** | M |
| **DoR** | F03 done |
| **TDD** | `helm template` renders Secret resources; no plaintext secrets in values |
| **AC** | Secrets for PG DSN, Kafka credentials, MinIO keys; External Secrets Operator template for prod |
| **Зависимости** | F03 |
