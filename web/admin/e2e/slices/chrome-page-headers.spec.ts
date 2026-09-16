/**
 * Cross-cutting — page chrome slice.
 * Outcome: every operator hub page shows a single visible page title (h1) in viewport.
 */
import { test, expect } from '@playwright/test'
import { mockAuthDisabled, mockApiMap, mockJson } from '../helpers/mock-api'
import { expectVisibleInViewport, recordOutcomeScreenshot, waitForPageReady } from '../helpers/outcome'

const pages: Array<{ path: string, title: string, id: string }> = [
  { path: '/sessions', title: 'Sessions', id: 'chrome-sessions' },
  { path: '/artifacts', title: 'Artifacts', id: 'chrome-artifacts' },
  { path: '/ontology', title: 'Ontology', id: 'chrome-ontology' },
  { path: '/reviews', title: 'Reviews', id: 'chrome-reviews' },
  { path: '/tool-sources', title: 'Tool Sources', id: 'chrome-tool-sources' },
  { path: '/audit', title: 'Audit log', id: 'chrome-audit' },
  { path: '/settings', title: 'Settings', id: 'chrome-settings' }
]

test.describe('Page headers in viewport', () => {
  test.beforeEach(async ({ page }) => {
    await mockAuthDisabled(page)
    await mockApiMap(page, {
      '/api/metrics/product': {},
      '/api/sessions': { sessions: [] },
      '/api/artifacts': { artifacts: [] },
      '/api/reviews': { reviews: [] },
      '/api/tool-sources': { sources: [] },
      '/api/audit/events': { events: [] }
    })
    await mockJson(page, '**/api/ontology/graph', { nodes: [], edges: [] })
    await mockJson(page, '**/api/ontology/entity-types**', { entityTypes: [] })
    await mockJson(page, '**/api/ontology/taxonomy-domains**', { domains: [] })
    await mockJson(page, '**/api/experiments/reports**', { reports: [] })
  })

  for (const entry of pages) {
    test(`${entry.title} page has visible h1 in viewport`, async ({ page }, testInfo) => {
      await page.goto(entry.path)
      await waitForPageReady(page)

      const headings = page.getByRole('heading', { level: 1 })
      await expect(headings).toHaveCount(1)
      await expectVisibleInViewport(headings.filter({ hasText: entry.title }))

      await recordOutcomeScreenshot(page, testInfo, entry.id)
    })
  }
})
