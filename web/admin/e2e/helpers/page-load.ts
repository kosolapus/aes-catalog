import { expect, type Page, type TestInfo } from '@playwright/test'
import { expectVisibleInViewport, recordOutcomeScreenshot, waitForPageReady } from './outcome'

/** Assert hub page loads via direct URL with single visible h1. */
export async function expectDirectLoad(
  page: Page,
  path: string,
  title: string,
  testInfo?: TestInfo,
  screenshotId?: string
) {
  await page.goto(path)
  await waitForPageReady(page)
  await expect(page.getByText('Internal Server Error')).toHaveCount(0)
  const headings = page.getByRole('heading', { level: 1 })
  await expect(headings).toHaveCount(1)
  await expectVisibleInViewport(headings.filter({ hasText: title }))
  if (testInfo && screenshotId) {
    await recordOutcomeScreenshot(page, testInfo, screenshotId)
  }
}
