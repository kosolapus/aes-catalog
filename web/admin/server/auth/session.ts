import type { H3Event } from 'h3'
import { SignJWT, jwtVerify } from 'jose'
import type { AuthSession } from './types'

const COOKIE = 'aes_admin_session'
const MAX_AGE = 60 * 60 * 8

function secret(event: H3Event): Uint8Array {
  const config = useRuntimeConfig(event)
  const raw = config.authSessionSecret || config.adminApiKeys || 'aes-dev-session-secret'
  return new TextEncoder().encode(raw)
}

export async function issueSession(event: H3Event, session: AuthSession): Promise<void> {
  const token = await new SignJWT({
    sub: session.subject,
    role: session.role,
    provider: session.provider
  })
    .setProtectedHeader({ alg: 'HS256' })
    .setIssuedAt()
    .setExpirationTime(`${MAX_AGE}s`)
    .sign(secret(event))

  setCookie(event, COOKIE, token, {
    httpOnly: true,
    sameSite: 'lax',
    secure: process.env.NODE_ENV === 'production',
    maxAge: MAX_AGE,
    path: '/'
  })
}

export async function readSession(event: H3Event): Promise<AuthSession | null> {
  const token = getCookie(event, COOKIE)
  if (!token) return null
  try {
    const { payload } = await jwtVerify(token, secret(event))
    const role = payload.role as AuthSession['role']
    const provider = payload.provider as AuthSession['provider']
    const subject = typeof payload.sub === 'string' ? payload.sub : ''
    if (!subject || !role || !provider) return null
    return { subject, role, provider }
  } catch {
    return null
  }
}

export function clearSession(event: H3Event): void {
  deleteCookie(event, COOKIE, { path: '/' })
}

export function sessionCookieName(): string {
  return COOKIE
}
