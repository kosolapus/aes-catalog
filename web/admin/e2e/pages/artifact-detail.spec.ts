/**
 * /artifacts/:id — kind-adaptive: atoms = source IDE; packages = resolved set + export.
 */
import { test, expect } from '@playwright/test'
import { action, clickAction, expectActionsPresent, field } from '../helpers/actions'
import { expectVisibleInViewport, waitForPageReady } from '../helpers/outcome'
import { setupPageMocks } from '../helpers/page-mocks'
import { ARTIFACT_ID, PACKAGE_ARTIFACT_ID, SKILL_ARTIFACT_ID, SCRIPT_TOOL_ARTIFACT_ID } from '../fixtures/index'

test.describe('Artifact detail page (tool atom)', () => {
  test.beforeEach(async ({ page }) => {
    await setupPageMocks(page, 'artifact-detail')
  })

  test('loads via direct URL', async ({ page }) => {
    await page.goto(`/artifacts/${ARTIFACT_ID}`)
    await waitForPageReady(page)
    await expect(page.getByRole('heading', { level: 1, name: 'demo__search' })).toBeVisible()
  })

  test('tool source surface is a typed form (A3)', async ({ page }) => {
    await page.goto(`/artifacts/${ARTIFACT_ID}`)
    await waitForPageReady(page)
    await expectVisibleInViewport(action(page, 'artifact.content.toolForm'))
    await expect(field(page, 'artifact.content.tool.mcpSource')).toHaveValue('demo')
    await expect(field(page, 'artifact.content.tool.mcpTool')).toHaveValue('search')
  })

  test('raw JSON escape hatch shows content object', async ({ page }) => {
    await page.goto(`/artifacts/${ARTIFACT_ID}`)
    await clickAction(page, 'artifact.content.mode.raw')
    await expectVisibleInViewport(action(page, 'artifact.content.editor'))
    const editor = action(page, 'artifact.content.editor').locator('textarea').first()
    await expect(editor).toHaveValue(/catalog_kind/)
  })

  test('provenance section shows empty state for atomic tool', async ({ page }) => {
    await page.goto(`/artifacts/${ARTIFACT_ID}`)
    await clickAction(page, 'artifact.tab.provenance')
    const empty = page.getByText(/No evolution lineage/i)
    await empty.scrollIntoViewIfNeeded()
    await expectVisibleInViewport(empty)
  })

  test('actions inventory', async ({ page }) => {
    await page.goto(`/artifacts/${ARTIFACT_ID}`)
    await expectActionsPresent(page, [
      'artifact.tab.content',
      'artifact.tab.provenance',
      'artifact.lifecycle.menu',
      'artifact.metadata.save',
      'artifact.content.bump',
      'artifact.content.mode.files',
      'artifact.content.mode.raw'
    ])
    await clickAction(page, 'artifact.lifecycle.menu')
    await expectActionsPresent(page, ['artifact.promote'])
  })

  test('artifact.metadata.save triggers save', async ({ page }) => {
    await page.goto(`/artifacts/${ARTIFACT_ID}`)
    await clickAction(page, 'artifact.metadata.save')
    await expect(page.getByText('Metadata updated').first()).toBeVisible()
  })

  test('artifact.content.save sends bump + If-Match (A4)', async ({ page }) => {
    await page.goto(`/artifacts/${ARTIFACT_ID}`)
    const [req] = await Promise.all([
      page.waitForRequest(r => r.method() === 'POST' && r.url().endsWith('/api/artifacts')),
      clickAction(page, 'artifact.content.save')
    ])
    const body = req.postDataJSON() as { bump?: string, ifMatch?: string }
    expect(body.bump).toBe('minor')
    expect(body.ifMatch).toBeTruthy()
    await expect(page.getByText('Content saved').first()).toBeVisible()
  })
})

