import { test, expect } from '@playwright/test'

test.describe('Admin UI dev profile', () => {
  test('home redirects to sessions', async ({ page }) => {
    await page.goto('/')
    await expect(page).toHaveURL(/\/sessions/)
    await expect(page.locator('nav[aria-label]')).toBeVisible()
  })

  test('experiments route exists', async ({ page }) => {
    await page.goto('/experiments')
    await expect(page.locator('h1')).toHaveCount(1)
  })

  test('sessions list loads', async ({ page }) => {
    await page.goto('/sessions')
    await expect(page.getByRole('heading', { level: 1 })).toBeVisible()
  })

  test('single h1 on sessions', async ({ page }) => {
    await page.goto('/sessions')
    await expect(page.locator('h1')).toHaveCount(1)
  })

  test('auth disabled in dev', async ({ request, baseURL }) => {
    const res = await request.get(`${baseURL}/api/auth/providers`)
    expect(res.ok()).toBeTruthy()
    const body = await res.json()
    expect(body.enabled).toBe(false)
  })
})
