---
name: admin-usecase-e2e
description: >-
  Generate and maintain AES Admin Playwright E2E tests from operator use cases
  (traceability §10 E11 W1–W6, ADR-016, ADR-019). Use when adding admin pages,
  interactive controls, or fixing admin UI regressions.
---

# Admin use-case E2E

## When to use

- Adding or changing routes under `web/admin/app/pages/`
- Adding buttons, inputs, tabs, or links in admin UI
- Writing or fixing Playwright tests in `web/admin/e2e/`

## Source of truth

Read [use-cases.md](use-cases.md) for per-route operator semantics. Do **not** assert CSS classes, internal state, or API wiring — assert **what the operator sees and can do**.

References: `docs/plan/traceability.md` §10, `docs/adr/ADR-016-telemetry-read-model-admin-ui-v2.md`, `docs/adr/ADR-019-ontology-graph-and-catalog-kinds.md`.

## Test layout

```
web/admin/e2e/
  fixtures/          # JSON API payloads
  helpers/
    mock-api.ts      # BFF route mocks (requires NUXT_E2E=1 / SSR off)
    outcome.ts       # viewport visibility + screenshots
    actions.ts       # data-action helpers
    page-mocks.ts    # per-page mock bundles
  pages/             # full page suite (direct load + interactions)
  slices/            # vertical slice smoke (W1–W6) — keep in sync
```

## Rules

1. **Direct URL load** — every route in the matrix must `page.goto(path)` and show exactly one visible `h1` with use-case title (except `/login` which uses card header).
2. **`data-action` on every interactive control** — buttons, links, inputs, checkboxes, tabs. Name: `{area}.{verb}` or `{area}.{noun}.{verb}` (see use-cases.md).
3. **Action tests** — for each `data-action`: element visible in viewport, interaction produces operator-visible outcome (navigation, modal, filter applied, toast, section toggled). Never delete or weaken assertions to greenwash failures.
4. **Mock BFF** — use `setupPageMocks(page, 'sessions')` etc. Run with `NUXT_E2E=1` so `$fetch` runs client-side and Playwright intercepts `/api/*`.
5. **Screenshots** — call `recordOutcomeScreenshot(page, testInfo, 'page-id')` on direct-load tests.
6. **Fix UI first** — if semantics fail, fix Vue pages/components; do not change use-case meaning.

## Adding a new page

1. Add row to `use-cases.md` with routes, visible sections, and action IDs.
2. Add fixture JSON + `page-mocks.ts` entry.
3. Add `data-action` attributes on all interactive elements in the Vue page.
4. Create `e2e/pages/<name>.spec.ts`:
   - `test('loads via direct URL', …)` — h1 + no 500
   - `test.describe('actions', …)` — one test per `data-action` or logical group
5. Run `cd web/admin && pnpm e2e`.

## Action helper pattern

```typescript
import { action, expectActionRuns } from '../helpers/actions'

test('sessions.refresh reloads list', async ({ page }) => {
  await setupPageMocks(page, 'sessions')
  await page.goto('/sessions')
  await expectActionRuns(page, 'sessions.refresh')
})
```

## Playwright config

`playwright.config.ts` starts `NUXT_E2E=1 pnpm dev --port 3001` via `webServer` when no `ADMIN_E2E_URL` override.

## Anti-patterns

- Asserting `.ontology-graph__node` count without also checking operator labels (class ok as secondary)
- Skipping actions because Nuxt UI wraps native elements — query `[data-action]` instead
- Weakening federated-tool / reflex separation (W1) or combined telemetry sections (W5)