test.describe('Artifact detail page (script tool)', () => {
  test.beforeEach(async ({ page }) => {
    await setupPageMocks(page, 'artifact-script-tool-detail')
  })

  test('script tool opens as source: tools/<file> in the tree, code editor, tool.json for metadata', async ({ page }) => {
    await page.goto(`/artifacts/${SCRIPT_TOOL_ARTIFACT_ID}`)
    await waitForPageReady(page)
    await expectVisibleInViewport(action(page, 'artifact.content.tree'))
    await expect(page.getByRole('treeitem', { name: 'gitlab-mr-create.mjs' })).toBeVisible()
    await expect(page.getByRole('treeitem', { name: 'tool.json' })).toBeVisible()
    await expect(action(page, 'artifact.content.toolForm')).toHaveCount(0)
    await expect(action(page, 'artifact.content.editor')).toHaveAttribute('data-editor-mode', 'code')
    const source = field(page, 'artifact.content.editor.codeText')
    await expect(source).toHaveValue(/^#!\/usr\/bin\/env node\n\/\/ tool: gitlab-mr-create/)
    await page.getByRole('treeitem', { name: 'tool.json' }).click()
    await expect(field(page, 'artifact.content.editor.codeText')).toHaveValue(/"script_file": "gitlab-mr-create.mjs"/)
    await expect(field(page, 'artifact.content.editor.codeText')).not.toHaveValue(/"script":/)
  })
})

test.describe('Artifact detail page (markdown atom)', () => {
  test.beforeEach(async ({ page }) => {
    await setupPageMocks(page, 'artifact-skill-detail')
  })

  test('file tree + source editor by default; frontmatter and body are one text', async ({ page }) => {
    await page.goto(`/artifacts/${SKILL_ARTIFACT_ID}`)
    await waitForPageReady(page)
    await expectVisibleInViewport(action(page, 'artifact.content.tree'))
    await expect(page.getByRole('treeitem', { name: 'SKILL.md' })).toBeVisible()
    const editor = action(page, 'artifact.content.editor')
    await expect(editor).toHaveAttribute('data-editor-mode', 'source')
    const source = field(page, 'artifact.content.editor.sourceText')
    await expect(source).toHaveValue(/^---\n[\s\S]*disable-model-invocation: true[\s\S]*---\n\n# Demo skill/)
  })

  test('source <-> rich text toggle keeps frontmatter', async ({ page }) => {
    await page.goto(`/artifacts/${SKILL_ARTIFACT_ID}`)
    await waitForPageReady(page)
    await clickAction(page, 'artifact.content.editor.prose')
    await expect(action(page, 'artifact.content.editor')).toHaveAttribute('data-editor-mode', 'prose')
    await expect(field(page, 'artifact.content.frontmatter')).toHaveValue(/disable-model-invocation/)
    await clickAction(page, 'artifact.content.editor.source')
    await expect(action(page, 'artifact.content.editor')).toHaveAttribute('data-editor-mode', 'source')
  })

  test('409 from upsert shows conflict, not success', async ({ page }) => {
    await page.route('**/api/artifacts', async (route) => {
      if (route.request().method() !== 'POST') return route.fallback()
      await route.fulfill({
        status: 409,
        contentType: 'application/problem+json',
        body: JSON.stringify({ type: 'about:blank', title: 'Conflict', status: 409, detail: 'content changed' })
      })
    })
    await page.goto(`/artifacts/${SKILL_ARTIFACT_ID}`)
    await clickAction(page, 'artifact.content.save')
    await expect(page.getByText('Not saved: artifact changed').first()).toBeVisible()
    await expect(page.getByText('Content saved')).toHaveCount(0)
  })

  test('approved artifact can be archived with confirmation (A5)', async ({ page }) => {
    await page.goto(`/artifacts/${SKILL_ARTIFACT_ID}`)
    await clickAction(page, 'artifact.lifecycle.menu')
    await expectActionsPresent(page, ['artifact.archive'])
    await clickAction(page, 'artifact.archive')
    await expect(page.getByText('Archive this artifact?')).toBeVisible()
    const [req] = await Promise.all([
      page.waitForRequest(r => r.method() === 'POST' && r.url().includes(`/api/artifacts/${SKILL_ARTIFACT_ID}/status`)),
      clickAction(page, 'artifact.archive.confirm')
    ])
    expect(JSON.stringify(req.postDataJSON())).toMatch(/ARCHIVED/i)
  })

  test('feedback: rating stars and comments (F1)', async ({ page }) => {
    await page.goto(`/artifacts/${SKILL_ARTIFACT_ID}`)
    await waitForPageReady(page)
    const panel = action(page, 'artifact.feedback')
    await expectVisibleInViewport(panel)
    await expect(action(page, 'artifact.feedback.summary')).toContainText('4.5')
    await expect(action(page, 'artifact.feedback.comments')).toContainText('Works well on Nuxt projects')

    const [rateReq] = await Promise.all([
      page.waitForRequest(r => r.method() === 'PUT' && r.url().includes(`/api/artifacts/${SKILL_ARTIFACT_ID}/rating`)),
      page.locator('[data-action="artifact.feedback.star"][data-score="5"]').click()
    ])
    expect((rateReq.postDataJSON() as { score: number }).score).toBe(5)
    await expect(action(page, 'artifact.feedback.summary')).toContainText('4.7')

    await field(page, 'artifact.feedback.comment').fill('Misses slots')
    const [commentReq] = await Promise.all([
      page.waitForRequest(r => r.method() === 'POST' && r.url().includes(`/api/artifacts/${SKILL_ARTIFACT_ID}/comments`)),
      clickAction(page, 'artifact.feedback.send')
    ])
    expect((commentReq.postDataJSON() as { body: string }).body).toBe('Misses slots')
    await expect(action(page, 'artifact.feedback.comments')).toContainText('Misses slots')
  })
})

test.describe('Artifact detail page (package)', () => {
  test.beforeEach(async ({ page }) => {
    await setupPageMocks(page, 'artifact-package-detail')
  })

  test('resolved set is primary surface', async ({ page }) => {
    await page.goto(`/artifacts/${PACKAGE_ARTIFACT_ID}`)
    await waitForPageReady(page)
    await expect(page.getByRole('heading', { level: 1, name: 'pkg-demo' })).toBeVisible()
    await expectVisibleInViewport(action(page, 'artifact.package.set'))
    await expect(page.getByRole('treeitem', { name: 'SKILL.md' })).toBeVisible()
    await expect(page.getByRole('treeitem', { name: 'plugin.json' })).toBeVisible()
    await expectActionsPresent(page, [
      'artifact.tab.set',
      'artifact.package.set',
      'artifact.package.exportTarget',
      'artifact.package.export',
      'artifact.tab.pins',
      'artifact.package.changelog',
      'artifact.content.mode.raw'
    ])
  })

  test('set file links back to its atom (C1)', async ({ page }) => {
    await page.goto(`/artifacts/${PACKAGE_ARTIFACT_ID}`)
    await waitForPageReady(page)
    await page.getByRole('treeitem', { name: 'SKILL.md' }).click()
    const link = action(page, 'artifact.package.set.openAtom')
    await expectVisibleInViewport(link)
    await expect(link).toHaveAttribute('href', new RegExp(`/artifacts/${SKILL_ARTIFACT_ID}$`))
  })

  test('export downloads cursor-plugin zip', async ({ page }) => {
    await page.goto(`/artifacts/${PACKAGE_ARTIFACT_ID}`)
    await waitForPageReady(page)
    const [download] = await Promise.all([
      page.waitForEvent('download'),
      clickAction(page, 'artifact.package.export')
    ])
    expect(download.suggestedFilename()).toMatch(/pkg-demo.*cursor-plugin\.zip/)
  })

  test('package content save from pins', async ({ page }) => {
    await page.goto(`/artifacts/${PACKAGE_ARTIFACT_ID}`)
    await clickAction(page, 'artifact.tab.pins')
    await expectVisibleInViewport(action(page, 'artifact.package.pins'))
    await expectActionsPresent(page, ['artifact.package.pin.pick', 'artifact.package.pin.alias'])
    await clickAction(page, 'artifact.content.save')
    await expect(page.getByText('Content saved').first()).toBeVisible()
  })
})
