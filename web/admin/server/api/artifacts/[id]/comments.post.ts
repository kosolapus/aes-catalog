import { authenticateAdmin } from '../../../utils/auth'

/** POST {body, version?}: a comment by the signed-in operator. */
export default defineEventHandler(async (event) => {
  const config = useRuntimeConfig()
  const id = getRouterParam(event, 'id')
  const { subject } = await authenticateAdmin(event)
  const body = (await readBody(event)) as Record<string, unknown> | null
  try {
    return await $fetch(`${config.aesRepositoryUrl}/api/v1/artifacts/${id}/comments`, {
      method: 'POST',
      body: { ...body, actor: subject }
    })
  } catch (err) {
    const e = err as { statusCode?: number, data?: unknown }
    throw createError({ statusCode: e.statusCode || 502, statusMessage: 'Upstream request failed', data: e.data })
  }
})
