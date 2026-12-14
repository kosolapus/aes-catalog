# AES Admin UI

Nuxt 4 operator console for the AES platform. The admin app is a BFF (Backend-for-Frontend) that proxies authenticated requests to AES microservices.

## Features

- **Dashboard** — product KPIs, alerts, recent sessions
- **Sessions** — trace timeline, agent events, evolution rail
- **Artifacts & reviews** — lifecycle, provenance, validation verdicts
- **Ontology** — entity types, JSON schema editor, relations
- **Tool sources** — MCP HTTP/STDIO and script federation, sync & health checks
- **Audit log** — validation and federation events
- **Experiments** — benchmark report browser and arm comparison

## Prerequisites

- Node.js 20+
- pnpm 9+
- Running AES stack (see repo root `Makefile` / `deploy/compose`)

## Setup

```bash
cd web/admin
pnpm install
cp ../deploy/compose/.env.example .env   # optional — configure backend URLs
```

Environment variables (via `nuxt.config.ts` runtime config):

| Variable | Default | Service |
|----------|---------|---------|
| `AES_ONTOLOGY_URL` | `http://localhost:8181` | Ontology |
| `AES_REPOSITORY_URL` | `http://localhost:8182` | Repository |
| `AES_VALIDATION_URL` | `http://localhost:8185` | Validation / audit |
| `AES_REGISTRY_URL` | `http://localhost:8186` | Tool registry |
| `AES_TELEMETRY_URL` | `http://localhost:8187` | Telemetry / sessions |

Auth (optional): `AES_ADMIN_API_KEYS`, `AES_ADMIN_OIDC_ISSUER`, `AES_ADMIN_OIDC_AUDIENCE`.

## Development

```bash
pnpm dev
```

Open [http://localhost:3000](http://localhost:3000).

## Production

```bash
pnpm build
pnpm preview
```

Docker: see `deploy/docker/Dockerfile.admin` and Helm subchart `deploy/helm/aes-platform/templates/admin.yaml`.

## Project structure

```
app/
  components/features/   # Domain UI (dashboard, sessions, artifacts, …)
  composables/           # useAesApi, useAuth, useCursorPager, …
  layouts/admin.vue      # Shell with sidebar, command palette, auth chip
  pages/                 # File-based routes
server/
  api/                   # BFF proxy routes (do not call microservices from browser)
  auth/                  # Session / OIDC / API-key auth
i18n/locales/            # en.json, ru.json
```

## E2E tests (Playwright)

Operator use-case tests live in `e2e/pages/` (full suite) and `e2e/slices/` (W1–W6 vertical slices). See `.cursor/skills/admin-usecase-e2e/SKILL.md` and `use-cases.md`.

```bash
cd web/admin
pnpm e2e:install
pnpm e2e
```

Playwright starts Nuxt with `NUXT_E2E=1` (SSR off) so BFF routes are mocked in-browser. Override with `ADMIN_E2E_URL` to target a running dev server. Viewport screenshots land in `e2e/screenshots/`; HTML report in `e2e/report/index.html`.

## Keyboard shortcuts

| Shortcut | Action |
|----------|--------|
| `⌘K` / `Ctrl+K` | Command palette |
| `G` then `D` | Dashboard |
| `G` then `S` | Sessions |
| `G` then `A` | Artifacts |
| `G` then `O` | Ontology |
| `G` then `R` | Reviews |
| `G` then `T` | Tool sources |
| `G` then `U` | Audit |

## Related docs

- [User guide (EN)](../../docs/user/en/01-getting-started.md)
- [Deployment reference](../../docs/user/en/deployment/configuration-reference.md)
- [ADR-016 Telemetry & Admin UI v2](../../docs/adr/ADR-016-telemetry-read-model-admin-ui-v2.md)
