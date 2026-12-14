import { expect, type Locator, type Page } from '@playwright/test'

function actionRoot(page: Page, name: string): Locator {
  return page.locator(`[data-action="${name}"]`).first()
}

function clickableIn(root: Locator): Locator {
  return root.locator('a, button:not([disabled]), [role="checkbox"], [role="combobox"], input, textarea, select').first()
}

/** Locate an interactive control by semantic data-action id (wrapper or leaf). */
export function action(page: Page, name: string): Locator {
  return actionRoot(page, name)
}

export async function expectActionVisible(page: Page, name: string) {
  const el = actionRoot(page, name)
  await expect(el).toBeVisible()
  return el
}

async function clickActionTarget(page: Page, name: string) {
  const root = await expectActionVisible(page, name)
  const inner = clickableIn(root)
  if (await inner.count()) {
    await inner.click()
  } else {
    await root.click()
  }
}

/** Click action and optionally assert navigation or visible outcome. */
export async function expectActionRuns(
  page: Page,
  name: string,
  opts?: { expectUrl?: RegExp | string, expectVisible?: string }
) {
  await clickActionTarget(page, name)
  if (opts?.expectUrl) {
    await expect(page).toHaveURL(opts.expectUrl)
  }
  if (opts?.expectVisible) {
    await expect(page.getByText(opts.expectVisible, { exact: false })).toBeVisible()
  }
}

/** Assert every listed action exists on the page (inventory check). */
export async function expectActionsPresent(page: Page, names: string[]) {
  for (const name of names) {
    await expect(actionRoot(page, name), `missing data-action="${name}"`).toBeVisible()
  }
}

/**
 * The form control behind a data-action: Nuxt UI forwards attrs to the leaf
 * `<input>`/`<textarea>`, plain wrappers keep it nested — accept either.
 */
export function field(page: Page, name: string): Locator {
  return page.locator(
    `input[data-action="${name}"], textarea[data-action="${name}"], [data-action="${name}"] input, [data-action="${name}"] textarea`
  ).first()
}

/** Fill an input identified by data-action (direct or wrapped). */
export async function fillAction(page: Page, name: string, value: string) {
  const root = await expectActionVisible(page, name)
  const input = root.locator('input, textarea').first()
  if (await input.count()) {
    await input.fill(value)
  } else {
    await root.fill(value)
  }
}

/** Check a checkbox identified by data-action. */
export async function checkAction(page: Page, name: string, checked = true) {
  const root = await expectActionVisible(page, name)
  const box = root.locator('input[type="checkbox"], [role="checkbox"]').first()
  if (await box.count()) {
    if (checked) await box.check()
    else await box.uncheck()
  } else if (checked) {
    await root.check()
  } else {
    await root.uncheck()
  }
}

/** Click without navigation assertion. */
export async function clickAction(page: Page, name: string) {
  await clickActionTarget(page, name)
}
