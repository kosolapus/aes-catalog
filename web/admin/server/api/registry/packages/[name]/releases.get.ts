/** Package releases from the registry API (newest first). */
export default defineEventHandler(async (event) => {
  const config = useRuntimeConfig()
  const name = encodeURIComponent(getRouterParam(event, 'name') ?? '')
  return proxyGet(event, config.aesRepositoryUrl, `/api/v1/registry/packages/${name}/releases`)
})
