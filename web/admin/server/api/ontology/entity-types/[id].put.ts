export default defineEventHandler(async (event) => {
  const config = useRuntimeConfig()
  const id = getRouterParam(event, 'id')
  return proxyPut(event, config.aesOntologyUrl, `/api/v1/ontology/entity-types/${id}`)
})
