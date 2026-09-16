/**
 * W3 — Projection ops slice (E11).
 * Outcome: operator can reach flush cache and reindex actions from Settings.
 */
import { test, expect } from '@playwright/test'
import { mockAuthDisabled, mockJson } from '../helpers/mock-api'
import { expectVisibleInViewport, recordOutcomeScreenshot, waitForPageReady } from '../helpers/outcome'

test.describe('W3 Projection ops', () => {
  test.beforeEach(async ({ page }) => {
    await mockAuthDisabled(page)
    await mockJson(page, '**/api/experiments/reports**', { reports: [] })
  })

  test('Settings shows projection flush and reindex controls in viewport', async ({ page }, testInfo) => {
    await page.goto('/settings')
    await waitForPageReady(page)

    await expect(page.getByRole('heading', { level: 1, name: 'Settings' })).toBeVisible()

    const flush = page.getByRole('button', { name: /Flush projection cache/i })
    const reindex = page.getByRole('button', { name: /Reindex embeddings/i })
    await expectVisibleInViewport(flush)
    await expectVisibleInViewport(reindex)

    await recordOutcomeScreenshot(page, testInfo, 'w3-settings-ops-viewport')
  })
})
