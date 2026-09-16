export type ToolSourceFormValue = {
  name: string
  slug: string
  kind: string
  url: string
  command: string
  argsText: string
  toolsJson: string
}

export function emptyToolSourceForm(): ToolSourceFormValue {
  return {
    name: '',
    slug: '',
    kind: 'TOOL_SOURCE_KIND_MCP_HTTP',
    url: '',
    command: '',
    argsText: '',
    toolsJson: '[\n  {\n    "name": "example",\n    "command": "echo hello"\n  }\n]'
  }
}

export function configFromForm(value: ToolSourceFormValue): Record<string, unknown> {
  switch (value.kind) {
    case 'TOOL_SOURCE_KIND_MCP_STDIO': {
      let args: string[] = []
      if (value.argsText.trim()) {
        try {
          const parsed = JSON.parse(value.argsText)
          args = Array.isArray(parsed) ? parsed.map(String) : value.argsText.split(',').map(s => s.trim()).filter(Boolean)
        } catch {
          args = value.argsText.split(',').map(s => s.trim()).filter(Boolean)
        }
      }
      return { command: value.command.trim(), args }
    }
    case 'TOOL_SOURCE_KIND_SCRIPT':
      return { tools: JSON.parse(value.toolsJson || '[]') }
    default:
      return { url: value.url.trim() }
  }
}

export function formFromSource(source: Record<string, unknown>): ToolSourceFormValue {
  const config = (source.config ?? {}) as Record<string, unknown>
  const kind = String(source.kind ?? 'TOOL_SOURCE_KIND_MCP_HTTP')
  const args = config.args
  let argsText = ''
  if (Array.isArray(args)) {
    argsText = JSON.stringify(args)
  }
  return {
    name: String(source.name ?? ''),
    slug: String(source.slug ?? ''),
    kind,
    url: String(config.url ?? ''),
    command: String(config.command ?? ''),
    argsText,
    toolsJson: kind === 'TOOL_SOURCE_KIND_SCRIPT'
      ? JSON.stringify(config.tools ?? [], null, 2)
      : '[\n  {\n    "name": "example",\n    "command": "echo hello"\n  }\n]'
  }
}

export function validateToolSourceForm(value: ToolSourceFormValue, mode: 'create' | 'edit' = 'create'): string | null {
  if (!value.name.trim()) return 'name'
  if (mode === 'create') {
    if (!value.slug.trim()) return 'slug'
    if (!/^[a-z0-9][a-z0-9_-]{0,62}$/.test(value.slug.trim())) return 'slugFormat'
  }
  if (value.kind === 'TOOL_SOURCE_KIND_MCP_HTTP' && !value.url.trim()) return 'url'
  if (value.kind === 'TOOL_SOURCE_KIND_MCP_STDIO' && !value.command.trim()) return 'command'
  if (value.kind === 'TOOL_SOURCE_KIND_SCRIPT') {
    try {
      const tools = JSON.parse(value.toolsJson || '[]')
      if (!Array.isArray(tools) || tools.length === 0) return 'tools'
    } catch {
      return 'toolsJson'
    }
  }
  return null
}
