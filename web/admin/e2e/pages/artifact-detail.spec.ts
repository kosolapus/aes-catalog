/**
 * /artifacts/:id — artifact lifecycle + W5 provenance empty state for tools.
 */
import { test, expect } from '@playwright/test'
import { action, clickAction, expectActionsPresent } from '../helpers/actions'
import { expectVisibleInViewport, waitForPageReady } from '../helpers/outcome'
import { setupPageMocks } from '../helpers/page-mocks'
import { ARTIFACT_ID } from '../fixtures/index'

test.describe('Artifact detail page', () => {
  test.beforeEach(async ({ page }) => {
    await setupPageMocks(page, 'artifact-detail')
  })

  test('loads via direct URL', async ({ page }, testInfo) => {
    await page.goto(`/artifacts/${ARTIFACT_ID}`)
    await waitForPageReady(page)
    await expect(page.getByRole('heading', { level: 1, name: 'demo__search' })).toBeVisible()
  })

  test('provenance tab shows empty state for atomic tool', async ({ page }) => {
    await page.goto(`/artifacts/${ARTIFACT_ID}`)
    await clickAction(page, 'artifact.tab.provenance')
    await expectVisibleInViewport(page.getByText(/No evolution lineage/i))
  })

  test('actions inventory', async ({ page }) => {
    await page.goto(`/artifacts/${ARTIFACT_ID}`)
    await expectActionsPresent(page, [
      'artifact.tab.provenance',
      'artifact.promote',
      'artifact.metadata.save'
    ])
  })

  test('artifact.metadata.save triggers save', async ({ page }) => {
    await page.goto(`/artifacts/${ARTIFACT_ID}`)
    await clickAction(page, 'artifact.metadata.save')
    await expect(page.getByText('Metadata updated').first()).toBeVisible()
  })
})
