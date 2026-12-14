export default defineEventHandler(async (event) => {
  const config = useRuntimeConfig()
  const id = getRouterParam(event, 'id')
  const format = String(getQuery(event).format ?? '')
  const path = `/api/v1/artifacts/${id}/export`
  if (format.toLowerCase() === 'zip') {
    return proxyGetBinary(event, config.aesRepositoryUrl, path)
  }
  return proxyGet(event, config.aesRepositoryUrl, path)
})
