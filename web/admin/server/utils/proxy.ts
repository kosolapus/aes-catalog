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

export async function proxyGetBinary(event: H3Event, baseUrl: string, path: string) {
  const query = getQuery(event)
  const qs = new URLSearchParams()
  for (const [k, v] of Object.entries(query)) {
    if (v != null) qs.set(k, String(v))
  }
  const url = `${baseUrl}${path}${qs.toString() ? `?${qs}` : ''}`
  let res: Response
  try {
    res = await fetch(url, { headers: await authHeaders(event) })
  } catch (err) {
    proxyError(err)
  }
  if (!res.ok) {
    throw createError({
      statusCode: res.status,
      statusMessage: res.statusText || 'Upstream request failed'
    })
  }
  const ct = res.headers.get('content-type') || 'application/zip'
  const cd = res.headers.get('content-disposition')
  setHeader(event, 'content-type', ct)
  if (cd) setHeader(event, 'content-disposition', cd)
  // ArrayBuffer JSON-serializes to `{}`; send a real zip body.
  return send(event, Buffer.from(await res.arrayBuffer()))
}

/**
 * Forward the raw request body (multipart upload, zip) upstream and relay the
 * JSON or problem+json reply with its status code.
 */
export async function proxyPostRaw(event: H3Event, baseUrl: string, path: string) {
  const query = getQuery(event)
  const qs = new URLSearchParams()
  for (const [k, v] of Object.entries(query)) {
    if (v != null) qs.set(k, String(v))
  }
  const url = `${baseUrl}${path}${qs.toString() ? `?${qs}` : ''}`
  const raw = await readRawBody(event, false)
  const body = raw ? new Uint8Array(raw) : undefined
  const headers = await authHeaders(event)
  const ct = getRequestHeader(event, 'content-type')
  if (ct) headers['Content-Type'] = ct
  let res: Response
  try {
    res = await fetch(url, { method: 'POST', body, headers })
  } catch (err) {
    proxyError(err)
  }
  const text = await res.text()
  setResponseStatus(event, res.status)
  setHeader(event, 'content-type', res.headers.get('content-type') || 'application/json')
  return send(event, text)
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
