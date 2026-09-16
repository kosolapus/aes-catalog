export type DisplayField = {
  key: string
  value: string
}

function compactValue(value: unknown): string {
  if (value == null) return '—'
  if (typeof value === 'boolean') return value ? 'yes' : 'no'
  if (Array.isArray(value)) {
    return value.map(item => compactValue(item)).join(', ')
  }
  if (typeof value === 'object') {
    return Object.entries(value as Record<string, unknown>)
      .map(([key, val]) => `${key}: ${compactValue(val)}`)
      .join('; ')
  }
  return String(value)
}

/** Flatten nested objects into readable key/value rows for admin UI. */
export function flattenStruct(obj: unknown, prefix = ''): DisplayField[] {
  if (obj == null) {
    return prefix ? [{ key: prefix, value: '—' }] : []
  }
  if (typeof obj !== 'object') {
    return [{ key: prefix || 'value', value: String(obj) }]
  }
  if (Array.isArray(obj)) {
    if (obj.length === 0) {
      return [{ key: prefix || 'items', value: '—' }]
    }
    if (obj.every(item => item == null || typeof item !== 'object')) {
      return [{ key: prefix || 'items', value: obj.map(String).join(', ') }]
    }
    return obj.flatMap((item, index) =>
      flattenStruct(item, prefix ? `${prefix}[${index}]` : `[${index}]`)
    )
  }

  const entries = Object.entries(obj as Record<string, unknown>)
  if (entries.length === 0) {
    return [{ key: prefix || 'object', value: '—' }]
  }

  return entries.flatMap(([key, value]) => {
    const fullKey = prefix ? `${prefix}.${key}` : key
    if (value != null && typeof value === 'object' && !Array.isArray(value)) {
      const nested = Object.keys(value as Record<string, unknown>)
      if (nested.length > 0 && nested.length <= 6) {
        return flattenStruct(value, fullKey)
      }
    }
    return [{ key: fullKey, value: compactValue(value) }]
  })
}

export function useDisplayValue() {
  return { flattenStruct, compactValue }
}
