import { authenticateAdmin } from '../../../utils/auth'

/** Aggregate rating, the operator's own rating and comments for an atom. */
export default defineEventHandler(async (event) => {
  const config = useRuntimeConfig()
  const id = getRouterParam(event, 'id')
  const { subject } = await authenticateAdmin(event)
  const url = `${config.aesRepositoryUrl}/api/v1/artifacts/${id}/feedback?actor=${encodeURIComponent(subject)}`
  try {
    return await $fetch(url)
  } catch (err) {
    const e = err as { statusCode?: number, data?: unknown }
    throw createError({ statusCode: e.statusCode || 502, statusMessage: 'Upstream request failed', data: e.data })
  }
})
