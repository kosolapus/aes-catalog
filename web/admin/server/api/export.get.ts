/** Multi-package export by ontology ref (Cursor marketplace zip or JSON). */
export default defineEventHandler(async (event) => {
  const config = useRuntimeConfig()
  const format = String(getQuery(event).format ?? '')
  const path = '/api/v1/export'
  if (format.toLowerCase() === 'zip') {
    return proxyGetBinary(event, config.aesRepositoryUrl, path)
  }
  return proxyGet(event, config.aesRepositoryUrl, path)
})
