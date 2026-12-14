import { createRemoteJWKSet, jwtVerify } from 'jose'
import { issueSession } from '../../../auth/session'
import { roleFromOidcClaims } from '../../../auth/providers/oidc'

const STATE_COOKIE = 'aes_oidc_state'
const VERIFIER_COOKIE = 'aes_oidc_verifier'

export default defineEventHandler(async (event) => {
  const query = getQuery(event)
  const code = String(query.code || '')
  const state = String(query.state || '')
  const savedState = getCookie(event, STATE_COOKIE)
  const verifier = getCookie(event, VERIFIER_COOKIE)
  if (!code || !state || state !== savedState || !verifier) {
    throw createError({ statusCode: 400, statusMessage: 'Invalid OIDC callback' })
  }

  const config = useRuntimeConfig(event)
  const issuer = config.adminOidcIssuer!.replace(/\/$/, '')
  const discoveryRes = await fetch(`${issuer}/.well-known/openid-configuration`)
  const discovery = await discoveryRes.json() as { token_endpoint?: string, jwks_uri?: string }
  if (!discovery.token_endpoint || !discovery.jwks_uri) {
    throw createError({ statusCode: 500, statusMessage: 'OIDC discovery failed' })
  }

  const redirectUri = `${getRequestURL(event).origin}/api/auth/oidc/callback`
  const body = new URLSearchParams({
    grant_type: 'authorization_code',
    code,
    redirect_uri: redirectUri,
    client_id: config.adminOidcClientId || 'aes-admin-ui',
    code_verifier: verifier
  })
  if (config.adminOidcClientSecret) {
    body.set('client_secret', config.adminOidcClientSecret)
  }

  const tokenRes = await fetch(discovery.token_endpoint, {
    method: 'POST',
    headers: { 'Content-Type': 'application/x-www-form-urlencoded' },
    body
  })
  if (!tokenRes.ok) {
    throw createError({ statusCode: 401, statusMessage: 'Token exchange failed' })
  }
  const tokens = await tokenRes.json() as { id_token?: string }
  if (!tokens.id_token) {
    throw createError({ statusCode: 401, statusMessage: 'Missing id_token' })
  }

  const jwks = createRemoteJWKSet(new URL(discovery.jwks_uri))
  const { payload } = await jwtVerify(tokens.id_token, jwks, {
    issuer,
    audience: config.adminOidcAudience
  })
  const role = roleFromOidcClaims(payload)
  if (!role) {
    throw createError({ statusCode: 403, statusMessage: 'Missing role claim' })
  }
  const subject = typeof payload.sub === 'string' ? payload.sub : 'oidc'
  await issueSession(event, { subject, role, provider: 'oidc', idToken: tokens.id_token })

  deleteCookie(event, STATE_COOKIE, { path: '/' })
  deleteCookie(event, VERIFIER_COOKIE, { path: '/' })

  const redirect = getCookie(event, 'aes_login_redirect') || '/'
  deleteCookie(event, 'aes_login_redirect', { path: '/' })
  return sendRedirect(event, redirect)
})
