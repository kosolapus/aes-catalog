/**
 * /audit — operator audit trail.
 */
import { test, expect } from '@playwright/test'
import { action, clickAction, expectActionsPresent, fillAction } from '../helpers/actions'
import { expectDirectLoad } from '../helpers/page-load'
import { setupPageMocks } from '../helpers/page-mocks'
import { ARTIFACT_ID } from '../fixtures/index'

test.describe('Audit log page', () => {
  test.beforeEach(async ({ page }) => {
    await setupPageMocks(page, 'audit')
  })

  test('loads via direct URL', async ({ page }, testInfo) => {
    await expectDirectLoad(page, '/audit', 'Audit log', testInfo, 'page-audit')
  })

  test('shows audit events', async ({ page }) => {
    await page.goto('/audit')
    await expect(page.getByText('tool_source.sync')).toBeVisible()
    await expect(page.getByText('admin-ui')).toBeVisible()
  })

  test('actions inventory', async ({ page }) => {
    await page.goto('/audit')
    await expectActionsPresent(page, [
      'audit.refresh',
      'audit.filter.actor',
      'audit.filter.action',
      'audit.filter.apply',
      'audit.expand',
      'audit.openArtifact'
    ])
  })

  test('audit.filter.apply applies filters', async ({ page }) => {
    await page.goto('/audit')
    await fillAction(page, 'audit.filter.actor', 'admin-ui')
    await clickAction(page, 'audit.filter.apply')
    await expect(page).toHaveURL(/actor=admin-ui/)
  })

  test('audit.expand reveals details', async ({ page }) => {
    await page.goto('/audit')
    await clickAction(page, 'audit.expand')
    await expect(page.getByText('source_name').first()).toBeVisible()
    await expect(page.getByText('demo-mcp').first()).toBeVisible()
  })

  test('audit.openArtifact navigates to artifact', async ({ page }) => {
    await setupPageMocks(page, 'artifact-detail')
    await page.goto('/audit')
    await clickAction(page, 'audit.openArtifact')
    await expect(page).toHaveURL(`/artifacts/${ARTIFACT_ID}`)
  })
})
