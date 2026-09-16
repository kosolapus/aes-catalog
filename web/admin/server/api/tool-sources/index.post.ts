export default defineEventHandler(async (event) => {
  const config = useRuntimeConfig()
  return proxyPost(event, config.aesRegistryUrl, '/api/v1/tool-sources')
})
