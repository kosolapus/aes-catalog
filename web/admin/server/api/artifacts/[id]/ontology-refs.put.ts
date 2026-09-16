export default defineEventHandler(async (event) => {
  const config = useRuntimeConfig()
  const id = getRouterParam(event, 'id')
  return proxyPut(event, config.aesRepositoryUrl, `/api/v1/artifacts/${id}/ontology-refs`)
})
