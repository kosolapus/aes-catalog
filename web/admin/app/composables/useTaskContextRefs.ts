export type TaskContextFields = {
  domain: string
  stack: string
  skillLevel: string
  riskTolerance: string
  responsibility: string
}

function normalizeToken(s: string) {
  return s.trim().toLowerCase().replaceAll(' ', '-').replaceAll('_', '-')
}

export function refsToTaskContext(refs: string[]): TaskContextFields {
  const fields: TaskContextFields = {
    domain: '',
    stack: '',
    skillLevel: '',
    riskTolerance: '',
    responsibility: ''
  }
  const stackItems: string[] = []

  for (const raw of refs) {
    const ref = raw.trim()
    if (!ref) continue
    if (ref.startsWith('domain.')) {
      fields.domain = ref.slice('domain.'.length)
    } else if (ref.startsWith('stack.')) {
      stackItems.push(ref.slice('stack.'.length))
    } else if (ref === 'level.junior') {
      fields.skillLevel = 'junior'
    } else if (ref === 'level.mid') {
      fields.skillLevel = 'mid'
    } else if (ref === 'level.senior') {
      fields.skillLevel = 'senior'
    } else if (ref.startsWith('level.')) {
      fields.skillLevel = ref.slice('level.'.length)
    } else if (ref === 'risk.low') {
      fields.riskTolerance = 'low'
    } else if (ref === 'risk.medium') {
      fields.riskTolerance = 'medium'
    } else if (ref === 'risk.high') {
      fields.riskTolerance = 'high'
    } else if (ref.startsWith('risk.')) {
      fields.riskTolerance = ref.slice('risk.'.length)
    } else if (ref === 'action.read') {
      fields.responsibility = 'read'
    } else if (ref === 'action.write') {
      fields.responsibility = 'write'
    } else if (ref === 'action.read_write') {
      fields.responsibility = 'read_write'
    }
  }

  fields.stack = stackItems.join(', ')
  return fields
}

export function taskContextToRefs(fields: TaskContextFields): string[] {
  const refs: string[] = []
  const seen = new Set<string>()
  const add = (ref: string) => {
    if (!ref || seen.has(ref)) return
    seen.add(ref)
    refs.push(ref)
  }

  if (fields.domain.trim()) {
    add(`domain.${normalizeToken(fields.domain)}`)
  }

  for (const item of fields.stack.split(',').map(s => s.trim()).filter(Boolean)) {
    add(`stack.${normalizeToken(item)}`)
  }

  switch (fields.skillLevel.trim().toLowerCase()) {
    case 'junior':
    case 'jr':
      add('level.junior')
      break
    case 'mid':
    case 'middle':
      add('level.mid')
      break
    case 'senior':
    case 'sr':
      add('level.senior')
      break
    default:
      if (fields.skillLevel.trim()) {
        add(`level.${normalizeToken(fields.skillLevel)}`)
      }
  }

  switch (fields.riskTolerance.trim().toLowerCase()) {
    case 'low':
      add('risk.low')
      break
    case 'medium':
    case 'med':
      add('risk.medium')
      break
    case 'high':
      add('risk.high')
      break
    default:
      if (fields.riskTolerance.trim()) {
        add(`risk.${normalizeToken(fields.riskTolerance)}`)
      } else {
        add('risk.low')
      }
  }

  switch (fields.responsibility.trim().toLowerCase()) {
    case 'write':
    case 'mutating':
      add('action.write')
      break
    case 'read_write':
    case 'read-write':
      add('action.read_write')
      add('action.read')
      add('action.write')
      break
    case 'read':
    case 'read_only':
    case 'readonly':
      add('action.read')
      break
    default:
      if (fields.responsibility.trim()) {
        add(`action.${normalizeToken(fields.responsibility)}`)
      } else {
        add('action.read')
      }
  }

  return refs
}

const TASK_CONTEXT_PREFIXES = ['domain.', 'stack.', 'level.', 'risk.', 'action.'] as const

/** Keep non-task-context refs (package.*, kind.*, source.*, …) when saving metadata. */
export function mergeTaskContextRefs(existing: string[], fields: TaskContextFields): string[] {
  const preserved = (existing ?? []).filter((ref) => {
    const r = ref.trim()
    if (!r) return false
    return !TASK_CONTEXT_PREFIXES.some(p => r.startsWith(p))
  })
  const next = taskContextToRefs(fields)
  const seen = new Set<string>()
  const out: string[] = []
  for (const ref of [...preserved, ...next]) {
    if (seen.has(ref)) continue
    seen.add(ref)
    out.push(ref)
  }
  return out
}
