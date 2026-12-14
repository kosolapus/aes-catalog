/**
 * W1 — Federation catalog slice (E11).
 * Outcome: federated imports appear as Tools in the catalog, not Reflex/Skill.
 */
import { test, expect } from '@playwright/test'
import { artifactsTools } from '../fixtures/index'
import { mockAuthDisabled, mockApiMap, mockJson } from '../helpers/mock-api'
import { expectVisibleInViewport, recordOutcomeScreenshot, waitForPageReady } from '../helpers/outcome'

test.describe('W1 Federation catalog', () => {
  test.beforeEach(async ({ page }) => {
    await mockAuthDisabled(page)
    await mockApiMap(page, { '/api/artifacts': artifactsTools })
  })

  test('Tools tab lists federated rows as TOOL type in viewport', async ({ page }, testInfo) => {
    await page.goto('/artifacts?tab=tools')
    await waitForPageReady(page)

    const heading = page.getByRole('heading', { level: 1, name: 'Artifacts' })
    await expectVisibleInViewport(heading)

    await expect(page.getByRole('tab', { name: 'Tools' })).toBeVisible()
    await expect(page.getByRole('cell', { name: 'demo__search' })).toBeVisible()
    const toolBadge = page.getByRole('cell', { name: 'TOOL' }).first()
    await expectVisibleInViewport(toolBadge)
    await expect(page.getByRole('cell', { name: 'REFLEX' })).toHaveCount(0)

    await recordOutcomeScreenshot(page, testInfo, 'w1-federation-tools-tab')
  })
})
