export default defineEventHandler(async (event) => {
  const id = getRouterParam(event, 'id')
  const config = useRuntimeConfig()
  const body = await readBody(event)
  return proxyPost(event, config.aesRegistryUrl, `/api/v1/tool-sources/${id}/integration-skill`, body ?? {})
})
