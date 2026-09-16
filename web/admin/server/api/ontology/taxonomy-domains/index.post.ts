export default defineEventHandler(async (event) => {
  const config = useRuntimeConfig()
  return proxyPost(event, config.aesOntologyUrl, '/api/v1/ontology/taxonomy-domains')
})
