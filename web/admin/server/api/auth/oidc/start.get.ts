import { pkceChallenge, randomState } from '../../../utils/auth'
import { getProvider } from '../../../auth/registry'

const STATE_COOKIE = 'aes_oidc_state'
const VERIFIER_COOKIE = 'aes_oidc_verifier'

export default defineEventHandler(async (event) => {
  const provider = getProvider(event, 'oidc')
  if (!provider) {
    throw createError({ statusCode: 404, statusMessage: 'OIDC not configured' })
  }
  const config = useRuntimeConfig(event)
  const issuer = config.adminOidcIssuer!.replace(/\/$/, '')
  const discoveryRes = await fetch(`${issuer}/.well-known/openid-configuration`)
  const discovery = await discoveryRes.json() as { authorization_endpoint?: string }
  if (!discovery.authorization_endpoint) {
    throw createError({ statusCode: 500, statusMessage: 'OIDC discovery failed' })
  }

  const state = randomState()
  const { randomBytes } = await import('node:crypto')
  const verifier = randomBytes(32).toString('base64url')
  const redirectUri = `${getRequestURL(event).origin}/api/auth/oidc/callback`
  setCookie(event, STATE_COOKIE, state, { httpOnly: true, sameSite: 'lax', path: '/', maxAge: 600 })
  setCookie(event, VERIFIER_COOKIE, verifier, { httpOnly: true, sameSite: 'lax', path: '/', maxAge: 600 })

  const params = new URLSearchParams({
    response_type: 'code',
    client_id: config.adminOidcClientId || 'aes-admin-ui',
    redirect_uri: redirectUri,
    scope: 'openid profile email',
    state,
    code_challenge: pkceChallenge(verifier),
    code_challenge_method: 'S256'
  })
  return sendRedirect(event, `${discovery.authorization_endpoint}?${params}`)
})
