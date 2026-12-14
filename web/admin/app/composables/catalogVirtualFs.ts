/**
 * Virtual filesystem projection of catalog artifact content JSON.
 * Paths are editor-local; fold/unfold keeps catalog_kind shapes as SoT.
 */

export type CatalogKind = 'skill' | 'rule' | 'prompt' | 'tool' | 'package' | 'openspec_change' | 'openspec_document' | 'unknown'

export type VirtualFiles = Record<string, string>

export function detectCatalogKind(content: Record<string, unknown> | null | undefined, artifactType?: string): CatalogKind {
  const ck = String(content?.catalog_kind ?? '').toLowerCase()
  if (ck === 'skill' || ck === 'rule' || ck === 'prompt' || ck === 'tool' || ck === 'package' || ck === 'openspec_change' || ck === 'openspec_document') {
    return ck
  }
  const t = String(artifactType ?? '').toUpperCase()
  if (t.includes('SKILL')) return 'skill'
  if (t.includes('RULE')) return 'rule'
  if (t.includes('PROMPT')) return 'prompt'
  if (t.includes('TOOL')) return 'tool'
  if (t.includes('PACKAGE')) return 'package'
  if (t.includes('OPENSPEC')) return 'openspec_document'
  return 'unknown'
}

export function languageForPath(path: string): string {
  const lower = path.toLowerCase()
  if (lower.endsWith('.json')) return 'json'
  if (lower.endsWith('.md') || lower.endsWith('.mdc')) return 'markdown'
  if (lower.endsWith('.ts') || lower.endsWith('.tsx')) return 'typescript'
  if (lower.endsWith('.js') || lower.endsWith('.mjs') || lower.endsWith('.cjs')) return 'javascript'
  if (lower.endsWith('.py')) return 'python'
  if (lower.endsWith('.sh') || lower.endsWith('.bash')) return 'shell'
  if (lower.endsWith('.yml') || lower.endsWith('.yaml')) return 'yaml'
  if (lower.endsWith('.css')) return 'css'
  if (lower.endsWith('.html') || lower.endsWith('.htm')) return 'html'
  if (lower.endsWith('.go')) return 'go'
  return 'plaintext'
}

/** Prose (.md/.mdc) → rich markdown editor; everything else → monospace source. */
export type CatalogEditorSurface = 'prose' | 'code'

export function editorSurfaceForPath(path: string, language?: string): CatalogEditorSurface {
  const lang = (language || languageForPath(path)).toLowerCase()
  if (lang === 'markdown') return 'prose'
  const lower = path.toLowerCase()
  if (lower.endsWith('.md') || lower.endsWith('.mdc')) return 'prose'
  return 'code'
}

/**
 * Split YAML frontmatter from markdown so TipTap never sees `---` fences
 * (it treats them as HR / drops them and corrupts SKILL.md / RULE.mdc).
 */
export function splitMarkdownSource(text: string): { frontMatterText: string | null, body: string } {
  if (!text.startsWith('---')) {
    return { frontMatterText: null, body: text }
  }
  const end = text.indexOf('\n---', 3)
  if (end === -1) {
    return { frontMatterText: null, body: text }
  }
  const frontMatterText = text.slice(3, end).replace(/^\n/, '').replace(/\n$/, '')
  const body = text.slice(end + 4).replace(/^\n+/, '')
  return { frontMatterText, body }
}

export function joinMarkdownSource(frontMatterText: string | null, body: string): string {
  if (frontMatterText == null) return body
  const fm = frontMatterText.replace(/^\n+|\n+$/g, '')
  const b = body.replace(/^\n+/, '')
  return `---\n${fm}\n---\n\n${b}`
}

export function contentToFiles(content: Record<string, unknown>, kind: CatalogKind): VirtualFiles {
  switch (kind) {
    case 'skill':
      return skillToFiles(content)
    case 'rule':
      return ruleToFiles(content)
    case 'prompt':
      return promptToFiles(content)
    case 'tool':
      return toolToFiles(content)
    case 'package':
      return {
        'package.json': JSON.stringify({
          pins: content.pins ?? [],
          changelog: content.changelog ?? ''
        }, null, 2) + '\n'
      }
    case 'openspec_change':
      return {
        'change.json': JSON.stringify({
          change_id: content.change_id ?? '',
          meta: content.meta ?? {},
          artifacts: content.artifacts ?? []
        }, null, 2) + '\n'
      }
    case 'openspec_document':
      return {
        [`${String(content.role || 'document')}.md`]: String(content.body ?? '')
      }
    default:
      return { 'content.json': JSON.stringify(content ?? {}, null, 2) + '\n' }
  }
}

