import type { H3Event } from 'h3'
import type { FetchError } from 'ofetch'
import { readSession } from '../auth/session'
import { isAuthEnabled } from './auth'

function proxyError(err: unknown): never {
  const e = err as FetchError
  throw createError({
    statusCode: e.statusCode || e.response?.status || 502,
    statusMessage: e.statusMessage || 'Upstream request failed',
    data: e.data
  })
}

async function authHeaders(event: H3Event): Promise<Record<string, string>> {
  const headers: Record<string, string> = {}
  const auth = getRequestHeader(event, 'authorization')
  if (auth) headers.Authorization = auth
  const apiKey = getRequestHeader(event, 'x-api-key')
  if (apiKey) headers['X-API-Key'] = apiKey

  if (!headers.Authorization && isAuthEnabled(event)) {
    const session = await readSession(event)
    if (session?.idToken) {
      headers.Authorization = `Bearer ${session.idToken}`
    }
  }
  return headers
}

export async function proxyGet(event: H3Event, baseUrl: string, path: string) {
  const query = getQuery(event)
  const qs = new URLSearchParams()
  for (const [k, v] of Object.entries(query)) {
    if (v != null) qs.set(k, String(v))
  }
  const url = `${baseUrl}${path}${qs.toString() ? `?${qs}` : ''}`
  try {
    return await $fetch(url, { headers: await authHeaders(event) })
  } catch (err) {
    proxyError(err)
  }
}

export async function proxyPost(
  event: H3Event,
  baseUrl: string,
  path: string,
  bodyOverride?: Record<string, unknown>
) {
  const body = bodyOverride ?? await readBody(event)
  try {
    return await $fetch(`${baseUrl}${path}`, { method: 'POST', body, headers: await authHeaders(event) })
  } catch (err) {
    proxyError(err)
  }
}

export async function proxyPut(event: H3Event, baseUrl: string, path: string) {
  const body = await readBody(event)
  try {
    return await $fetch(`${baseUrl}${path}`, { method: 'PUT', body, headers: await authHeaders(event) })
  } catch (err) {
    proxyError(err)
  }
}

export async function proxyDelete(event: H3Event, baseUrl: string, path: string) {
  try {
    return await $fetch(`${baseUrl}${path}`, { method: 'DELETE', headers: await authHeaders(event) })
  } catch (err) {
    proxyError(err)
  }
}
