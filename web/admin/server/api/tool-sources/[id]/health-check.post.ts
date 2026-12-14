export default defineEventHandler(async (event) => {
  const config = useRuntimeConfig()
  const id = getRouterParam(event, 'id')
  return proxyPost(event, config.aesRegistryUrl, `/api/v1/tool-sources/${id}:health-check`)
})
