export default defineEventHandler(async (event) => {
  const config = useRuntimeConfig()
  const id = getRouterParam(event, 'id')
  return proxyDelete(event, config.aesOntologyUrl, `/api/v1/ontology/taxonomy-domains/${id}`)
})
