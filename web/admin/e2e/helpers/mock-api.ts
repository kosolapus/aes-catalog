import type { Page, Route } from '@playwright/test'

export async function mockAuthDisabled(page: Page) {
  await page.route('**/api/auth/providers', async (route) => {
    await route.fulfill({
      status: 200,
      contentType: 'application/json',
      body: JSON.stringify({ enabled: false, providers: [] })
    })
  })
}

function fulfillJson(route: Route, body: unknown) {
  return route.fulfill({
    status: 200,
    contentType: 'application/json',
    body: JSON.stringify(body)
  })
}

/** Mock multiple BFF endpoints by exact pathname (ignores query string). */
export async function mockApiMap(page: Page, routes: Record<string, unknown>) {
  await page.route('**/api/**', async (route) => {
    const url = new URL(route.request().url())
    if (Object.prototype.hasOwnProperty.call(routes, url.pathname)) {
      await fulfillJson(route, routes[url.pathname])
      return
    }
    await route.fallback()
  })
}

/** Match URL path exactly (ignores query string). */
export async function mockJsonPath(page: Page, pathname: string, body: unknown) {
  return mockApiMap(page, { [pathname]: body })
}

/** Match URL path against a regex anchored to pathname. */
export async function mockJsonPathMatch(page: Page, pattern: RegExp, body: unknown) {
  await page.route('**/api/**', async (route) => {
    const url = new URL(route.request().url())
    if (pattern.test(url.pathname)) {
      await fulfillJson(route, body)
    } else {
      await route.fallback()
    }
  })
}

/** Broad glob — prefer mockApiMap for list endpoints. */
export async function mockJson(page: Page, urlPattern: string | RegExp, body: unknown) {
  await page.route(urlPattern, async (route) => {
    await fulfillJson(route, body)
  })
}
