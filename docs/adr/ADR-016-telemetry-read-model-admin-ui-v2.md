# ADR-016: Telemetry Read Model + Admin UI v2

## Status
Accepted

## Context
Operators need full MCP session traces and platform KPIs in the Admin UI.
Trace events live in Kafka (`agent.trace.completed`, 30d retention) without a
queryable per-session read model. The existing Admin UI used global CSS overrides
and JSON dumps unsuitable for operational monitoring.

## Decision

### Telemetry read model
1. PostgreSQL tables `mcp_sessions`, `trace_events`, `session_feedback`,
   `evolution_events` (migration `000007`).
2. New **telemetry** service consumes Kafka topics and exposes gRPC + REST
   (`/api/v1/sessions/*`, `/api/v1/metrics/product`, artifact timeline).
3. Admin BFF proxies telemetry via `NUXT_AES_TELEMETRY_URL`.

### Admin UI v2 design principles
1. **Style hierarchy:** Nuxt UI primitives → `app.config.ts` theme tokens →
   scoped `<style>` in `app/features/**` only.
2. **No shared component CSS** in `main.css` (bootstrap: tailwind + `@nuxt/ui` only).
3. **No `:deep()` / `:global()`** in feature components.
4. Visual language inspired by:
   - [Competrace HR dashboard (Behance)](https://www.behance.net/gallery/250659141/Competrace-HR-Performance-Management-Platform?tracking_source=search_projects|dashboard+user+interface&l=9) — grouped sidebar, KPI cards, lifecycle rails.
   - [Connexio IoT dashboard (Dribbble)](https://dribbble.com/shots/26272468-Connexio-Smart-IoT-Dashboard-UI-Design) — session list health, event timeline, alert panel.
5. AES brand: primary green from `app.config.ts`, not reference palettes.

## Consequences

### Positive
- Operators inspect full session traces and evolution chains in one UI.
- Scoped feature modules reduce CSS coupling and theme drift.
- KPI dashboard aligns with TRS §7/§14 metrics.

### Negative
- Additional service and storage for trace_events (retention policy required).
- Backfill from Kafka optional for demo environments.

## References
- TRS-AES-v2 §4, §7, §14
- ADR-002 (Kafka topics), ADR-012 (projection caching KPIs)
