import type { Page } from '@playwright/test'
import {
  ARTIFACT_ID,
  PACKAGE_ARTIFACT_ID,
  REVIEW_ID,
  SESSION_ID,
  SKILL_ARTIFACT_ID,
  SCRIPT_TOOL_ARTIFACT_ID,
  SOURCE_ID,
  artifactDetail,
  artifactFeedback,
  artifactPackageDetail,
  artifactPackageExport,
  artifactSkillDetail,
  artifactScriptToolDetail,
  artifactsTools,
  importReport,
  packagesList,
  auditEvents,
  cachedTools,
  entityTypes,
  experimentCompare,
  experimentReports,
  ontologyGraph,
  reviewDetail,
  reviewsList,
  sessionDetail,
  sessionsList,
  taxonomyDomains,
  toolSources
} from '../fixtures/index'
import { mockAuthDisabled, mockJson } from './mock-api'

export type PageMockProfile
  = | 'sessions'
    | 'session-detail'
    | 'artifacts'
    | 'artifact-detail'
    | 'artifact-skill-detail'
    | 'artifact-script-tool-detail'
    | 'artifact-package-detail'
    | 'packages'
    | 'ontology'
    | 'reviews'
    | 'review-detail'
    | 'tool-sources'
    | 'cached-tools'
    | 'audit'
    | 'settings'
    | 'experiments'
    | 'experiments-compare'
    | 'experiments-empty'
    | 'minimal'

