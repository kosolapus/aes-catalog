export default defineEventHandler(async (event) => {
  const config = useRuntimeConfig()
  return proxyGet(event, config.aesRepositoryUrl, '/api/v1/audit/events')
})
