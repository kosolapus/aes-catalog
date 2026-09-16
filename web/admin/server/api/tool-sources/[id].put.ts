export default defineEventHandler(async (event) => {
  const config = useRuntimeConfig()
  const id = getRouterParam(event, 'id')
  return proxyPut(event, config.aesRegistryUrl, `/api/v1/tool-sources/${id}`)
})
