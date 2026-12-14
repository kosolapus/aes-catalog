export default defineEventHandler(async (event) => {
  const config = useRuntimeConfig()
  return proxyGet(event, config.aesRegistryUrl, '/api/v1/tool-sources')
})
