import { createHash, timingSafeEqual } from 'node:crypto'
import type { H3Event } from 'h3'
import type { AdminRole, AuthProvider, AuthSession } from '../types'

function parseUsers(raw: string): Map<string, { hash: string, role: AdminRole }> {
  const out = new Map<string, { hash: string, role: AdminRole }>()
  for (const pair of raw.split(',')) {
    const trimmed = pair.trim()
    if (!trimmed) continue
    const parts = trimmed.split(':')
    if (parts.length < 3) continue
    const [user, hash, role] = parts
    if (user && hash && (role === 'admin' || role === 'reviewer' || role === 'agent')) {
      out.set(user, { hash, role })
    }
  }
  return out
}

function sha256(value: string): string {
  return createHash('sha256').update(value).digest('hex')
}

export const localProvider: AuthProvider = {
  id: 'local',
  showInLoginUi: true,
  supportsBrowserLogin: true,
  async authenticate(credential: string, event?: H3Event): Promise<AuthSession | null> {
    if (!event) return null
    const config = useRuntimeConfig(event)
    const users = parseUsers(config.authLocalUsers || '')
    if (users.size === 0) return null

    const sep = credential.indexOf(':')
    if (sep <= 0) return null
    const username = credential.slice(0, sep)
    const password = credential.slice(sep + 1)
    const entry = users.get(username)
    if (!entry) return null

    const digest = sha256(password)
    try {
      const ok = timingSafeEqual(Buffer.from(digest), Buffer.from(entry.hash))
      if (!ok) return null
    } catch {
      if (digest !== entry.hash) return null
    }
    return { subject: username, role: entry.role, provider: 'local' }
  }
}
