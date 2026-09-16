import { issueSession } from '../../auth/session'
import { authenticateWithProviders } from '../../auth/registry'
import { authRequired } from '../../utils/auth'

export default defineEventHandler(async (event) => {
  if (!authRequired(event)) {
    throw createError({ statusCode: 400, statusMessage: 'Auth disabled' })
  }
  const body = await readBody<{ provider?: string, username?: string, password?: string, apiKey?: string }>(event)
  const provider = body.provider || 'local'

  let credential: string
  if (provider === 'local') {
    if (!body.username || !body.password) {
      throw createError({ statusCode: 400, statusMessage: 'Missing credentials' })
    }
    credential = `${body.username}:${body.password}`
  } else if (provider === 'api_key') {
    credential = body.apiKey || ''
  } else {
    throw createError({ statusCode: 400, statusMessage: 'Unsupported provider' })
  }

  const session = await authenticateWithProviders(event, credential)
  if (!session) {
    throw createError({ statusCode: 401, statusMessage: 'Invalid credentials' })
  }
  await issueSession(event, session)
  return { subject: session.subject, role: session.role, provider: session.provider }
})
