/**
 * /tool-sources/:id/tools — W4 integration skill wizard.
 */
import { test, expect } from '@playwright/test'
import { action, clickAction, expectActionsPresent } from '../helpers/actions'
import { expectDirectLoad } from '../helpers/page-load'
import { expectVisibleInViewport } from '../helpers/outcome'
import { setupPageMocks } from '../helpers/page-mocks'
import { ARTIFACT_ID, SOURCE_ID } from '../fixtures/index'

test.describe('Cached tools page', () => {
  test.beforeEach(async ({ page }) => {
    await setupPageMocks(page, 'cached-tools')
  })

  test('loads via direct URL', async ({ page }, testInfo) => {
    await expectDirectLoad(page, `/tool-sources/${SOURCE_ID}/tools`, 'Cached tools', testInfo, 'page-cached-tools')
  })

  test('shows namespaced federated tool', async ({ page }) => {
    await page.goto(`/tool-sources/${SOURCE_ID}/tools`)
    await expectVisibleInViewport(page.getByRole('cell', { name: 'demo__search' }))
  })

  test('actions inventory', async ({ page }) => {
    await page.goto(`/tool-sources/${SOURCE_ID}/tools`)
    await expectActionsPresent(page, [
      'cachedTools.back',
      'cachedTools.integrationSkill',
      'cachedTools.refresh'
    ])
  })

  test('cachedTools.back returns to sources', async ({ page }) => {
    await page.goto(`/tool-sources/${SOURCE_ID}/tools`)
    await clickAction(page, 'cachedTools.back')
    await expect(page).toHaveURL('/tool-sources')
  })

  test('cachedTools.integrationSkill opens wizard', async ({ page }) => {
    await page.goto(`/tool-sources/${SOURCE_ID}/tools`)
    await clickAction(page, 'cachedTools.integrationSkill')
    await expect(action(page, 'cachedTools.skill.submit')).toBeVisible()
  })

  test('cachedTools.skill.submit navigates to new artifact', async ({ page }) => {
    await page.goto(`/tool-sources/${SOURCE_ID}/tools`)
    await clickAction(page, 'cachedTools.integrationSkill')
    await page.locator('input').first().fill('demo-integration-skill')
    await page.locator('[data-action="cachedTools.skill.submit"]').click()
    await expect(page).toHaveURL(`/artifacts/${ARTIFACT_ID}`)
  })
})
