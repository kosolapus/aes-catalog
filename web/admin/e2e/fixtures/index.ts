import fs from 'node:fs'
import path from 'node:path'
import { fileURLToPath } from 'node:url'

const dir = path.dirname(fileURLToPath(import.meta.url))

function load<T>(name: string): T {
  return JSON.parse(fs.readFileSync(path.join(dir, name), 'utf8')) as T
}

export const artifactsTools = load('artifacts-tools.json')
export const ontologyGraph = load('ontology-graph.json')
export const entityTypes = load('entity-types.json')
export const taxonomyDomains = load('taxonomy-domains.json')
export const sessionsList = load('sessions-list.json')
export const sessionDetail = load('session-detail.json')
export const toolSources = load('tool-sources.json')
export const cachedTools = load('cached-tools.json')
export const reviewsList = load('reviews-list.json')
export const reviewDetail = load('review-detail.json')
export const auditEvents = load('audit-events.json')
export const artifactDetail = load('artifact-detail.json')
export const artifactPackageDetail = load('artifact-package-detail.json')
export const artifactPackageExport = load('artifact-package-export.json')
export const packagesList = load('packages-list.json')
export const artifactSkillDetail = load('artifact-skill-detail.json')
export const artifactScriptToolDetail = load('artifact-script-tool-detail.json')
export const artifactFeedback = load('artifact-feedback.json')
export const importReport = load('import-report.json')
export const experimentReports = load('experiment-reports.json')
export const experimentCompare = load('experiment-compare.json')

export const SESSION_ID = '66666666-6666-6666-6666-666666666601'
export const ARTIFACT_ID = '33333333-3333-3333-3333-333333333301'
export const PACKAGE_ARTIFACT_ID = '44444444-4444-4444-4444-444444444401'
export const SKILL_ARTIFACT_ID = '33333333-3333-3333-3333-333333333302'
export const SCRIPT_TOOL_ARTIFACT_ID = '33333333-3333-3333-3333-333333333303'
export const REVIEW_ID = '77777777-7777-7777-7777-777777777701'
export const SOURCE_ID = '88888888-8888-8888-8888-888888888801'
