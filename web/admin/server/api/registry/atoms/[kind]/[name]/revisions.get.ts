/** Content-addressed revisions and the contract of one atom. */
export default defineEventHandler(async (event) => {
  const config = useRuntimeConfig()
  const kind = encodeURIComponent(getRouterParam(event, 'kind') ?? '')
  const name = encodeURIComponent(getRouterParam(event, 'name') ?? '')
  return proxyGet(event, config.aesRepositoryUrl, `/api/v1/registry/atoms/${kind}/${name}/revisions`)
})
