import type { H3Event } from 'h3'
import { createHash, randomBytes } from 'node:crypto'
import type { AdminRole, AdminAuthInfo } from '../auth/types'
import { isAuthEnabled, resolveAuthMode } from '../auth/config'
import { authenticateWithProviders } from '../auth/registry'
import { readSession } from '../auth/session'

export type { AdminRole, AdminAuthInfo }

const roleRank: Record<AdminRole, number> = {
  agent: 1,
  reviewer: 2,
  admin: 3
}

export function coversRole(holder: AdminRole, required: AdminRole): boolean {
  return roleRank[holder] >= roleRank[required]
}

export function extractCredential(event: H3Event): string {
  const auth = getRequestHeader(event, 'authorization')
  if (auth?.toLowerCase().startsWith('bearer ')) {
    return auth.slice(7).trim()
  }
  const apiKey = getRequestHeader(event, 'x-api-key')
  if (apiKey) return apiKey
  const cookie = getCookie(event, 'aes_admin_session')
  return cookie ?? ''
}

export async function authenticateAdmin(event: H3Event): Promise<AdminAuthInfo> {
  if (!isAuthEnabled(event)) {
    return { subject: 'dev-open', role: 'admin' }
  }

  const session = await readSession(event)
  if (session) {
    return { subject: session.subject, role: session.role }
  }

  const credential = extractCredential(event)
  if (!credential) {
    throw createError({ statusCode: 401, statusMessage: 'Unauthorized' })
  }

  const fromProviders = await authenticateWithProviders(event, credential)
  if (fromProviders) {
    return { subject: fromProviders.subject, role: fromProviders.role }
  }

  throw createError({ statusCode: 401, statusMessage: 'Unauthorized' })
}

export function requiredRoleForPath(path: string, method: string): AdminRole | null {
  if (!path.startsWith('/api/') || path === '/api/health') return null
  if (path.startsWith('/api/auth/')) return null

  const m = method.toUpperCase()
  if (path.startsWith('/api/ontology/') && m !== 'GET') return 'admin'
  if (path.startsWith('/api/tool-sources') && (m === 'POST' || m === 'DELETE' || m === 'PUT')) {
    return 'admin'
  }
  if (path.includes('/verdict') && m === 'POST') return 'reviewer'
  return 'reviewer'
}

export function assertRole(info: AdminAuthInfo, required: AdminRole): void {
  if (!coversRole(info.role, required)) {
    throw createError({ statusCode: 403, statusMessage: 'Forbidden' })
  }
}

export function authRequired(event: H3Event): boolean {
  return resolveAuthMode(event) === 'required'
}

export { isAuthEnabled, resolveAuthMode }

declare module 'h3' {
  interface H3EventContext {
    adminAuth?: AdminAuthInfo
  }
}

export function pkceChallenge(verifier: string): string {
  return createHash('sha256').update(verifier).digest('base64url')
}

export function randomState(): string {
  return randomBytes(16).toString('hex')
}
