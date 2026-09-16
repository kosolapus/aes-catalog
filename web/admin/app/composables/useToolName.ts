/** Strip federated source UUID prefix from namespaced tool names. */
export function humanizeToolName(raw: unknown): string {
  const name = String(raw ?? '')
  const idx = name.indexOf('__')
  if (idx > 0 && /^[\w-]+$/.test(name.slice(0, idx))) {
    return name.slice(idx + 2)
  }
  return name || '—'
}

export function toolSourceId(raw: unknown): string | null {
  const name = String(raw ?? '')
  const idx = name.indexOf('__')
  if (idx > 0 && /^[\w-]+$/.test(name.slice(0, idx))) {
    return name.slice(0, idx)
  }
  return null
}

export function useToolName() {
  return { humanizeToolName, toolSourceId }
}
