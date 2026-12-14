import { authenticateAdmin } from '../../../utils/auth'

/** PUT {score, note}: the operator's own rating (1..5), upserted per actor. */
export default defineEventHandler(async (event) => {
  const config = useRuntimeConfig()
  const id = getRouterParam(event, 'id')
  const { subject } = await authenticateAdmin(event)
  const body = (await readBody(event)) as Record<string, unknown> | null
  try {
    return await $fetch(`${config.aesRepositoryUrl}/api/v1/artifacts/${id}/rating`, {
      method: 'PUT',
      body: { ...body, actor: subject }
    })
  } catch (err) {
    const e = err as { statusCode?: number, data?: unknown }
    throw createError({ statusCode: e.statusCode || 502, statusMessage: 'Upstream request failed', data: e.data })
  }
})
