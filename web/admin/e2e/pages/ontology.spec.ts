/**
 * /ontology — W2 graph, schemas, domains (ADR-019).
 */
import { test, expect } from '@playwright/test'
import { clickAction, expectActionsPresent } from '../helpers/actions'
import { expectDirectLoad } from '../helpers/page-load'
import { expectVisibleInViewport, waitForPageReady } from '../helpers/outcome'
import { setupPageMocks } from '../helpers/page-mocks'

test.describe('Ontology hub page', () => {
  test.beforeEach(async ({ page }) => {
    await setupPageMocks(page, 'ontology')
  })

  test('loads via direct URL', async ({ page }, testInfo) => {
    await expectDirectLoad(page, '/ontology', 'Ontology', testInfo, 'page-ontology')
  })

  test('Graph tab renders schema graph in viewport', async ({ page }) => {
    await page.goto('/ontology')
    await waitForPageReady(page)
    await expect(page.getByText('fetch', { exact: true })).toBeVisible({ timeout: 15_000 })
    const canvas = page.locator('svg[aria-label="Ontology graph"]')
    await expectVisibleInViewport(canvas)
  })

  test('Type schemas tab shows entity types', async ({ page }) => {
    await page.goto('/ontology')
    await page.getByRole('tab', { name: 'Type schemas' }).click()
    await expectVisibleInViewport(page.getByText('fetch-then-parse', { exact: true }))
  })

  test('Task domains tab shows taxonomy', async ({ page }) => {
    await page.goto('/ontology')
    await page.getByRole('tab', { name: 'Task domains' }).click()
    await expectVisibleInViewport(page.getByText('domain.web', { exact: true }))
  })

  test('ontology tabs switch content', async ({ page }) => {
    await page.goto('/ontology')
    for (const tab of ['Type schemas', 'Task domains', 'Graph']) {
      await page.getByRole('tab', { name: tab }).click()
      await expect(page.getByRole('tab', { name: tab })).toHaveAttribute('aria-selected', 'true')
    }
  })

  test('actions inventory on graph tab', async ({ page }) => {
    await page.goto('/ontology')
    await expectActionsPresent(page, [
      'ontology.tab.graph',
      'ontology.tab.schemas',
      'ontology.tab.domains',
      'ontology.graph.refresh'
    ])
  })

  test('ontology.tab.schemas shows schema cards', async ({ page }) => {
    await page.goto('/ontology')
    await clickAction(page, 'ontology.tab.schemas')
    await expectVisibleInViewport(page.getByText('fetch-then-parse', { exact: true }))
  })

  test('ontology.schemas.create opens modal', async ({ page }) => {
    await page.goto('/ontology')
    await clickAction(page, 'ontology.tab.schemas')
    await clickAction(page, 'ontology.schemas.create')
    await expect(page.getByText('Create entity type')).toBeVisible()
  })

  test('ontology.schemas.edit opens schema editor', async ({ page }) => {
    await page.goto('/ontology')
    await clickAction(page, 'ontology.tab.schemas')
    await clickAction(page, 'ontology.schemas.edit')
    await expect(page.getByText(/Edit schema — fetch-then-parse/i)).toBeVisible()
  })

  test('ontology.domains.create opens modal', async ({ page }) => {
    await page.goto('/ontology')
    await clickAction(page, 'ontology.tab.domains')
    await clickAction(page, 'ontology.domains.create')
    await expect(page.getByText('Add taxonomy domain')).toBeVisible()
  })

  test('ontology.domains.expand collapses and reveals children', async ({ page }) => {
    await page.goto('/ontology')
    await clickAction(page, 'ontology.tab.domains')
    await expect(page.getByText('domain.web.scraping', { exact: true })).toBeVisible()
    await clickAction(page, 'ontology.domains.expand')
    await expect(page.getByText('domain.web.scraping', { exact: true })).toHaveCount(0)
    await clickAction(page, 'ontology.domains.expand')
    await expectVisibleInViewport(page.getByText('domain.web.scraping', { exact: true }))
  })
})
