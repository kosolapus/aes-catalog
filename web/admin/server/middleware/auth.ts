import {
  assertRole,
  authenticateAdmin,
  authRequired,
  requiredRoleForPath
} from '../utils/auth'

export default defineEventHandler(async (event) => {
  const path = getRequestURL(event).pathname
  const required = requiredRoleForPath(path, event.method)
  if (!required) return

  if (!authRequired(event)) return

  const info = await authenticateAdmin(event)
  assertRole(info, required)
  event.context.adminAuth = info
})
