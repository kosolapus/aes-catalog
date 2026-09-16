import type { Page } from '@playwright/test'
import {
  ARTIFACT_ID,
  REVIEW_ID,
  SESSION_ID,
  SOURCE_ID,
  artifactDetail,
  artifactsTools,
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

export type PageMockProfile =
  | 'sessions'
  | 'session-detail'
  | 'artifacts'
  | 'artifact-detail'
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