export function filesToContent(files: VirtualFiles, kind: CatalogKind, previous?: Record<string, unknown>): Record<string, unknown> {
  switch (kind) {
    case 'skill':
      return filesToSkill(files)
    case 'rule':
      return filesToRule(files)
    case 'prompt':
      return filesToPrompt(files)
    case 'tool':
      return filesToTool(files)
    case 'package': {
      const parsed = parseJsonObject(files['package.json'] ?? '{}')
      return {
        catalog_kind: 'package',
        pins: parsed.pins ?? [],
        changelog: String(parsed.changelog ?? '')
      }
    }
    case 'openspec_change': {
      const parsed = parseJsonObject(files['change.json'] ?? '{}')
      return {
        catalog_kind: 'openspec_change',
        change_id: String(parsed.change_id ?? ''),
        meta: parsed.meta ?? {},
        artifacts: Array.isArray(parsed.artifacts) ? parsed.artifacts : []
      }
    }
    case 'openspec_document': {
      const role = String(previous?.role || 'document')
      const path = Object.keys(files).find(p => p.endsWith('.md')) || `${role}.md`
      return {
        ...previous,
        catalog_kind: 'openspec_document',
        role,
        body: files[path] ?? ''
      }
    }
    default:
      return parseJsonObject(files['content.json'] ?? '{}')
  }
}

export function defaultActivePath(kind: CatalogKind, files: VirtualFiles): string {
  const preferred: Record<CatalogKind, string[]> = {
    skill: ['SKILL.md'],
    rule: ['RULE.mdc'],
    prompt: ['PROMPT.md'],
    tool: [...Object.keys(files).filter(p => p.startsWith('tools/')), 'tool.json'],
    package: ['package.json'],
    openspec_change: ['change.json'],
    openspec_document: Object.keys(files).filter(p => p.endsWith('.md')),
    unknown: ['content.json']
  }
  for (const p of preferred[kind] ?? []) {
    if (p in files) return p
  }
  return Object.keys(files).sort()[0] ?? 'content.json'
}

/**
 * A `script` tool is edited as its source file `tools/<script_file>` (what the
 * bundle ships) plus `tool.json` with the metadata; the script body itself is
 * kept out of the JSON so it is never edited twice.
 */
function toolToFiles(content: Record<string, unknown>): VirtualFiles {
  const scriptFile = typeof content.script_file === 'string' ? content.script_file : ''
  if (content.backend !== 'script' || !scriptFile) {
    return { 'tool.json': JSON.stringify(content ?? {}, null, 2) + '\n' }
  }
  const meta = Object.fromEntries(Object.entries(content).filter(([k]) => k !== 'script'))
  return {
    [`tools/${scriptFile}`]: String(content.script ?? ''),
    'tool.json': JSON.stringify(meta, null, 2) + '\n'
  }
}

function filesToTool(files: VirtualFiles): Record<string, unknown> {
  const meta = parseJsonObject(files['tool.json'] ?? '{}')
  const scriptPath = Object.keys(files).find(p => p.startsWith('tools/'))
  if (scriptPath) {
    meta.script = files[scriptPath] ?? ''
    meta.script_file = scriptPath.slice('tools/'.length)
    meta.backend = 'script'
  }
  return { ...meta, catalog_kind: 'tool' }
}

export function canAddScript(kind: CatalogKind): boolean {
  return kind === 'skill'
}

export function suggestScriptPath(files: VirtualFiles, name = 'script.sh'): string {
  const base = name.replace(/^\/+/, '').replace(/\.\./g, '')
  const path = base.startsWith('scripts/') ? base : `scripts/${base}`
  if (!(path in files)) return path
  let i = 2
  while (`${path.replace(/(\.[^.]+)?$/, `-${i}$1`)}` in files) i++
  const dot = path.lastIndexOf('.')
  if (dot > path.lastIndexOf('/')) {
    return `${path.slice(0, dot)}-${i}${path.slice(dot)}`
  }
  return `${path}-${i}`
}

function skillToFiles(content: Record<string, unknown>): VirtualFiles {
  const fm = (content.front_matter ?? {}) as Record<string, unknown>
  const body = String(content.body ?? '')
  const files: VirtualFiles = {
    'SKILL.md': serializeFrontMatter(fm) + body
  }
  const scripts = (content.scripts ?? {}) as Record<string, unknown>
  for (const [rel, text] of Object.entries(scripts)) {
    const path = sanitizeRel(rel)
    if (!path) continue
    files[path.startsWith('scripts/') ? path : `scripts/${path}`] = String(text ?? '')
  }
  return files
}

