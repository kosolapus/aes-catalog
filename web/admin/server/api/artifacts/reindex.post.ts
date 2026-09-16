export default defineEventHandler(async (event) => {
  const config = useRuntimeConfig()
  return proxyPost(event, config.aesRepositoryUrl, '/api/v1/artifacts:reindex-embeddings', {})
})
