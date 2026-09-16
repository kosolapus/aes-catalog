export default defineEventHandler(async (event) => {
  const config = useRuntimeConfig()
  return proxyGet(event, config.aesOntologyUrl, '/api/v1/ontology/taxonomy-domains')
})
