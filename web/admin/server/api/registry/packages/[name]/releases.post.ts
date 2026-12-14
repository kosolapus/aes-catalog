/** Plan (dry_run) or publish a package release. */
export default defineEventHandler(async (event) => {
  const config = useRuntimeConfig()
  const name = encodeURIComponent(getRouterParam(event, 'name') ?? '')
  return proxyPost(event, config.aesRepositoryUrl, `/api/v1/registry/packages/${name}/releases`)
})
