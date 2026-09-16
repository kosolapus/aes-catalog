# AES User Documentation / Пользовательская документация

| Language | Index |
| :--- | :--- |
| **English** | [en/01-getting-started.md](en/01-getting-started.md) |
| **Русский** | [ru/01-getting-started.md](ru/01-getting-started.md) |

## Topics / Темы

| Topic | EN | RU |
| :--- | :--- | :--- |
| Getting started | [en/01-getting-started.md](en/01-getting-started.md) | [ru/01-getting-started.md](ru/01-getting-started.md) |
| Architecture overview | [en/02-architecture-overview.md](en/02-architecture-overview.md) | [ru/02-architecture-overview.md](ru/02-architecture-overview.md) |
| Docker Compose | [en/deployment/docker-compose.md](en/deployment/docker-compose.md) | [ru/deployment/docker-compose.md](ru/deployment/docker-compose.md) |
| Kubernetes / Helm | [en/deployment/kubernetes-helm.md](en/deployment/kubernetes-helm.md) | [ru/deployment/kubernetes-helm.md](ru/deployment/kubernetes-helm.md) |
| Configuration reference | [en/deployment/configuration-reference.md](en/deployment/configuration-reference.md) | [ru/deployment/configuration-reference.md](ru/deployment/configuration-reference.md) |
| Observability | [en/deployment/observability.md](en/deployment/observability.md) | [ru/deployment/observability.md](ru/deployment/observability.md) |
| Agent overview | [en/agents/overview.md](en/agents/overview.md) | [ru/agents/overview.md](ru/agents/overview.md) |
| Cursor & IDE | [en/agents/cursor-and-ide.md](en/agents/cursor-and-ide.md) | [ru/agents/cursor-and-ide.md](ru/agents/cursor-and-ide.md) |
| Local development | [en/agents/local-development.md](en/agents/local-development.md) | [ru/agents/local-development.md](ru/agents/local-development.md) |
| Remote agents | [en/agents/remote-agents.md](en/agents/remote-agents.md) | [ru/agents/remote-agents.md](ru/agents/remote-agents.md) |
| Authentication | [en/agents/authentication.md](en/agents/authentication.md) | [ru/agents/authentication.md](ru/agents/authentication.md) |
| Tools overview | [en/tools/overview.md](en/tools/overview.md) | [ru/tools/overview.md](ru/tools/overview.md) |
| Static DSL tools | [en/tools/static-dsl-tools.md](en/tools/static-dsl-tools.md) | [ru/tools/static-dsl-tools.md](ru/tools/static-dsl-tools.md) |
| Builtins & scripts | [en/tools/builtins-and-scripts.md](en/tools/builtins-and-scripts.md) | [ru/tools/builtins-and-scripts.md](ru/tools/builtins-and-scripts.md) |
| External MCP federation | [en/tools/external-mcp-federation.md](en/tools/external-mcp-federation.md) | [ru/tools/external-mcp-federation.md](ru/tools/external-mcp-federation.md) |
| Skills, routines, reflexes | [en/tools/skills-routines-reflexes.md](en/tools/skills-routines-reflexes.md) | [ru/tools/skills-routines-reflexes.md](ru/tools/skills-routines-reflexes.md) |
| Seeding & evolution | [en/tools/seeding-and-evolution.md](en/tools/seeding-and-evolution.md) | [ru/tools/seeding-and-evolution.md](ru/tools/seeding-and-evolution.md) |

## Admin UI

The web console lives at `web/admin/` and is served on port **3001** as part of the `demo` / `dev` compose profiles.

## OpenAPI

REST contracts for the Admin UI: [openapi.yaml](openapi.yaml) (generated via `make openapi`).
