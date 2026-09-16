import { clearSession } from '../../auth/session'

export default defineEventHandler((event) => {
  clearSession(event)
  return { ok: true }
})
