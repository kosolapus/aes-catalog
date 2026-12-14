export default defineEventHandler(async (event) => {
  const config = useRuntimeConfig()
  const id = getRouterParam(event, 'id')
  return proxyGet(event, config.aesRepositoryUrl, `/api/v1/artifacts/${id}/provenance`)
})
