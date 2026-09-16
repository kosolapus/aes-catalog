/**
 * /settings — W3 projection ops.
 */
import { test, expect } from '@playwright/test'
import { action, clickAction, expectActionsPresent } from '../helpers/actions'
import { expectDirectLoad } from '../helpers/page-load'
import { expectVisibleInViewport } from '../helpers/outcome'
import { setupPageMocks } from '../helpers/page-mocks'

test.describe('Settings page', () => {
  test.beforeEach(async ({ page }) => {
    await setupPageMocks(page, 'settings')
  })

  test('loads via direct URL', async ({ page }, testInfo) => {
    await expectDirectLoad(page, '/settings', 'Settings', testInfo, 'page-settings')
  })

  test('W3 projection ops visible in viewport', async ({ page }) => {
    await page.goto('/settings')
    await expectVisibleInViewport(action(page, 'settings.flushCache'))
    await expectVisibleInViewport(action(page, 'settings.reindex'))
  })

  test('actions inventory', async ({ page }) => {
    await page.goto('/settings')
    await expectActionsPresent(page, ['settings.flushCache', 'settings.reindex'])
  })

  test('settings.flushCache shows success toast', async ({ page }) => {
    await page.goto('/settings')
    await clickAction(page, 'settings.flushCache')
    await expect(page.getByText(/Cache flush/i).first()).toBeVisible()
  })

  test('settings.reindex shows success toast', async ({ page }) => {
    await page.goto('/settings')
    await clickAction(page, 'settings.reindex')
    await expect(page.getByText(/Reindex/i).first()).toBeVisible()
  })

  test('settings.viewExperiments visible when reports exist', async ({ page }) => {
    await setupPageMocks(page, 'experiments')
    await page.goto('/settings')
    await expect(action(page, 'settings.viewExperiments')).toBeVisible()
    await clickAction(page, 'settings.viewExperiments')
    await expect(page).toHaveURL('/experiments')
  })
})