function filesToSkill(files: VirtualFiles): Record<string, unknown> {
  const skillMd = files['SKILL.md'] ?? '---\n---\n'
  const { frontMatter, body } = parseFrontMatter(skillMd)
  const scripts: Record<string, string> = {}
  for (const [path, text] of Object.entries(files)) {
    if (path === 'SKILL.md') continue
    const rel = path.startsWith('scripts/') ? path.slice('scripts/'.length) : path
    if (!rel || rel.includes('..')) continue
    scripts[rel] = text
  }
  return {
    catalog_kind: 'skill',
    front_matter: frontMatter,
    body,
    scripts
  }
}

function ruleToFiles(content: Record<string, unknown>): VirtualFiles {
  const fm: Record<string, unknown> = {}
  if (content.always_apply != null) fm.alwaysApply = Boolean(content.always_apply)
  if (Array.isArray(content.globs) && content.globs.length) {
    fm.globs = content.globs.map(String)
  }
  return {
    'RULE.mdc': serializeFrontMatter(fm) + String(content.body ?? '')
  }
}

function filesToRule(files: VirtualFiles): Record<string, unknown> {
  const { frontMatter, body } = parseFrontMatter(files['RULE.mdc'] ?? '---\n---\n')
  const globsRaw = frontMatter.globs
  let globs: string[] = []
  if (Array.isArray(globsRaw)) globs = globsRaw.map(String)
  else if (typeof globsRaw === 'string' && globsRaw.trim()) {
    globs = globsRaw.split(/[,\n]/).map(s => s.trim()).filter(Boolean)
  }
  return {
    catalog_kind: 'rule',
    body,
    always_apply: String(frontMatter.alwaysApply ?? frontMatter.always_apply ?? 'false') === 'true'
      || frontMatter.alwaysApply === true,
    globs
  }
}

/**
 * Prompt front matter: `delivery` (agent | command) decides whether the
 * export lands in `agents/` or `commands/`; the remaining keys (model,
 * readonly, ...) are passed through as harness fields.
 */
const PROMPT_IDENTITY_KEYS = new Set(['delivery', 'role', 'variables'])

function promptToFiles(content: Record<string, unknown>): VirtualFiles {
  const fm: Record<string, unknown> = {}
  fm.delivery = String(content.delivery || 'command')
  if (content.role) fm.role = content.role
  if (Array.isArray(content.variables) && content.variables.length) {
    fm.variables = content.variables.map(String).join(', ')
  }
  const extra = (content.front_matter ?? {}) as Record<string, unknown>
  for (const [k, v] of Object.entries(extra)) {
    if (!PROMPT_IDENTITY_KEYS.has(k)) fm[k] = v
  }
  return {
    'PROMPT.md': serializeFrontMatter(fm) + String(content.body ?? '')
  }
}

function filesToPrompt(files: VirtualFiles): Record<string, unknown> {
  const { frontMatter, body } = parseFrontMatter(files['PROMPT.md'] ?? '---\n---\n')
  const vars = String(frontMatter.variables ?? '')
    .split(',')
    .map(s => s.trim())
    .filter(Boolean)
  const extra: Record<string, string> = {}
  for (const [k, v] of Object.entries(frontMatter)) {
    if (PROMPT_IDENTITY_KEYS.has(k)) continue
    extra[k] = Array.isArray(v) ? v.join(',') : String(v)
  }
  const delivery = String(frontMatter.delivery ?? 'command') === 'agent' ? 'agent' : 'command'
  const out: Record<string, unknown> = {
    catalog_kind: 'prompt',
    delivery,
    body,
    role: String(frontMatter.role ?? ''),
    variables: vars
  }
  if (Object.keys(extra).length) out.front_matter = extra
  return out
}

function serializeFrontMatter(fm: Record<string, unknown>): string {
  const keys = Object.keys(fm)
  if (!keys.length) return '---\n---\n\n'
  const lines = ['---']
  for (const [k, v] of Object.entries(fm)) {
    if (v == null || v === '') continue
    if (Array.isArray(v)) {
      lines.push(`${k}:`)
      for (const item of v) lines.push(`  - ${yamlScalar(String(item))}`)
    } else if (typeof v === 'boolean') {
      lines.push(`${k}: ${v ? 'true' : 'false'}`)
    } else {
      lines.push(`${k}: ${yamlScalar(String(v))}`)
    }
  }
  // Blank separator line after the closing fence, same as catalog.JoinFrontMatter.
  lines.push('---', '', '')
  return lines.join('\n')
}

