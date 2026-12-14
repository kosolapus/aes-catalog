/**
 * W2 — Ontology hub + unified catalog slice (E11).
 * Outcomes: graph renders in viewport; schema and domain tabs show operator content.
 */
import { test, expect } from '@playwright/test'
import { entityTypes, ontologyGraph, taxonomyDomains } from '../fixtures/index'
import { mockAuthDisabled, mockApiMap, mockJson } from '../helpers/mock-api'
import { expectVisibleInViewport, recordOutcomeScreenshot, waitForPageReady } from '../helpers/outcome'

test.describe('W2 Ontology graph', () => {
  test.beforeEach(async ({ page }) => {
    await mockAuthDisabled(page)
    await mockJson(page, '**/api/ontology/graph**', ontologyGraph)
  })

  test('Ontology graph nodes render inside viewport', async ({ page }, testInfo) => {
    await page.goto('/ontology')
    await waitForPageReady(page)

    await expect(page.getByRole('heading', { level: 1, name: 'Ontology' })).toBeVisible()
    await expect(page.getByRole('tab', { name: 'Graph' })).toBeVisible()

    await expect(page.getByText('fetch', { exact: true })).toBeVisible({ timeout: 15_000 })
    const canvas = page.locator('svg[aria-label="Ontology graph"]')
    await expectVisibleInViewport(canvas)
    await expectVisibleInViewport(page.getByText('fetch', { exact: true }))

    await recordOutcomeScreenshot(page, testInfo, 'w2-ontology-graph-viewport')
  })
})

test.describe('W2 Ontology schemas', () => {
  test.beforeEach(async ({ page }) => {
    await mockAuthDisabled(page)
    await mockJson(page, '**/api/ontology/entity-types**', entityTypes)
  })

  test('Type schemas tab shows skill types in viewport', async ({ page }, testInfo) => {
    await page.goto('/ontology')
    await waitForPageReady(page)
    await page.getByRole('tab', { name: 'Type schemas' }).click()

    const skillCard = page.getByText('fetch-then-parse', { exact: true })
    await expectVisibleInViewport(skillCard)

    await recordOutcomeScreenshot(page, testInfo, 'w2-ontology-schemas-viewport')
  })
})

test.describe('W2 Ontology domains', () => {
  test.beforeEach(async ({ page }) => {
    await mockAuthDisabled(page)
    await mockJson(page, '**/api/ontology/taxonomy-domains**', taxonomyDomains)
  })

  test('Task domains tab shows taxonomy tree in viewport', async ({ page }, testInfo) => {
    await page.goto('/ontology')
    await waitForPageReady(page)
    await page.getByRole('tab', { name: 'Task domains' }).click()

    const domain = page.getByText('domain.web', { exact: true })
    await expectVisibleInViewport(domain)

    await recordOutcomeScreenshot(page, testInfo, 'w2-ontology-domains-viewport')
  })
})

test.describe('W2 Unified catalog tabs', () => {
  test.beforeEach(async ({ page }) => {
    await mockAuthDisabled(page)
    await mockApiMap(page, { '/api/artifacts': { artifacts: [] } })
  })

  test('Artifacts page exposes Tools / Skills / Routines / Reflexes tabs in viewport', async ({ page }, testInfo) => {
    await page.goto('/artifacts')
    await waitForPageReady(page)

    for (const tab of ['Tools', 'Skills', 'Routines', 'Reflexes']) {
      const el = page.getByRole('tab', { name: tab })
      await expectVisibleInViewport(el)
    }

    await recordOutcomeScreenshot(page, testInfo, 'w2-catalog-tabs-viewport')
  })
})
