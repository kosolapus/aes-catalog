/** Strip protobuf enum prefix for display, e.g. ENTITY_KIND_DSL_TOOL → DSL_TOOL */
export function formatEnum(value: string | undefined | null, prefix?: string): string {
  if (!value) return '—'
  if (prefix && value.startsWith(prefix)) {
    return value.slice(prefix.length)
  }
  const idx = value.indexOf('_')
  if (idx === -1) return value
  const second = value.indexOf('_', idx + 1)
  return second === -1 ? value.slice(idx + 1) : value.slice(second + 1)
}

export function useFormatEnum() {
  return { formatEnum }
}
