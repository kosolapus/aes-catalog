/**
 * /artifacts — W1/W2 unified catalog by catalog_kind (ADR-019).
 */
import { test, expect } from '@playwright/test'
import { action, clickAction, expectActionsPresent } from '../helpers/actions'
import { expectDirectLoad } from '../helpers/page-load'
import { expectVisibleInViewport } from '../helpers/outcome'
import { setupPageMocks } from '../helpers/page-mocks'
import { ARTIFACT_ID } from '../fixtures/index'

test.describe('Artifacts catalog page', () => {
  test.beforeEach(async ({ page }) => {
    await setupPageMocks(page, 'artifacts')
  })

  test('loads via direct URL', async ({ page }, testInfo) => {
    await expectDirectLoad(page, '/artifacts', 'Artifacts', testInfo, 'page-artifacts')
  })

  test('Tools tab lists federated rows as TOOL type', async ({ page }) => {
    await page.goto('/artifacts?tab=tools')
    await expect(page.getByRole('cell', { name: 'demo__search' })).toBeVisible()
    await expectVisibleInViewport(page.getByRole('cell', { name: 'TOOL' }).first())
    await expect(page.getByRole('cell', { name: 'REFLEX' })).toHaveCount(0)
  })

  test('catalog tabs switch kind', async ({ page }) => {
    await page.goto('/artifacts')
    for (const tab of ['Skills', 'Routines', 'Reflexes']) {
      await page.getByRole('tab', { name: tab }).click()
      await expect(page.getByRole('tab', { name: tab })).toHaveAttribute('aria-selected', 'true')
    }
  })

  test('actions inventory on tools tab', async ({ page }) => {
    await page.goto('/artifacts?tab=tools')
    await expectActionsPresent(page, [
      'catalog.tab.tools',
      'catalog.tab.skills',
      'catalog.tab.routines',
      'catalog.tab.reflexes',
      'catalog.refresh',
      'catalog.filter.name',
      'catalog.filter.status',
      'catalog.open'
    ])
  })

  test('catalog.tab.skills switches to skills tab', async ({ page }) => {
    await page.goto('/artifacts?tab=tools')
    await clickAction(page, 'catalog.tab.skills')
    await expect(action(page, 'catalog.tab.skills')).toHaveAttribute('aria-selected', 'true')
  })

  test('catalog.open navigates to artifact detail', async ({ page }) => {
    await setupPageMocks(page, 'artifact-detail')
    await page.goto('/artifacts?tab=tools')
    await clickAction(page, 'catalog.open')
    await expect(page).toHaveURL(`/artifacts/${ARTIFACT_ID}`)
  })
})
