export default defineEventHandler(async () => {
  const config = useRuntimeConfig()
  const [artifacts, sources] = await Promise.allSettled([
    $fetch(`${config.aesRepositoryUrl}/api/v1/artifacts`),
    $fetch(`${config.aesRegistryUrl}/api/v1/tool-sources`)
  ])

  const artifactList
    = artifacts.status === 'fulfilled'
      ? ((artifacts.value as { artifacts?: Array<{ status?: string }> })?.artifacts ?? [])
      : []
  const statusCounts = new Map<string, number>()
  for (const a of artifactList) {
    const s = String(a.status ?? 'unknown')
    statusCounts.set(s, (statusCounts.get(s) ?? 0) + 1)
  }
  const artifactsByStatus = [...statusCounts.entries()].map(([status, count]) => ({ status, count }))

  const sourceList
    = sources.status === 'fulfilled'
      ? ((sources.value as { sources?: Array<{ status?: string }> })?.sources ?? [])
      : []
  const toolSourcesActive = sourceList.filter(s =>
    String(s.status ?? '').toLowerCase() === 'active'
  ).length
  const toolSourcesError = sourceList.filter(s =>
    String(s.status ?? '').toLowerCase() === 'error'
  ).length

  return {
    artifactsByStatus,
    pendingReviews: 0,
    toolSourcesActive,
    toolSourcesError,
    artifacts: artifacts.status === 'fulfilled' ? artifactList.length : -1,
    reviews: 0,
    toolSources: sources.status === 'fulfilled' ? sourceList.length : -1
  }
})
