import { readSession } from '../../auth/session'
import { isAuthEnabled } from '../../utils/auth'

export default defineEventHandler(async (event) => {
  if (!isAuthEnabled(event)) {
    return { enabled: false, subject: 'dev-open', role: 'admin' }
  }
  const session = await readSession(event)
  if (!session) {
    throw createError({ statusCode: 401, statusMessage: 'Unauthorized' })
  }
  return { enabled: true, subject: session.subject, role: session.role, provider: session.provider }
})