function parseFrontMatter(text: string): { frontMatter: Record<string, string | string[] | boolean>, body: string } {
  if (!text.startsWith('---')) {
    return { frontMatter: {}, body: text }
  }
  const end = text.indexOf('\n---', 3)
  if (end === -1) {
    return { frontMatter: {}, body: text }
  }
  const block = text.slice(3, end).replace(/^\n/, '')
  // Drop the fence newline and the separator blank line (mirrors SplitFrontMatter).
  const body = text.slice(end + 4).replace(/^\n+/, '')
  const frontMatter: Record<string, string | string[] | boolean> = {}
  let listKey: string | null = null
  for (const line of block.split('\n')) {
    const listItem = line.match(/^\s+-\s+(.*)$/)
    if (listItem && listKey) {
      const arr = Array.isArray(frontMatter[listKey]) ? [...frontMatter[listKey] as string[]] : []
      arr.push(stripQuotes(listItem[1] ?? ''))
      frontMatter[listKey] = arr
      continue
    }
    listKey = null
    const m = line.match(/^([A-Za-z0-9_-]+):\s*(.*)$/)
    if (!m) continue
    const key = m[1] ?? ''
    const raw = (m[2] ?? '').trim()
    if (raw === '') {
      listKey = key
      frontMatter[key] = []
      continue
    }
    if (raw === 'true' || raw === 'false') {
      frontMatter[key] = raw === 'true'
    } else {
      frontMatter[key] = stripQuotes(raw)
    }
  }
  return { frontMatter, body }
}

function yamlScalar(v: string): string {
  if (/[:#\n]|^\s|\s$/.test(v) || v === '') {
    return JSON.stringify(v)
  }
  return v
}

function stripQuotes(v: string): string {
  if ((v.startsWith('"') && v.endsWith('"')) || (v.startsWith('\'') && v.endsWith('\''))) {
    return v.slice(1, -1)
  }
  return v
}

function sanitizeRel(rel: string): string {
  const cleaned = rel.replace(/\\/g, '/').replace(/^\/+/, '')
  if (!cleaned || cleaned.includes('..')) return ''
  return cleaned
}

function parseJsonObject(text: string): Record<string, unknown> {
  const parsed = JSON.parse(text || '{}') as unknown
  if (parsed === null || typeof parsed !== 'object' || Array.isArray(parsed)) {
    throw new Error('Expected a JSON object')
  }
  return parsed as Record<string, unknown>
}

/** Build UTree items from flat path→text map. */
export type FileTreeItem = {
  label: string
  path?: string
  icon?: string
  defaultExpanded?: boolean
  children?: FileTreeItem[]
}

export function filesToTreeItems(files: VirtualFiles): FileTreeItem[] {
  type Node = { label: string, path?: string, children: Map<string, Node> }
  const root: Node = { label: '', children: new Map() }

  for (const path of Object.keys(files).sort()) {
    const parts = path.split('/').filter(Boolean)
    let cur = root
    parts.forEach((part, idx) => {
      const isFile = idx === parts.length - 1
      if (!cur.children.has(part)) {
        cur.children.set(part, {
          label: part,
          path: isFile ? path : undefined,
          children: new Map()
        })
      }
      cur = cur.children.get(part)!
      if (isFile) cur.path = path
    })
  }

  const toItems = (node: Node): FileTreeItem[] =>
    [...node.children.values()].map((child) => {
      const hasKids = child.children.size > 0
      const item: FileTreeItem = {
        label: child.label,
        path: child.path,
        icon: hasKids ? 'i-lucide-folder' : iconForPath(child.path || child.label),
        defaultExpanded: true
      }
      if (hasKids) item.children = toItems(child)
      return item
    })

  return toItems(root)
}

function iconForPath(path: string): string {
  const lower = path.toLowerCase()
  if (lower.endsWith('.md') || lower.endsWith('.mdc')) return 'i-lucide-file-text'
  if (lower.endsWith('.json')) return 'i-lucide-braces'
  if (lower.endsWith('.sh')) return 'i-lucide-terminal'
  if (lower.endsWith('.ts') || lower.endsWith('.js')) return 'i-lucide-file-code'
  return 'i-lucide-file'
}
