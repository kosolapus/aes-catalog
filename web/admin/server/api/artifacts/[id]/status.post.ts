export default defineEventHandler(async (event) => {
  const config = useRuntimeConfig()
  const id = getRouterParam(event, 'id')
  return proxyPost(event, config.aesRepositoryUrl, `/api/v1/artifacts/${id}/status`)
})
