/**
 * Package pin parse/serialize for Admin package-first UI.
 *
 * A pin is `{kind, id, version}` plus two optional delivery knobs:
 *  - `alias` — file name inside the bundle (`skills/<alias>/SKILL.md`), so a
 *    catalog atom can ship under a package-local name;
 *  - `role`  — `agents-md` renders a prompt as the bundle's root AGENTS.md.
 */

export const PIN_ROLE_AGENTS_MD = 'agents-md'
export const AGENTS_MD_FILE = 'AGENTS.md'

export type PackagePin = {
  kind: string
  id: string
  version: string
  alias?: string
  role?: string
}

export function parsePackagePins(raw: unknown): PackagePin[] {
  if (!Array.isArray(raw)) return []
  const out: PackagePin[] = []
  for (const p of raw) {
    if (typeof p === 'string') {
      const [kindRest = '', version = ''] = p.split('@')
      const [kind = '', id = ''] = kindRest.split(':')
      if (kind && id) out.push({ kind, id, version })
      continue
    }
    if (p && typeof p === 'object') {
      const obj = p as Record<string, unknown>
      const kind = String(obj.kind ?? '')
      const id = String(obj.id ?? '')
      const version = String(obj.version ?? '')
      if (!kind || !id) continue
      const pin: PackagePin = { kind, id, version }
      if (obj.alias) pin.alias = String(obj.alias)
      if (obj.role) pin.role = String(obj.role)
      out.push(pin)
    }
  }
  return out
}

export type SerializedPin = { kind: string, id: string, version: string, alias?: string, role?: string }

export function serializePackagePins(pins: PackagePin[]): SerializedPin[] {
  return pins
    .filter(p => p.kind.trim() && p.id.trim())
    .map((p) => {
      const out: SerializedPin = {
        kind: p.kind.trim(),
        id: p.id.trim(),
        version: p.version.trim()
      }
      const alias = (p.alias ?? '').trim()
      const role = (p.role ?? '').trim()
      if (alias) out.alias = alias
      if (role) out.role = role
      return out
    })
}

export function packageContentFromPins(
  pins: PackagePin[],
  changelog: string,
  previous?: Record<string, unknown>
): Record<string, unknown> {
  return {
    ...previous,
    catalog_kind: 'package',
    pins: serializePackagePins(pins),
    changelog
  }
}

/** Slug the harness sees for a pin: alias when set, otherwise the atom name. */
export function pinExportName(pin: Pick<PackagePin, 'id' | 'alias'>): string {
  return (pin.alias ?? '').trim() || pin.id
}

/**
 * Where a pin lands in a cursor-plugin bundle. `delivery` is the prompt
 * delivery (agent | command) when the kind is `prompt`.
 */
export function pinExportPath(pin: PackagePin, delivery?: string): string {
  if (pin.role === PIN_ROLE_AGENTS_MD) return AGENTS_MD_FILE
  const name = pinExportName(pin)
  switch (pin.kind) {
    case 'rule': return `rules/${name}.mdc`
    case 'skill': return `skills/${name}/SKILL.md`
    case 'prompt': return delivery === 'agent' ? `agents/${name}.md` : `commands/${name}.md`
    case 'tool': return 'mcp.json'
    case 'openspec_change': return `openspec/changes/${name}/`
    default: return name
  }
}

/** Cursor plugin-template grammar for names/aliases. */
export const ALIAS_RE = /^[a-z0-9][a-z0-9._-]*$/

export function aliasValid(alias: string): boolean {
  return alias === '' || ALIAS_RE.test(alias)
}
