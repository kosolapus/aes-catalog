/**
 * /login — auth providers when enabled.
 */
import { test, expect } from '@playwright/test'
import { clickAction, expectActionsPresent, fillAction } from '../helpers/actions'
import { mockAuthEnabledLocal } from '../helpers/page-mocks'
import { waitForPageReady } from '../helpers/outcome'

test.describe('Login page', () => {
  test('loads via direct URL when auth enabled', async ({ page }) => {
    await mockAuthEnabledLocal(page)
    await page.goto('/login')
    await waitForPageReady(page)
    await expect(page.getByRole('heading', { level: 1, name: 'Sign in' })).toBeVisible()
    await expectActionsPresent(page, [
      'login.sso',
      'login.username',
      'login.password',
      'login.submit'
    ])
  })

  test('login.submit validates with mock API', async ({ page }) => {
    await mockAuthEnabledLocal(page)
    await page.route('**/api/auth/login', async (route) => {
      await route.fulfill({ status: 200, contentType: 'application/json', body: '{}' })
    })
    await page.goto('/login')
    await fillAction(page, 'login.username', 'admin')
    await fillAction(page, 'login.password', 'secret')
    await clickAction(page, 'login.submit')
    await expect(page).not.toHaveURL(/\/login/)
  })
})
