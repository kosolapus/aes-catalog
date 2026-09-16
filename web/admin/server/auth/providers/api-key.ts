import type { H3Event } from 'h3'
import type { AdminRole, AuthProvider, AuthSession } from '../types'

const roleRank: Record<AdminRole, number> = {
  agent: 1,
  reviewer: 2,
  admin: 3
}

function parseApiKeys(raw: string): Map<string, AdminRole> {
  const out = new Map<string, AdminRole>()
  for (const pair of raw.split(',')) {
    const trimmed = pair.trim()
    if (!trimmed) continue
    const idx = trimmed.indexOf(':')
    if (idx <= 0) continue
    const key = trimmed.slice(0, idx)
    const role = trimmed.slice(idx + 1) as AdminRole
    if (roleRank[role]) out.set(key, role)
  }
  return out
}

export const apiKeyProvider: AuthProvider = {
  id: 'api_key',
  showInLoginUi: false,
  supportsBrowserLogin: false,
  async authenticate(credential: string, event?: H3Event): Promise<AuthSession | null> {
    if (!event || credential.split('.').length === 3) return null
    const config = useRuntimeConfig(event)
    const role = parseApiKeys(config.adminApiKeys || '').get(credential)
    if (!role) return null
    return { subject: `api-key:${credential}`, role, provider: 'api_key' }
  }
}