export async function setupPageMocks(page: Page, profile: PageMockProfile) {
  await mockAuthDisabled(page)

  // Always stub stats/settings side calls
  await mockJson(page, '**/api/stats**', { sessions: 0, errors: 0 })
  await mockJson(page, '**/api/metrics/product**', { metrics: {} })

  // Default experiment reports stub (AppSidebar); profiles may override below.
  await mockJson(page, '**/api/experiments/reports**', { reports: [] })

  switch (profile) {
    case 'minimal':
      break
    case 'sessions':
      await mockJson(page, '**/api/sessions**', sessionsList)
      break
    case 'session-detail':
      await mockJson(page, '**/api/sessions', sessionsList)
      await mockJson(page, `**/api/sessions/${SESSION_ID}`, { session: sessionDetail.session })
      await mockJson(page, `**/api/sessions/${SESSION_ID}/trace`, {
        events: sessionDetail.events,
        feedback: sessionDetail.feedback
      })
      await mockJson(page, `**/api/sessions/${SESSION_ID}/agent-events`, {
        events: sessionDetail.agentEvents
      })
      await mockJson(page, `**/api/sessions/${SESSION_ID}/lifecycle-events`, {
        events: sessionDetail.lifecycleEvents
      })
      break
    case 'artifacts':
      await mockJson(page, '**/api/artifacts**', artifactsTools)
      break
    case 'artifact-detail':
      await mockJson(page, `**/api/artifacts/${ARTIFACT_ID}`, { artifact: artifactDetail.artifact })
      await mockJson(page, `**/api/artifacts/${ARTIFACT_ID}/versions`, artifactDetail.versions)
      await mockJson(page, `**/api/artifacts/${ARTIFACT_ID}/provenance`, artifactDetail.provenance)
      await mockJson(page, `**/api/artifacts/${ARTIFACT_ID}/status`, { ok: true })
      await mockJson(page, `**/api/artifacts/${ARTIFACT_ID}/ontology-refs`, { ok: true })
      await page.route('**/api/artifacts', async (route) => {
        if (route.request().method() === 'POST') {
          await route.fulfill({
            status: 200,
            contentType: 'application/json',
            body: JSON.stringify({ artifact: artifactDetail.artifact })
          })
          return
        }
        await route.fallback()
      })
      break
    case 'artifact-script-tool-detail':
      await mockJson(page, `**/api/artifacts/${SCRIPT_TOOL_ARTIFACT_ID}`, { artifact: artifactScriptToolDetail.artifact })
      await mockJson(page, `**/api/artifacts/${SCRIPT_TOOL_ARTIFACT_ID}/feedback`, artifactFeedback)
      await mockJson(page, `**/api/artifacts/${SCRIPT_TOOL_ARTIFACT_ID}/versions`, artifactScriptToolDetail.versions)
      await mockJson(page, `**/api/artifacts/${SCRIPT_TOOL_ARTIFACT_ID}/provenance`, artifactScriptToolDetail.provenance)
      break
    case 'artifact-skill-detail':
      await mockJson(page, `**/api/artifacts/${SKILL_ARTIFACT_ID}`, { artifact: artifactSkillDetail.artifact })
      await mockJson(page, `**/api/artifacts/${SKILL_ARTIFACT_ID}/feedback`, artifactFeedback)
      await page.route(`**/api/artifacts/${SKILL_ARTIFACT_ID}/rating`, async (route) => {
        const body = route.request().postDataJSON() as { score: number }
        await route.fulfill({
          status: 200,
          contentType: 'application/json',
          body: JSON.stringify({ average: 4.7, count: 3, mine: { score: body.score, actor: 'dev-open' } })
        })
      })
      await page.route(`**/api/artifacts/${SKILL_ARTIFACT_ID}/comments`, async (route) => {
        const body = route.request().postDataJSON() as { body: string }
        await route.fulfill({
          status: 201,
          contentType: 'application/json',
          body: JSON.stringify({
            id: 'c2', artifact_id: SKILL_ARTIFACT_ID, version: '0.2.0', actor: 'dev-open',
            body: body.body, created_at: '2026-09-18T09:00:00Z'
          })
        })
      })
      await mockJson(page, `**/api/artifacts/${SKILL_ARTIFACT_ID}/versions`, artifactSkillDetail.versions)
      await mockJson(page, `**/api/artifacts/${SKILL_ARTIFACT_ID}/provenance`, artifactSkillDetail.provenance)
      await mockJson(page, `**/api/artifacts/${SKILL_ARTIFACT_ID}/status`, { ok: true })
      await mockJson(page, `**/api/artifacts/${SKILL_ARTIFACT_ID}/ontology-refs`, { ok: true })
      await page.route('**/api/artifacts', async (route) => {
        if (route.request().method() === 'POST') {
          await route.fulfill({
            status: 200,
            contentType: 'application/json',
            body: JSON.stringify({ artifact: artifactSkillDetail.artifact })
          })
          return
        }
        await route.fallback()
      })
      break
    case 'packages':
      await mockJson(page, '**/api/artifacts**', packagesList)
      // Wizard atom browser: approved atoms per kind.
      await page.route('**/api/artifacts?**', async (route) => {
        const url = new URL(route.request().url())
        const type = url.searchParams.get('type') ?? ''
        if (route.request().method() !== 'GET' || type === 'ARTIFACT_TYPE_PACKAGE' || !type) {
          await route.fallback()
          return
        }
        const byType: Record<string, unknown[]> = {
          ARTIFACT_TYPE_SKILL: [artifactSkillDetail.artifact],
          ARTIFACT_TYPE_RULE: [{
            id: '55555555-5555-5555-5555-555555555501', name: 'demo-rule', type: 'ARTIFACT_TYPE_RULE',
            status: 'ARTIFACT_STATUS_APPROVED', version: '1.0.0', description: 'Demo rule',
            content: { catalog_kind: 'rule', body: 'Be concise.' }
          }],
          ARTIFACT_TYPE_PROMPT: [{
            id: '55555555-5555-5555-5555-555555555502', name: 'demo-lead', type: 'ARTIFACT_TYPE_PROMPT',
            status: 'ARTIFACT_STATUS_APPROVED', version: '0.3.0', description: 'Lead agent',
            content: { catalog_kind: 'prompt', delivery: 'agent', body: 'You lead.' }
          }, {
            id: '55555555-5555-5555-5555-555555555503', name: 'demo-agents', type: 'ARTIFACT_TYPE_PROMPT',
            status: 'ARTIFACT_STATUS_APPROVED', version: '0.1.0', description: 'Root instructions',
            content: { catalog_kind: 'prompt', delivery: 'command', body: '# Root' }
          }],
          ARTIFACT_TYPE_TOOL: []
        }
        await route.fulfill({
          status: 200,
          contentType: 'application/json',
          body: JSON.stringify({ artifacts: byType[type] ?? [] })
        })
      })
      // Registered after the list mock: later routes take precedence in Playwright.
      await page.route('**/api/artifacts', async (route) => {
        if (route.request().method() === 'POST') {
          await route.fulfill({
            status: 200,
            contentType: 'application/json',
            body: JSON.stringify({ artifact: { ...artifactPackageDetail.artifact, name: 'pkg-new' } })
          })
          return
        }
        await route.fallback()
      })
      await page.route('**/api/import**', async (route) => {
        const url = new URL(route.request().url())
        const dryRun = url.searchParams.get('dry_run') === 'true'
        await route.fulfill({
          status: 200,
          contentType: 'application/json',
          body: JSON.stringify({ ...importReport, dry_run: dryRun })
        })
      })
      await page.route('**/api/export**', async (route) => {
        await route.fulfill({
          status: 200,
          contentType: 'application/zip',
          headers: { 'content-disposition': 'attachment; filename="role.ai-sdlc-cursor-plugin.zip"' },
          body: Buffer.from('PK\u0003\u0004')
        })
      })
      await page.route(`**/api/artifacts/${PACKAGE_ARTIFACT_ID}/export**`, async (route) => {
        const url = new URL(route.request().url())
        if (url.searchParams.get('format') === 'zip') {
          await route.fulfill({
            status: 200,
            contentType: 'application/zip',
            body: Buffer.from('PK\u0003\u0004')
          })
          return
        }
        await route.fulfill({
          status: 200,
          contentType: 'application/json',
          body: JSON.stringify(artifactPackageExport)
        })
      })
      break
    case 'artifact-package-detail':
      await page.route(`**/api/artifacts/${PACKAGE_ARTIFACT_ID}/export**`, async (route) => {
        const url = new URL(route.request().url())
        if (url.searchParams.get('format') === 'zip') {
          await route.fulfill({
            status: 200,
            contentType: 'application/zip',
            body: Buffer.from('PK\u0003\u0004')
          })
          return
        }
        await route.fulfill({
          status: 200,
          contentType: 'application/json',
          body: JSON.stringify(artifactPackageExport)
        })
      })
      await mockJson(page, `**/api/artifacts/${PACKAGE_ARTIFACT_ID}`, { artifact: artifactPackageDetail.artifact })
      await mockJson(page, `**/api/artifacts/${PACKAGE_ARTIFACT_ID}/versions`, artifactPackageDetail.versions)
      await mockJson(page, `**/api/artifacts/${PACKAGE_ARTIFACT_ID}/provenance`, artifactPackageDetail.provenance)
      await mockJson(page, `**/api/artifacts/${PACKAGE_ARTIFACT_ID}/status`, { ok: true })
      await mockJson(page, `**/api/artifacts/${PACKAGE_ARTIFACT_ID}/ontology-refs`, { ok: true })
      await page.route('**/api/artifacts', async (route) => {
        if (route.request().method() === 'POST') {
          await route.fulfill({
            status: 200,
            contentType: 'application/json',
            body: JSON.stringify({ artifact: artifactPackageDetail.artifact })
          })
          return
        }
        await route.fallback()
      })
      break
    case 'ontology':
      await mockJson(page, '**/api/ontology/graph**', ontologyGraph)
      await mockJson(page, '**/api/ontology/entity-types**', entityTypes)
      await mockJson(page, '**/api/ontology/taxonomy-domains**', taxonomyDomains)
      break
    case 'reviews':
      await mockJson(page, '**/api/reviews**', reviewsList)
      break
    case 'review-detail':
      await mockJson(page, `**/api/reviews/${REVIEW_ID}`, reviewDetail)
      await mockJson(page, `**/api/reviews/${REVIEW_ID}/verdict`, { ok: true })
      await mockJson(page, `**/api/artifacts/${ARTIFACT_ID}/provenance`, null)
      break
    case 'tool-sources':
      await mockJson(page, '**/api/tool-sources', toolSources)
      await mockJson(page, `**/api/tool-sources/${SOURCE_ID}`, {
        source: {
          ...toolSources.sources[0],
          config: { url: 'http://fixture-mcp:8080/mcp' }
        }
      })
      await mockJson(page, `**/api/tool-sources/${SOURCE_ID}/sync`, { toolsSynced: 2 })
      await mockJson(page, `**/api/tool-sources/${SOURCE_ID}/health-check`, { healthy: true })
      break
    case 'cached-tools':
      await mockJson(page, `**/api/tool-sources/${SOURCE_ID}/tools**`, cachedTools)
      await mockJson(page, '**/api/tool-sources/**/integration-skill', {
        artifactId: ARTIFACT_ID
      })
      break
    case 'audit':
      await mockJson(page, '**/api/audit/events**', auditEvents)
      break
    case 'settings':
      await mockJson(page, '**/api/experiments/reports**', { reports: [] })
      await mockJson(page, '**/api/projection/cache/flush', { ok: true })
      await mockJson(page, '**/api/artifacts/reindex', { reindexed: 3 })
      break
    case 'experiments':
      await mockJson(page, '**/api/experiments/reports**', experimentReports)
      break
    case 'experiments-empty':
      await mockJson(page, '**/api/experiments/reports**', { reports: [] })
      break
    case 'experiments-compare':
      await mockJson(page, '**/api/experiments/compare**', experimentCompare)
      break
  }
}

export async function mockAuthEnabledLocal(page: Page) {
  await page.route('**/api/auth/providers', async (route) => {
    await route.fulfill({
      status: 200,
      contentType: 'application/json',
      body: JSON.stringify({
        enabled: true,
        providers: [
          { id: 'local', labelKey: 'auth.providers.local' },
          { id: 'oidc', labelKey: 'auth.providers.oidc' }
        ]
      })
    })
  })
}
