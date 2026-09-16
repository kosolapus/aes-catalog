import { expect, type Locator, type Page, type TestInfo } from '@playwright/test'
import fs from 'node:fs'
import path from 'node:path'

/** Assert element is visible and intersects the browser viewport (outcome, not implementation). */
export async function expectVisibleInViewport(locator: Locator) {
  await expect(locator).toBeVisible()
  const inViewport = await locator.evaluate((el) => {
    const rect = el.getBoundingClientRect()
    const vw = window.innerWidth
    const vh = window.innerHeight
    return (
      rect.width > 0
      && rect.height > 0
      && rect.bottom > 0
      && rect.right > 0
      && rect.top < vh
      && rect.left < vw
    )
  })
  expect(inViewport).toBe(true)
}

/** Attach viewport screenshot and persist under e2e/screenshots for human confirmation. */
export async function recordOutcomeScreenshot(page: Page, testInfo: TestInfo, sliceId: string) {
  const screenshot = await page.screenshot({ fullPage: false })
  await testInfo.attach(`${sliceId}-viewport`, {
    body: screenshot,
    contentType: 'image/png'
  })

  const dir = path.join(process.cwd(), 'e2e', 'screenshots', testInfo.project.name)
  fs.mkdirSync(dir, { recursive: true })
  const file = path.join(dir, `${sliceId}.png`)
  fs.writeFileSync(file, screenshot)
}

export async function waitForPageReady(page: Page) {
  await page.waitForLoadState('domcontentloaded')
  await page.locator('main.shell-main').waitFor({ state: 'visible' })
}
