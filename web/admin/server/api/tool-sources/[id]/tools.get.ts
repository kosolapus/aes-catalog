export default defineEventHandler(async (event) => {
  const config = useRuntimeConfig()
  const id = getRouterParam(event, 'id')
  const raw = await proxyGet(event, config.aesRegistryUrl, `/api/v1/tool-sources/${id}/tools`) as {
    tools?: Array<Record<string, unknown>>
  }
  const tools = (raw.tools ?? []).map(tool => ({
    ...tool,
    catalogLinked: true,
    registryCached: true
  }))
  return { tools }
})
