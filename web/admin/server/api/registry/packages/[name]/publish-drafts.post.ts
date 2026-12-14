/** Approve every never-published atom the package pins, in one step. */
export default defineEventHandler(async (event) => {
  const config = useRuntimeConfig()
  const name = encodeURIComponent(getRouterParam(event, 'name') ?? '')
  return proxyPost(event, config.aesRepositoryUrl, `/api/v1/registry/packages/${name}/publish-drafts`)
})
