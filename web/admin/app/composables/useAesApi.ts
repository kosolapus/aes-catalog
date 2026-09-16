export function useAesApi() {
  return {
    artifacts: (query?: Record<string, string | number>) =>
      $fetch('/api/artifacts', { query }),
    artifact: (id: string) => $fetch(`/api/artifacts/${id}`),
    artifactVersions: (id: string) => $fetch(`/api/artifacts/${id}/versions`),
    artifactTimeline: (id: string) => $fetch(`/api/artifacts/${id}/timeline`),
    artifactLifecycle: (id: string) => $fetch(`/api/artifacts/${id}/lifecycle`),
    artifactProvenance: (id: string) =>
      $fetch(`/api/artifacts/${id}/provenance`).catch(() => null),
    transitionArtifactStatus: (id: string, body: Record<string, unknown>) =>
      $fetch(`/api/artifacts/${id}/status`, { method: 'POST', body }),
    updateArtifactOntologyRefs: (id: string, body: Record<string, unknown>) =>
      $fetch(`/api/artifacts/${id}/ontology-refs`, { method: 'PUT', body }),
    reindexArtifacts: (body?: Record<string, unknown>) =>
      $fetch('/api/artifacts/reindex', { method: 'POST', body: body ?? {} }),
    entityTypes: (query?: Record<string, string | number>) =>
      $fetch('/api/ontology/entity-types', { query }),
    createEntityType: (body: Record<string, unknown>) =>
      $fetch('/api/ontology/entity-types', { method: 'POST', body }),
    updateEntityType: (id: string, body: Record<string, unknown>) =>
      $fetch(`/api/ontology/entity-types/${id}`, { method: 'PUT', body }),
    deleteEntityType: (id: string) =>
      $fetch(`/api/ontology/entity-types/${id}`, { method: 'DELETE' }),
    entityRelations: (id: string) =>
      $fetch(`/api/ontology/entity-types/${id}/relations`),
    createRelation: (body: Record<string, unknown>) =>
      $fetch('/api/ontology/relations', { method: 'POST', body }),
    deleteRelation: (id: string) =>
      $fetch(`/api/ontology/relations/${id}`, { method: 'DELETE' }),
    ontologyGraph: () => $fetch('/api/ontology/graph'),
    taxonomyDomains: () => $fetch('/api/ontology/taxonomy-domains'),
    createTaxonomyDomain: (body: Record<string, unknown>) =>
      $fetch('/api/ontology/taxonomy-domains', { method: 'POST', body }),
    updateTaxonomyDomain: (id: string, body: Record<string, unknown>) =>
      $fetch(`/api/ontology/taxonomy-domains/${id}`, { method: 'PUT', body }),
    deleteTaxonomyDomain: (id: string) =>
      $fetch(`/api/ontology/taxonomy-domains/${id}`, { method: 'DELETE' }),
    flushProjectionCache: () =>
      $fetch('/api/projection/cache/flush', { method: 'POST', body: {} }),
    artifactsByRef: (ref: string) =>
      $fetch('/api/artifacts', { query: { ontology_ref: ref } }),
    reviews: (query?: Record<string, string | number>) =>
      $fetch('/api/reviews', { query }),
    review: (id: string) => $fetch(`/api/reviews/${id}`),
    submitVerdict: (id: string, body: Record<string, unknown>) =>
      $fetch(`/api/reviews/${id}/verdict`, { method: 'POST', body }),
    auditEvents: (query?: Record<string, string | number>) =>
      $fetch('/api/audit/events', { query }),
    toolSources: () => $fetch('/api/tool-sources'),
    toolSource: (id: string) => $fetch(`/api/tool-sources/${id}`),
    syncToolSource: (id: string) =>
      $fetch(`/api/tool-sources/${id}/sync`, { method: 'POST' }),
    healthCheckToolSource: (id: string) =>
      $fetch(`/api/tool-sources/${id}/health-check`, { method: 'POST' }),
    cachedTools: (id: string) => $fetch(`/api/tool-sources/${id}/tools`),
    createIntegrationSkill: (id: string, body: Record<string, unknown>) =>
      $fetch(`/api/tool-sources/${id}/integration-skill`, { method: 'POST', body }),
    createToolSource: (body: Record<string, unknown>) =>
      $fetch('/api/tool-sources', { method: 'POST', body }),
    updateToolSource: (id: string, body: Record<string, unknown>) =>
      $fetch(`/api/tool-sources/${id}`, { method: 'PUT', body }),
    deleteToolSource: (id: string) =>
      $fetch(`/api/tool-sources/${id}`, { method: 'DELETE' }),
    sessions: (query?: Record<string, string | number | boolean>) =>
      $fetch('/api/sessions', { query }),
    session: (id: string) => $fetch(`/api/sessions/${id}`),
    sessionTrace: (id: string) => $fetch(`/api/sessions/${id}/trace`),
    sessionEvolution: (id: string) => $fetch(`/api/sessions/${id}/evolution`),
    sessionAgentEvents: (id: string) => $fetch(`/api/sessions/${id}/agent-events`),
    sessionLifecycleEvents: (id: string) => $fetch(`/api/sessions/${id}/lifecycle-events`),
    productMetrics: () => $fetch('/api/metrics/product'),
    stats: () => $fetch('/api/stats'),
    settings: () => $fetch('/api/settings'),
    experimentReports: (query?: Record<string, string | number>) =>
      $fetch('/api/experiments/reports', { query }),
    ingestExperimentReports: (body: Record<string, unknown>) =>
      $fetch('/api/experiments/reports', { method: 'POST', body }),
    experimentCompare: (query?: Record<string, string | number>) =>
      $fetch('/api/experiments/compare', { query })
  }
}
