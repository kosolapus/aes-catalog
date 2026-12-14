/** Harness archive import: multipart `file` (zip) forwarded as-is. */
export default defineEventHandler(async (event) => {
  const config = useRuntimeConfig()
  return proxyPostRaw(event, config.aesRepositoryUrl, '/api/v1/import')
})
