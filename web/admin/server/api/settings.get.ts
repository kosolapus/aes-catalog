export default defineEventHandler(() => {
  const config = useRuntimeConfig()
  return {
    ontology: config.aesOntologyUrl,
    repository: config.aesRepositoryUrl,
    validation: config.aesValidationUrl,
    registry: config.aesRegistryUrl,
    telemetry: config.aesTelemetryUrl,
    projection: config.aesProjectionUrl,
    llm: {
      baseUrl: config.llmBaseUrl || '—',
      model: config.llmModel || '—'
    },
    embedder: {
      kind: config.embedderKind || 'static',
      apiUrl: config.embedderApiUrl || '—',
      model: config.embedderModel || '—'
    }
  }
})
