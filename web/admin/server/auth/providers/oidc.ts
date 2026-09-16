import type { H3Event } from 'h3'
import { createRemoteJWKSet, jwtVerify, type JWTPayload } from 'jose'
import type { AdminRole, AuthProvider, AuthSession } from '../types'

const roleRank: Record<AdminRole, number> = {
  agent: 1,
  reviewer: 2,
  admin: 3
}

function roleFromClaims(payload: JWTPayload): AdminRole | null {
  const direct = payload.role
  if (typeof direct === 'string' && roleRank[direct as AdminRole]) {
    return direct as AdminRole
  }
  const realm = payload.realm_access as { roles?: string[] } | undefined
  const groups = Array.isArray(payload.groups) ? payload.groups : []
  const names = [...(realm?.roles ?? []), ...groups]
  let best: AdminRole | null = null
  for (const name of names) {
    const role = String(name).toLowerCase() as AdminRole
    if (roleRank[role] && (!best || roleRank[role] > roleRank[best])) {
      best = role
    }
  }
  return best
}

let jwks: ReturnType<typeof createRemoteJWKSet> | null = null
let jwksIssuer = ''

export const oidcProvider: AuthProvider = {
  id: 'oidc',
  showInLoginUi: true,
  supportsBrowserLogin: true,
  async authenticate(credential: string, event?: H3Event): Promise<AuthSession | null> {
    if (!event || credential.split('.').length !== 3) return null
    const config = useRuntimeConfig(event)
    const issuer = config.adminOidcIssuer
    const audience = config.adminOidcAudience
    if (!issuer || !audience) return null

    if (jwks === null || jwksIssuer !== issuer) {
      const discovery = `${issuer.replace(/\/$/, '')}/.well-known/openid-configuration`
      const res = await fetch(discovery)
      if (!res.ok) return null
      const doc = (await res.json()) as { jwks_uri?: string }
      if (!doc.jwks_uri) return null
      jwks = createRemoteJWKSet(new URL(doc.jwks_uri))
      jwksIssuer = issuer
    }

    try {
      const { payload } = await jwtVerify(credential, jwks, { issuer, audience })
      const role = roleFromClaims(payload)
      if (!role) return null
      const subject = typeof payload.sub === 'string' ? payload.sub : 'oidc'
      return { subject, role, provider: 'oidc', idToken: credential }
    } catch {
      return null
    }
  }
}

export function roleFromOidcClaims(payload: JWTPayload): AdminRole | null {
  return roleFromClaims(payload)
}
