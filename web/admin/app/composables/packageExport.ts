export function downloadBlob(blob: Blob, filename: string) {
  const url = URL.createObjectURL(blob)
  const a = document.createElement('a')
  a.href = url
  a.download = filename
  a.click()
  URL.revokeObjectURL(url)
}

/** Mirrors the backend Content-Disposition: `<plugin-name>-<version>-<target>.zip`. */
export function packageZipName(name: string, version: string, target = 'cursor-plugin') {
  return `${pluginName(name)}-${version || '0'}-${target}.zip`
}

export function refZipName(ref: string, target = 'cursor-plugin') {
  return `${pluginName(ref)}-${target}.zip`
}

/** Cursor plugin identifier grammar: lowercase alphanumerics, `-`, `.`. */
export function pluginName(name: string): string {
  const s = name.trim().toLowerCase()
    .replace(/[^a-z0-9._-]+/g, '-')
    .replace(/_/g, '-')
    .replace(/-{2,}/g, '-')
    .replace(/^[-.]+|[-.]+$/g, '')
  return s || 'unnamed'
}

/** Parsed `harness.lock` atom → file mapping used to jump from a set file to its atom. */
export type LockAtom = {
  id?: string
  kind: string
  name: string
  version: string
  pin: string
  files: string[]
}

export function parseLockAtoms(lockText: string | undefined): LockAtom[] {
  if (!lockText) return []
  try {
    const parsed = JSON.parse(lockText) as { atoms?: LockAtom[] }
    return Array.isArray(parsed.atoms) ? parsed.atoms : []
  } catch {
    return []
  }
}

export function atomForPath(atoms: LockAtom[], path: string): LockAtom | undefined {
  return atoms.find(a => Array.isArray(a.files) && a.files.includes(path))
}
