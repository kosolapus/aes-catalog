/** Normalize protobuf / JSON timestamps to RFC3339 display strings. */
export function formatTime(value: unknown): string {
  if (value == null || value === '') return '—'

  if (typeof value === 'string') {
    const d = new Date(value)
    return Number.isNaN(d.getTime()) ? value : d.toISOString()
  }

  if (value instanceof Date) {
    return Number.isNaN(value.getTime()) ? '—' : value.toISOString()
  }

  if (typeof value === 'object') {
    const obj = value as Record<string, unknown>
    const seconds = obj.seconds ?? obj.Seconds
    const nanos = obj.nanos ?? obj.Nanos ?? 0
    if (seconds != null) {
      const sec = typeof seconds === 'string' ? Number(seconds) : Number(seconds)
      const ms = sec * 1000 + Math.floor(Number(nanos) / 1_000_000)
      const d = new Date(ms)
      return Number.isNaN(d.getTime()) ? '—' : d.toISOString()
    }
  }

  return String(value)
}

export function useFormatTime() {
  return { formatTime }
}
