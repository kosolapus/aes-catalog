import type { H3Event } from 'h3'
import type { AuthMode } from './types'

export function resolveAuthMode(event?: H3Event): AuthMode {
  const config = event ? useRuntimeConfig(event) : useRuntimeConfig()
  const explicit = String(config.authMode || '').toLowerCase()
  if (explicit === 'disabled' || explicit === 'required' || explicit === 'optional') {
    return explicit as AuthMode
  }
  const providers = String(config.authProviders || '')
  const hasOidc = Boolean(config.adminOidcIssuer && config.adminOidcAudience)
  const hasLocal = Boolean(config.authLocalUsers)
  const hasApiKeys = Boolean(config.adminApiKeys)
  if (!providers && !hasOidc && !hasLocal && !hasApiKeys) {
    return 'disabled'
  }
  return 'required'
}

export function isAuthEnabled(event?: H3Event): boolean {
  return resolveAuthMode(event) !== 'disabled'
}

export function enabledProviderIds(event?: H3Event): string[] {
  const config = event ? useRuntimeConfig(event) : useRuntimeConfig()
  const raw = String(config.authProviders || '').trim()
  if (raw) {
    return raw.split(',').map(s => s.trim()).filter(Boolean)
  }
  const ids: string[] = []
  if (config.adminOidcIssuer && config.adminOidcAudience) ids.push('oidc')
  if (config.authLocalUsers) ids.push('local')
  if (config.adminApiKeys) ids.push('api_key')
  return ids
}
