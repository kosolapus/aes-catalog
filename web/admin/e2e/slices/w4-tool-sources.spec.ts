/**
 * W4 — Tool federation slice (E11).
 * Outcome: operator manages sources and can open integration skill wizard from cached tools.
 */
import { test, expect } from '@playwright/test'
import { cachedTools, toolSources } from '../fixtures/index'
import { mockAuthDisabled, mockApiMap } from '../helpers/mock-api'
import { expectVisibleInViewport, recordOutcomeScreenshot, waitForPageReady } from '../helpers/outcome'

const SOURCE_ID = '88888888-8888-8888-8888-888888888801'

test.describe('W4 Tool sources', () => {
  test.beforeEach(async ({ page }) => {
    await mockAuthDisabled(page)
    await mockApiMap(page, {
      '/api/tool-sources': toolSources,
      [`/api/tool-sources/${SOURCE_ID}/tools`]: cachedTools
    })
  })

  test('Tool sources list and create action visible in viewport', async ({ page }, testInfo) => {
    await page.goto('/tool-sources')
    await waitForPageReady(page)

    await expect(page.getByRole('heading', { level: 1, name: 'Tool Sources' })).toBeVisible()
    await expectVisibleInViewport(page.getByRole('cell', { name: 'demo-mcp' }))
    await expectVisibleInViewport(page.getByRole('button', { name: 'Create' }))

    await recordOutcomeScreenshot(page, testInfo, 'w4-tool-sources-viewport')
  })

  test('Cached tools page exposes integration skill action in viewport', async ({ page }, testInfo) => {
    await page.goto(`/tool-sources/${SOURCE_ID}/tools`)
    await waitForPageReady(page)

    await expect(page.getByRole('heading', { level: 1, name: 'Cached tools' })).toBeVisible()
    await expectVisibleInViewport(page.getByRole('cell', { name: 'demo__search' }))

    const integrationBtn = page.getByRole('button', { name: 'Create integration skill' })
    await expectVisibleInViewport(integrationBtn)

    await recordOutcomeScreenshot(page, testInfo, 'w4-integration-skill-viewport')
  })
})
