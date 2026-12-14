/**
 * /tool-sources — W4 federation factory (ADR-015).
 */
import { test, expect } from '@playwright/test'
import { action, clickAction, expectActionsPresent } from '../helpers/actions'
import { expectDirectLoad } from '../helpers/page-load'
import { expectVisibleInViewport } from '../helpers/outcome'
import { setupPageMocks } from '../helpers/page-mocks'
import { ARTIFACT_ID, SOURCE_ID, artifactsTools } from '../fixtures/index'
import { mockJson } from '../helpers/mock-api'

test.describe('Tool sources page', () => {
  test.beforeEach(async ({ page }) => {
    await setupPageMocks(page, 'tool-sources')
  })

  test('loads via direct URL', async ({ page }, testInfo) => {
    await expectDirectLoad(page, '/tool-sources', 'Tool Sources', testInfo, 'page-tool-sources')
  })

  test('lists sources in viewport', async ({ page }) => {
    await page.goto('/tool-sources')
    await expectVisibleInViewport(page.getByRole('cell', { name: 'demo-mcp' }))
  })

  test('actions inventory', async ({ page }) => {
    await page.goto('/tool-sources')
    await expectActionsPresent(page, [
      'toolSources.create',
      'toolSources.refresh',
      'toolSources.openTools',
      'toolSources.sync',
      'toolSources.healthCheck',
      'toolSources.edit',
      'toolSources.delete'
    ])
  })

  test('toolSources.create opens modal', async ({ page }) => {
    await page.goto('/tool-sources')
    await clickAction(page, 'toolSources.create')
    await expect(page.getByText('Add tool source')).toBeVisible()
  })

  test('toolSources.openTools navigates to cached tools', async ({ page }) => {
    await page.goto('/tool-sources')
    await clickAction(page, 'toolSources.openTools')
    await expect(page).toHaveURL(`/tool-sources/${SOURCE_ID}/tools`)
  })

  test('toolSources.sync shows completion toast', async ({ page }) => {
    await mockJson(page, `**/api/tool-sources/${SOURCE_ID}/sync`, { toolsSynced: 2 })
    await page.goto('/tool-sources')
    await clickAction(page, 'toolSources.sync')
    await expect(page.getByText(/Sync completed/i).first()).toBeVisible()
  })

  test('toolSources.healthCheck shows health result', async ({ page }) => {
    await mockJson(page, `**/api/tool-sources/${SOURCE_ID}/health-check`, { healthy: true })
    await page.goto('/tool-sources')
    await clickAction(page, 'toolSources.healthCheck')
    await expect(page.getByText(/Source is healthy/i).first()).toBeVisible()
  })

  test('toolSources.edit opens edit modal', async ({ page }) => {
    await page.goto('/tool-sources')
    await clickAction(page, 'toolSources.edit')
    await expect(page.getByText(/Edit — demo-mcp/i)).toBeVisible()
  })

  test('toolSources.delete opens confirm modal', async ({ page }) => {
    await page.goto('/tool-sources')
    await clickAction(page, 'toolSources.delete')
    await expect(page.getByText(/Delete tool source/i)).toBeVisible()
  })

  test('toolSources.sync keeps federated tools typed as TOOL in catalog', async ({ page }) => {
    await mockJson(page, `**/api/tool-sources/${SOURCE_ID}/sync`, { toolsSynced: 2 })
    await mockJson(page, '**/api/artifacts**', artifactsTools)
    await page.goto('/tool-sources')
    await clickAction(page, 'toolSources.sync')
    await expect(page.getByText(/Sync completed/i).first()).toBeVisible()
    await page.goto('/artifacts?tab=tools')
    await expect(page.getByRole('cell', { name: 'demo__search' })).toBeVisible()
    await expect(page.getByRole('cell', { name: 'TOOL' }).first()).toBeVisible()
    await expect(page.getByRole('cell', { name: 'REFLEX' })).toHaveCount(0)
  })
})
