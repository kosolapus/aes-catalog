import { test, expect } from '@playwright/test'
import { action, clickAction, expectActionsPresent, field } from '../helpers/actions'
import { expectVisibleInViewport, waitForPageReady } from '../helpers/outcome'
import { setupPageMocks } from '../helpers/page-mocks'

test.describe('Packages list', () => {
  test.beforeEach(async ({ page }) => {
    await setupPageMocks(page, 'packages')
  })

  test('loads via direct URL', async ({ page }) => {
    await page.goto('/packages')
    await waitForPageReady(page)
    await expect(page.getByRole('heading', { level: 1 })).toBeVisible()
    await expect(page.getByText('pkg-demo')).toBeVisible()
  })

  test('actions inventory', async ({ page }) => {
    await page.goto('/packages')
    await waitForPageReady(page)
    await expectActionsPresent(page, [
      'packages.create',
      'packages.import',
      'packages.refresh',
      'packages.exportRef.ref',
      'packages.exportRef',
      'packages.open',
      'packages.export'
    ])
  })

  test('curated sets and raw imports are separate groups (C6)', async ({ page }) => {
    await page.goto('/packages')
    await waitForPageReady(page)
    const sets = action(page, 'packages.group.set')
    await expectVisibleInViewport(sets)
    await expect(sets.getByText('pkg-demo')).toBeVisible()
    // Untagged archive imports would land here; none in the fixture -> header hidden.
    await expect(action(page, 'packages.group.import').getByText('Imports')).toHaveCount(0)
  })

  test('packages.export starts a download', async ({ page }) => {
    await page.goto('/packages')
    await waitForPageReady(page)
    await expectVisibleInViewport(action(page, 'packages.export'))
    const [download] = await Promise.all([
      page.waitForEvent('download'),
      clickAction(page, 'packages.export')
    ])
    expect(download.suggestedFilename()).toMatch(/pkg-demo.*cursor-plugin\.zip/)
  })

  test('export by ontology ref downloads a marketplace zip (C4)', async ({ page }) => {
    await page.goto('/packages')
    await waitForPageReady(page)
    await field(page, 'packages.exportRef.ref').fill('role.ai-sdlc')
    const [download, req] = await Promise.all([
      page.waitForEvent('download'),
      page.waitForRequest(r => r.url().includes('/api/export')),
      clickAction(page, 'packages.exportRef')
    ])
    expect(new URL(req.url()).searchParams.get('ref')).toBe('role.ai-sdlc')
    expect(download.suggestedFilename()).toMatch(/role\.ai-sdlc.*cursor-plugin\.zip/)
  })

  test('package wizard: identity → atoms → AGENTS.md → naming → review creates a draft (A2)', async ({ page }) => {
    await page.goto('/packages')
    await waitForPageReady(page)
    await clickAction(page, 'packages.create')
    await expect(page).toHaveURL(/\/packages\/new/)
    await expectVisibleInViewport(action(page, 'packages.wizard.identity'))

    // 1 · identity: next is gated on a valid slug + description
    await expect(action(page, 'packages.wizard.next')).toBeDisabled()
    await field(page, 'packages.wizard.name').fill('frontend-harness')
    await field(page, 'packages.wizard.description').fill('Frontend preset')
    await field(page, 'packages.wizard.tags').fill('domain.frontend, role.frontend-dev')
    await clickAction(page, 'packages.wizard.next')

    // 2 · atoms: pick a skill, a rule and an agent prompt
    await expectVisibleInViewport(action(page, 'packages.wizard.atoms'))
    await page.locator('[data-action="packages.wizard.atom"][data-atom="demo-skill"]').click()
    await clickAction(page, 'packages.wizard.kind.rule')
    await page.locator('[data-action="packages.wizard.atom"][data-atom="demo-rule"]').click()
    await clickAction(page, 'packages.wizard.kind.prompt')
    await page.locator('[data-action="packages.wizard.atom"][data-atom="demo-lead"]').click()
    await expect(action(page, 'packages.wizard.selected')).toContainText('3')
    await clickAction(page, 'packages.wizard.next')

    // 3 · AGENTS.md from an existing prompt
    await expectVisibleInViewport(action(page, 'packages.wizard.agents'))
    await page.getByRole('radio', { name: 'Existing prompt' }).click()
    await page.locator('[data-action="packages.wizard.agents.prompt"][data-atom="demo-agents"]').click()
    await clickAction(page, 'packages.wizard.next')

    // 4 · naming: alias the skill; export paths follow
    await expectVisibleInViewport(action(page, 'packages.wizard.naming'))
    const skillRow = page.locator('[data-action="packages.wizard.naming"] tr[data-atom="demo-skill"]')
    await skillRow.locator('input').fill('review')
    await expect(skillRow).toContainText('skills/review/SKILL.md')
    await expect(action(page, 'packages.wizard.naming')).toContainText('agents/demo-lead.md')
    await expect(action(page, 'packages.wizard.naming')).toContainText('AGENTS.md')
    await clickAction(page, 'packages.wizard.next')

    // 5 · review → create
    await expectVisibleInViewport(action(page, 'packages.wizard.review'))
    await expect(action(page, 'packages.wizard.review.tree')).toContainText('AGENTS.md')
    const [req] = await Promise.all([
      page.waitForRequest(r => r.method() === 'POST' && r.url().endsWith('/api/artifacts')),
      clickAction(page, 'packages.wizard.create')
    ])
    const body = req.postDataJSON() as {
      artifact: {
        name: string
        type: string
        ontologyRefs: string[]
        content: { catalog_kind: string, pins: Array<{ kind: string, id: string, alias?: string, role?: string }> }
      }
    }
    expect(body.artifact.name).toBe('frontend-harness')
    expect(body.artifact.type).toBe('ARTIFACT_TYPE_PACKAGE')
    expect(body.artifact.ontologyRefs).toEqual(['kind.package', 'domain.frontend', 'role.frontend-dev'])
    expect(body.artifact.content.pins).toEqual([
      { kind: 'skill', id: 'demo-skill', version: '0.2.0', alias: 'review' },
      { kind: 'rule', id: 'demo-rule', version: '1.0.0' },
      { kind: 'prompt', id: 'demo-lead', version: '0.3.0' },
      { kind: 'prompt', id: 'demo-agents', version: '0.1.0', role: 'agents-md' }
    ])
    await expect(page).toHaveURL(/\/artifacts\//)
  })

  test('import archive: dry run shows a report before writing (B2)', async ({ page }) => {
    await page.goto('/packages')
    await waitForPageReady(page)
    await clickAction(page, 'packages.import')
    await expectVisibleInViewport(action(page, 'packages.import.form'))
    await action(page, 'packages.import.file').setInputFiles({
      name: 'plugin.zip',
      mimeType: 'application/zip',
      buffer: Buffer.from('PK\u0003\u0004')
    })
    const [req] = await Promise.all([
      page.waitForRequest(r => r.method() === 'POST' && r.url().includes('/api/import')),
      clickAction(page, 'packages.import.dryRun')
    ])
    expect(new URL(req.url()).searchParams.get('dry_run')).toBe('true')
    const report = action(page, 'packages.import.report')
    await expectVisibleInViewport(report)
    await expect(report).toHaveAttribute('data-dry-run', 'true')
    await expect(report.getByText('imported-demo@1.0.0')).toBeVisible()
    await expect(report.getByText('imported-review@0.1.0')).toBeVisible()
    await expect(report.getByText(/hooks are not a catalog kind/)).toBeVisible()
  })
})
